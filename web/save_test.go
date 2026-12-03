package web

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestSaverKeepsChangesMadeBeforeLeaving runs app.js's makeSaver() in node with fake
// timers and a fake server: a change is saved for the project it was made in, whatever
// page is shown when the save goes out, and closing the page sends what is still waiting.
func TestSaverKeepsChangesMadeBeforeLeaving(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	src, err := os.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(src)
	start := strings.Index(js, "  function makeSaver(put, show, timer) {")
	if start < 0 {
		t.Fatal("makeSaver() not found in app.js")
	}
	end := strings.Index(js[start:], "\n  }\n")
	script := js[start:start+end+4] + `
(async () => {
  const calls = [], shown = [];
  let down = false, timers = [];
  const timer = { set: (f, ms) => { timers.push({ f, ms }); return timers.length; }, clear: (h) => { if (h) timers[h - 1] = null; } };
  const fire = async () => { const t = timers.filter(Boolean).pop(); timers = timers.map(() => null); if (t) await t.f(); return t && t.ms; };
  const s = makeSaver(async (id, prog, keepalive) => { if (down) throw new Error('down'); calls.push(id + ' ' + JSON.stringify(prog) + (keepalive ? ' keepalive' : '')); },
    (st) => shown.push(st), timer);
  const expect = (got, want) => { if (got !== want) { console.log('got  ' + got + '\nwant ' + want); process.exit(1); } };

  s.queue('a', { done: ['m1s1'] });          // tick, then the user goes elsewhere at once
  expect(await fire(), 400);
  expect(calls.join('|'), 'a {"done":["m1s1"]}');

  s.queue('a', { done: ['m1s2'] }); s.queue('b', { done: ['m2s1'] });   // two projects within 400 ms
  await fire();
  expect(calls.slice(1).join('|'), 'a {"done":["m1s2"]}|b {"done":["m2s1"]}');

  down = true; s.queue('c', { n: 1 }); await fire();
  expect(shown[shown.length - 1], 'bad');
  down = false; expect(await fire(), 3000);   // retried, not dropped
  expect(calls[calls.length - 1], 'c {"n":1}');

  s.queue('d', { n: 2 }); s.leave();          // the page closes before the save went out
  expect(calls[calls.length - 1], 'd {"n":2} keepalive');

  s.queue('e', { n: 3 }); await s.settle();   // opening a project waits for its saves
  expect(calls[calls.length - 1], 'e {"n":3}');
})();
`
	out, err := exec.Command(node, "-e", script).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
