package server

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/deffaalaika/shifu/internal/course"
	"github.com/deffaalaika/shifu/internal/fsx"
	"github.com/deffaalaika/shifu/internal/store"
)

const port = 4747

func seed(t *testing.T) string {
	t.Helper()
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	id := "2026-12-02-demo"
	dir, err := store.ProjectDir(id)
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(dir, "assets", "web"), 0o700)
	os.WriteFile(filepath.Join(dir, "assets", "web", "shot.jpg"), []byte("jpegdata"), 0o600)
	p := course.Project{Schema: 1, ID: id, Title: "Demo", Mode: "build", Status: "active", Total: 1,
		Modules:  []course.PModule{{ID: "m1", Index: 1, Title: "M", Steps: []course.PStep{{ID: "m1s1", Index: 1, Title: "S", Concepts: []string{"stateflow"}}}}},
		Concepts: []course.PConcept{{ID: "stateflow", Title: "StateFlow", HTML: "<p>hot</p>"}}}
	if err := fsx.WriteJSON(filepath.Join(dir, "project.json"), p); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveMeta(store.Meta{ID: id, Title: "Demo", Mode: "build", Status: "active", CreatedAt: "2026-12-02T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	if err := store.RebuildConcepts(); err != nil {
		t.Fatal(err)
	}
	if err := store.RebuildSearch(); err != nil {
		t.Fatal(err)
	}
	return id
}

