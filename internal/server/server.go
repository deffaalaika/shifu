// Package server serves the course website and its small JSON API on 127.0.0.1.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/deffaalaika/shifu/internal/home"
	"github.com/deffaalaika/shifu/internal/store"
	"github.com/deffaalaika/shifu/web"
)

const csp = "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; " +
	"connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"

type api struct {
	port    int
	version string
}

// Handler returns the website handler for a server listening on port.
func Handler(port int, version string) http.Handler {
	a := &api{port: port, version: version}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", a.health)
	mux.HandleFunc("GET /api/projects", a.projects)
	mux.HandleFunc("GET /api/projects/{id}", a.project)
	mux.HandleFunc("GET /api/projects/{id}/progress", a.progress)
	mux.HandleFunc("PUT /api/projects/{id}/progress", a.putProgress)
	mux.HandleFunc("GET /api/projects/{id}/qa", a.qa)
	mux.HandleFunc("GET /api/concepts", a.concepts)
	mux.HandleFunc("GET /api/concepts/{id}", a.concept)
	mux.HandleFunc("GET /api/search", a.search)
	mux.HandleFunc("GET /api/settings", a.settings)
	mux.HandleFunc("GET /files/{id}/{path...}", a.files)
	static := http.FileServerFS(web.FS)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/app.js", "/app.css", "/favicon.svg":
			w.Header().Set("Cache-Control", "no-cache")
			static.ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	return a.secure(mux)
}

func (a *api) secure(next http.Handler) http.Handler {
	hosts := map[string]bool{}
	for _, h := range []string{"127.0.0.1", "localhost", "[::1]"} {
		hosts[h+":"+strconv.Itoa(a.port)] = true
	}
	origins := map[string]bool{"http://127.0.0.1:" + strconv.Itoa(a.port): true, "http://localhost:" + strconv.Itoa(a.port): true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hosts[r.Host] {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if r.Header.Get("X-Shifu") != "1" {
				http.Error(w, "missing X-Shifu header", http.StatusForbidden)
				return
			}
			if o := r.Header.Get("Origin"); o != "" && !origins[o] {
				http.Error(w, "forbidden origin", http.StatusForbidden)
				return
			}
		}
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func serveFileJSON(w http.ResponseWriter, path, empty string) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		data = []byte(empty)
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

// projectDir resolves {id} to an existing project folder, or writes 404.
func projectDir(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("id")
	dir, err := store.ProjectDir(id)
	if err != nil {
		http.NotFound(w, r)
		return "", false
	}
	if _, err := os.Stat(filepath.Join(dir, "meta.json")); err != nil {
		http.NotFound(w, r)
		return "", false
	}
	return dir, true
}

func (a *api) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{"ok": true, "version": a.version, "pid": os.Getpid()})
}

func (a *api) projects(w http.ResponseWriter, _ *http.Request) {
	list, err := store.List(false)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, list)
}

func (a *api) project(w http.ResponseWriter, r *http.Request) {
	dir, ok := projectDir(w, r)
	if !ok {
		return
	}
	if _, err := os.Stat(filepath.Join(dir, "project.json")); err != nil {
		http.NotFound(w, r)
		return
	}
	serveFileJSON(w, filepath.Join(dir, "project.json"), "{}")
}

func (a *api) progress(w http.ResponseWriter, r *http.Request) {
	if _, ok := projectDir(w, r); !ok {
		return
	}
	p, err := store.LoadProgress(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, p)
}

func (a *api) putProgress(w http.ResponseWriter, r *http.Request) {
	if _, ok := projectDir(w, r); !ok {
		return
	}
	if b := r.Header.Get("X-Shifu-Built"); b != "" {
		if cur, err := store.LoadProject(r.PathValue("id")); err == nil && cur.Built != "" && cur.Built != b {
			http.Error(w, "the course was updated after this page was loaded; reload the page", http.StatusConflict)
			return
		}
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, store.MaxProgressBytes))
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		http.Error(w, "progress too large", http.StatusRequestEntityTooLarge)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p, err := store.ParseProgress(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := store.SaveProgress(r.PathValue("id"), p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) qa(w http.ResponseWriter, r *http.Request) {
	if _, ok := projectDir(w, r); !ok {
		return
	}
	qa, err := store.LoadQA(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, qa)
}

type conceptRow struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Projects int    `json:"projects"`
	Done     int    `json:"done"`
}

// doneSteps loads, once per request, which steps are done in each project.
type doneSteps map[string]map[string]bool