func do(t *testing.T, method, path string, body string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = "127.0.0.1:" + strconv.Itoa(port)
	for k, v := range hdr {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	Handler(port, "test").ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	seed(t)
	rec := do(t, "GET", "/api/health", "", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestRejectsForeignHost(t *testing.T) {
	seed(t)
	for _, h := range []string{"evil.com", "evil.com:4747", "127.0.0.1:9999"} {
		if rec := do(t, "GET", "/api/health", "", map[string]string{"Host": h}); rec.Code != http.StatusForbidden {
			t.Errorf("Host %s → %d, want 403", h, rec.Code)
		}
	}
	if rec := do(t, "GET", "/api/health", "", map[string]string{"Host": "localhost:4747"}); rec.Code != 200 {
		t.Errorf("localhost → %d", rec.Code)
	}
}

func TestProjectsAndProject(t *testing.T) {
	id := seed(t)
	rec := do(t, "GET", "/api/projects", "", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), id) {
		t.Fatalf("projects: %d %s", rec.Code, rec.Body)
	}
	if rec := do(t, "GET", "/api/projects/"+id, "", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"title":"Demo"`) && !strings.Contains(rec.Body.String(), `"title": "Demo"`) {
		t.Fatalf("project: %d %s", rec.Code, rec.Body)
	}
	if rec := do(t, "GET", "/api/projects/nope", "", nil); rec.Code != 404 {
		t.Fatalf("unknown project → %d", rec.Code)
	}
	if rec := do(t, "GET", "/api/projects/BAD", "", nil); rec.Code != 404 {
		t.Fatalf("bad id → %d", rec.Code)
	}
}

func TestPutProgress(t *testing.T) {
	id := seed(t)
	body := `{"schema":1,"steps":{"m1s1":{"done":true}}}`
	path := "/api/projects/" + id + "/progress"
	if rec := do(t, "PUT", path, body, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("PUT without X-Shifu → %d, want 403", rec.Code)
	}
	if rec := do(t, "PUT", path, body, map[string]string{"X-Shifu": "1", "Origin": "http://evil.com"}); rec.Code != http.StatusForbidden {
		t.Fatalf("PUT with foreign Origin → %d, want 403", rec.Code)
	}
	if rec := do(t, "PUT", path, `{"schema":1`, map[string]string{"X-Shifu": "1"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT invalid JSON → %d, want 400", rec.Code)
	}
	big := `{"schema":1,"notes":{"x":"` + strings.Repeat("a", 2<<20) + `"}}`
	if rec := do(t, "PUT", path, big, map[string]string{"X-Shifu": "1"}); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("PUT 2 MiB → %d, want 413", rec.Code)
	}
	if rec := do(t, "PUT", path, body, map[string]string{"X-Shifu": "1", "Origin": "http://127.0.0.1:4747"}); rec.Code != http.StatusNoContent {
		t.Fatalf("PUT valid → %d %s", rec.Code, rec.Body)
	}
	p, _ := store.LoadProgress(id)
	if !p.Steps["m1s1"].Done || p.UpdatedAt == "" {
		t.Fatalf("progress not saved: %+v", p)
	}
	rec := do(t, "GET", path, "", nil)
	if !strings.Contains(rec.Body.String(), `"done":true`) && !strings.Contains(rec.Body.String(), `"done": true`) {
		t.Fatalf("GET progress = %s", rec.Body)
	}
	if rec := do(t, "PUT", "/api/projects/nope/progress", body, map[string]string{"X-Shifu": "1"}); rec.Code != 404 {
		t.Fatalf("PUT unknown project → %d", rec.Code)
	}
}

func TestConceptsCountDone(t *testing.T) {
	id := seed(t)
	store.SaveProgress(id, store.Progress{Schema: 1, Steps: map[string]store.StepState{"m1s1": {Done: true}}})
	rec := do(t, "GET", "/api/concepts", "", nil)
	var rows []struct {
		ID             string
		Projects, Done int
	}
	json.Unmarshal(rec.Body.Bytes(), &rows)
	if len(rows) != 1 || rows[0].ID != "stateflow" || rows[0].Projects != 1 || rows[0].Done != 1 {
		t.Fatalf("concepts = %s", rec.Body)
	}
	if rec := do(t, "GET", "/api/concepts/stateflow", "", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "StateFlow") {
		t.Fatalf("concept detail: %d %s", rec.Code, rec.Body)
	}
	if rec := do(t, "GET", "/api/concepts/none", "", nil); rec.Code != 404 {
		t.Fatalf("unknown concept → %d", rec.Code)
	}
}

func TestFilesOnlyFromAssets(t *testing.T) {
	id := seed(t)
	if rec := do(t, "GET", "/files/"+id+"/assets/web/shot.jpg", "", nil); rec.Code != 200 || rec.Body.String() != "jpegdata" {
		t.Fatalf("asset: %d %q", rec.Code, rec.Body)
	}
	for _, p := range []string{"/files/" + id + "/meta.json", "/files/" + id + "/assets/../meta.json", "/files/" + id + "/assets/missing.png"} {
		if rec := do(t, "GET", p, "", nil); rec.Code == 200 {
			t.Errorf("%s served: %s", p, rec.Body)
		}
	}
}

func TestStaticAndSearch(t *testing.T) {
	seed(t)
	rec := do(t, "GET", "/", "", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "<html") {
		t.Fatalf("index: %d", rec.Code)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") {
		t.Fatalf("CSP = %q", csp)
	}
	if rec := do(t, "GET", "/api/search", "", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Demo") {
		t.Fatalf("search: %d %s", rec.Code, rec.Body)
	}
}

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestUpStatusDown(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	bin := filepath.Join(t.TempDir(), "shifu")
	build := exec.Command("go", "build", "-o", bin, "../../cmd/shifu")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	p := freePort(t)
	url, err := Up(p, bin, "dev")
	if err != nil {
		t.Fatal(err)
	}
	if url != "http://127.0.0.1:"+strconv.Itoa(p)+"/" {
		t.Fatalf("url = %q", url)
	}
	st, _ := Status()
	if !st.Running || st.Port != p {
		t.Fatalf("status = %+v", st)
	}
	again, err := Up(p, bin, "dev")
	if err != nil || again != url {
		t.Fatalf("second Up = %q, %v", again, err)
	}
	resp, err := http.Get(url + "api/health")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(b), `"ok":true`) {
		t.Fatalf("health = %s", b)
	}
	if err := Down(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if st, _ := Status(); st.Running {
		t.Fatalf("still running after Down: %+v", st)
	}
}

func TestServeStartedDirectlyIsRecognized(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	bin := filepath.Join(t.TempDir(), "shifu")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/shifu").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	p := freePort(t)
	cmd := exec.Command(bin, "serve", "--port", strconv.Itoa(p)) // as launchd or systemd would
	cmd.Env = append(os.Environ(), "SHIFU_HOME="+home)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	for i := 0; i < 50; i++ {
		if _, ok := healthy(p); ok {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	st, _ := Status()
	if !st.Running || st.Port != p {
		t.Fatalf("status of a directly started server = %+v", st)
	}
	if url, err := Up(p, bin, "dev"); err != nil || !strings.Contains(url, strconv.Itoa(p)) {
		t.Fatalf("Up next to a running server: %q %v", url, err)
	}
}

func TestSettingsLanguageFromProfile(t *testing.T) {
	seed(t)
	rec := do(t, "GET", "/api/settings", "", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"language":"en"`) {
		t.Fatalf("default settings: %d %s", rec.Code, rec.Body)
	}
	home, _ := filepath.EvalSymlinks(os.Getenv("SHIFU_HOME"))
	os.MkdirAll(filepath.Join(home, "profile"), 0o700)
	os.WriteFile(filepath.Join(home, "profile", "answers.json"), []byte(`{"schema":1,"you":{"language":"id"}}`), 0o600)
	rec = do(t, "GET", "/api/settings", "", nil)
	if !strings.Contains(rec.Body.String(), `"language":"id"`) {
		t.Fatalf("profile language not used: %s", rec.Body)
	}
}

func TestDownNeverKillsAStrangerWithAStalePID(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	stranger := exec.Command("sleep", "60")
	if err := stranger.Start(); err != nil {
		t.Fatal(err)
	}
	defer stranger.Process.Kill()
	exited := make(chan error, 1)
	go func() { exited <- stranger.Wait() }() // reap it, so a kill is visible (no zombie)
	// server.json left behind (crash, reboot) and its PID now belongs to another process
	if err := store.SaveServerInfo(store.ServerInfo{PID: stranger.Process.Pid, Port: freePort(t), Version: "dev"}); err != nil {
		t.Fatal(err)
	}
	if err := Down(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-exited:
		t.Fatalf("Down killed an unrelated process: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	if info, _ := store.LoadServerInfo(); info != nil {
		t.Fatal("stale server.json was not removed")
	}
}

func TestRemoveServerInfoOnlyForThatPID(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	store.SaveServerInfo(store.ServerInfo{PID: 111, Port: 4747})
	removeIfPID(222) // a restarted server (launchd KeepAlive) already wrote its own record
	if info, _ := store.LoadServerInfo(); info == nil || info.PID != 111 {
		t.Fatalf("record of another server was removed: %+v", info)
	}
	removeIfPID(111)
	if info, _ := store.LoadServerInfo(); info != nil {
		t.Fatal("record not removed")
	}
}

func TestUpMovesToTheRequestedPort(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	bin := filepath.Join(t.TempDir(), "shifu")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/shifu").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	p1, p2 := freePort(t), freePort(t)
	if _, err := Up(p1, bin, "dev"); err != nil {
		t.Fatal(err)
	}
	defer Down()
	u, err := Up(p2, bin, "dev")
	if err != nil || !strings.Contains(u, strconv.Itoa(p2)) {
		t.Fatalf("Up on a new port = %q, %v", u, err)
	}
	if _, ok := healthy(p1); ok {
		t.Fatal("old port still served")
	}
}

func TestUpAdoptsARunningServerOfTheSameVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	bin := filepath.Join(t.TempDir(), "shifu")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/shifu").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	p := freePort(t)
	srv := exec.Command(bin, "serve", "--port", strconv.Itoa(p)) // started in a terminal
	srv.Env = append(os.Environ(), "SHIFU_HOME="+home)
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Process.Kill()
	for i := 0; i < 50; i++ {
		if _, ok := healthy(p); ok {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	store.RemoveServerInfo() // its record is gone (for example removed by an older shifu down)
	if u, err := Up(p, bin, "dev"); err != nil || !strings.Contains(u, strconv.Itoa(p)) {
		t.Fatalf("Up next to a healthy server of the same version: %q, %v", u, err)
	}
}

func TestServeStopsWhenIdle(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	p := freePort(t)
	done := make(chan error, 1)
	go func() { done <- Serve(p, "dev", 300*time.Millisecond) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Serve: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the website kept running with nobody using it")
	}
	if info, _ := store.LoadServerInfo(); info != nil {
		t.Fatalf("server.json left behind: %+v", info)
	}
}

func TestServeStaysUpWhileUsed(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	p := freePort(t)
	done := make(chan error, 1)
	go func() { done <- Serve(p, "dev", 400*time.Millisecond) }()
	deadline := time.Now().Add(1500 * time.Millisecond) // well past the idle time
	for time.Now().Before(deadline) {
		select {
		case <-done:
			t.Fatal("stopped while an open page kept asking")
		default:
		}
		healthy(p) // what an open page's heartbeat does
		time.Sleep(100 * time.Millisecond)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("did not stop after the page went away")
	}
}

func TestPutProgressFromAStalePageIsRefused(t *testing.T) {
	id := seed(t)
	dir, _ := store.ProjectDir(id)
	p, _ := store.LoadProject(id)
	p.Built = "2026-12-03T10:00:00.5Z" // recompiled after the page was loaded
	fsx.WriteJSON(filepath.Join(dir, "project.json"), p)
	path := "/api/projects/" + id + "/progress"
	body := `{"schema":1,"steps":{"m1s1":{"done":true}}}`
	if rec := do(t, "PUT", path, body, map[string]string{"X-Shifu": "1", "X-Shifu-Built": "2026-12-01T00:00:00Z"}); rec.Code != http.StatusConflict {
		t.Fatalf("save from a page of an older compile → %d, want 409", rec.Code)
	}
	if got, _ := store.LoadProgress(id); got.Steps["m1s1"].Done {
		t.Fatal("a stale page overwrote the progress")
	}
	if rec := do(t, "PUT", path, body, map[string]string{"X-Shifu": "1", "X-Shifu-Built": "2026-12-03T10:00:00.5Z"}); rec.Code != http.StatusNoContent {
		t.Fatalf("save from the current page → %d %s", rec.Code, rec.Body)
	}
}