func (d doneSteps) is(project, step string) bool {
	m, ok := d[project]
	if !ok {
		m = map[string]bool{}
		if p, err := store.LoadProgress(project); err == nil {
			for id, s := range p.Steps {
				if s.Done {
					m[id] = true
				}
			}
		}
		d[project] = m
	}
	return m[step]
}

func (a *api) concepts(w http.ResponseWriter, _ *http.Request) {
	reg, err := store.LoadConcepts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	done := doneSteps{}
	rows := []conceptRow{}
	for _, c := range reg {
		row := conceptRow{ID: c.ID, Title: c.Title}
		projects := map[string]bool{}
		for _, d := range c.Defs {
			projects[d.Project] = true
		}
		for _, u := range c.Uses {
			projects[u.Project] = true
			if done.is(u.Project, u.Step) {
				row.Done++
			}
		}
		row.Projects = len(projects)
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return strings.ToLower(rows[i].Title) < strings.ToLower(rows[j].Title) })
	writeJSON(w, rows)
}

func (a *api) concept(w http.ResponseWriter, r *http.Request) {
	reg, err := store.LoadConcepts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	c, ok := reg[r.PathValue("id")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	done := doneSteps{}
	type use struct {
		store.ConceptUse
		Done bool `json:"done"`
	}
	uses := []use{}
	for _, u := range c.Uses {
		uses = append(uses, use{u, done.is(u.Project, u.Step)})
	}
	writeJSON(w, map[string]any{"id": c.ID, "title": c.Title, "defs": c.Defs, "uses": uses})
}

func (a *api) search(w http.ResponseWriter, _ *http.Request) {
	p, err := home.Path("search.json")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	serveFileJSON(w, p, "[]")
}

// settings tells the website which language to label itself in: the developer's profile
// language when there is one.
func (a *api) settings(w http.ResponseWriter, _ *http.Request) {
	lang := "en"
	if p, err := home.Path("profile", "answers.json"); err == nil {
		var ans struct {
			You struct {
				Language string `json:"language"`
			} `json:"you"`
		}
		if b, err := os.ReadFile(p); err == nil && json.Unmarshal(b, &ans) == nil && ans.You.Language != "" {
			lang = ans.You.Language
		}
	}
	writeJSON(w, map[string]string{"language": lang})
}

func (a *api) files(w http.ResponseWriter, r *http.Request) {
	dir, ok := projectDir(w, r)
	if !ok {
		return
	}
	clean := path.Clean("/" + r.PathValue("path"))
	if !strings.HasPrefix(clean, "/assets/") {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(dir, filepath.FromSlash(clean))
	f, err := os.Open(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, st.Name(), st.ModTime(), f)
}

// DefaultIdle is how long the website keeps running without a visitor. Open pages send a
// heartbeat every minute, so it runs while a page is open and stops on its own after.
const DefaultIdle = 30 * time.Minute

// Serve runs the website on 127.0.0.1:port until SIGINT or SIGTERM, or until nobody used it
// for idle (0: never).
func Serve(port int, version string, idle time.Duration) error {
	if _, err := fs.Stat(web.FS, "index.html"); err != nil {
		return err
	}
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	var mu sync.Mutex
	last := time.Now()
	h := Handler(port, version)
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		last = time.Now()
		mu.Unlock()
		h.ServeHTTP(w, r)
	}), ReadHeaderTimeout: 5 * time.Second}
	// Record ourselves, whoever started us (shifu up or a terminal).
	if err := store.SaveServerInfo(store.ServerInfo{PID: os.Getpid(), Port: port, Version: version, StartedAt: time.Now().UTC().Format(time.RFC3339)}); err != nil {
		l.Close()
		return err
	}
	defer func() {
		if info, err := store.LoadServerInfo(); err == nil && info != nil && info.PID == os.Getpid() {
			store.RemoveServerInfo()
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(l) }()
	idleC := make(chan struct{})
	if idle > 0 {
		quit := make(chan struct{})
		defer close(quit)
		go func() {
			tick := time.NewTicker(checkEvery(idle))
			defer tick.Stop()
			for {
				select {
				case <-quit:
					return
				case <-tick.C:
					mu.Lock()
					quiet := time.Since(last)
					mu.Unlock()
					if quiet >= idle {
						close(idleC)
						return
					}
				}
			}
		}()
	}
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	case <-idleC:
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

// checkEvery is how often Serve looks whether it has been idle long enough.
func checkEvery(idle time.Duration) time.Duration {
	d := idle / 10
	if d > 30*time.Second {
		d = 30 * time.Second
	}
	if d < 10*time.Millisecond {
		d = 10 * time.Millisecond
	}
	return d
}
