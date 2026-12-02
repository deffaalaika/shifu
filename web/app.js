{
  'use strict';

  const app = document.getElementById('app');
  const saveEl = document.getElementById('save');
  const toastEl = document.getElementById('toast');
  const fileDlg = document.getElementById('file');
  const helpDlg = document.getElementById('help');
  const q = document.getElementById('q');

  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const enc = encodeURIComponent;
  const sealSVG = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6.5 12.5l3.6 3.6 7.4-8.2" fill="none" stroke="#fbeee9" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/></svg>';

  let cur = null; // { id, p, prog, qa, steps: [{id, title, label}] }
  let copies = [];
  let searchIndex = null;
  let saveTimer = 0;
  let saving = false;
  let saveAgain = false;
  let toastTimer = 0;

  async function get(path) {
    const r = await fetch(path, { headers: { Accept: 'application/json' } });
    if (r.status === 404) throw Object.assign(new Error('Not found'), { status: 404 });
    if (!r.ok) throw new Error('The server answered ' + r.status);
    return r.json();
  }

  function date(iso) {
    const d = new Date(iso);
    return isNaN(d) ? '' : d.toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' });
  }

  function toast(msg) {
    toastEl.textContent = msg;
    toastEl.classList.add('on');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toastEl.classList.remove('on'), 2200);
  }

  function keep(text) {
    copies.push(String(text ?? ''));
    return copies.length - 1;
  }

  async function copy(text, msg) {
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      const ta = document.createElement('textarea');
      ta.value = text;
      document.body.appendChild(ta);
      ta.select();
      document.execCommand('copy');
      ta.remove();
    }
    toast(msg || 'Copied');
  }

  /* saving progress */

  function setSave(text, cls) {
    saveEl.textContent = text;
    saveEl.className = 'save ' + (cls || '');
  }

  function queueSave() {
    if (!cur) return;
    setSave('Saving', '');
    clearTimeout(saveTimer);
    saveTimer = setTimeout(flush, 400);
  }

  async function flush() {
    if (!cur) return;
    if (saving) { saveAgain = true; return; }
    saving = true;
    const id = cur.id;
    try {
      const r = await fetch('/api/projects/' + enc(id) + '/progress', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json', 'X-Shifu': '1' },
        body: JSON.stringify(cur.prog),
      });
      if (!r.ok) throw new Error(String(r.status));
      setSave('Saved', 'ok');
    } catch {
      setSave('Not saved, retrying', 'bad');
      clearTimeout(saveTimer);
      saveTimer = setTimeout(flush, 3000);
    } finally {
      saving = false;
      if (saveAgain) { saveAgain = false; flush(); }
    }
  }

  /* routing */

  function setNav(name) {
    document.querySelectorAll('.nav a').forEach((a) => a.classList.toggle('on', a.dataset.nav === name));
  }

  async function route() {
    const h = location.hash.replace(/^#\/?/, '');
    const [path, query] = h.split('?');
    const parts = path.split('/').filter(Boolean).map(decodeURIComponent);
    setNav(parts[0] === 'concepts' || parts[0] === 'c' ? 'concepts' : parts[0] === 'search' ? '' : 'home');
    try {
      if (parts[0] === 'p' && parts[1]) return await project(parts[1], parts[2]);
      cur = null;
      setSave('', '');
      copies = [];
      if (!parts.length) await home();
      else if (parts[0] === 'concepts') await concepts();
      else if (parts[0] === 'c' && parts[1]) await concept(parts[1]);
      else if (parts[0] === 'search') await search(new URLSearchParams(query || '').get('q') || '');
      else throw Object.assign(new Error('Not found'), { status: 404 });
    } catch (e) {
      cur = null;
      app.innerHTML = '<div class="wrap"><div class="empty"><h2>' + (e.status === 404 ? 'Nothing here' : 'Something went wrong') +
        '</h2><p class="muted">' + esc(e.status === 404 ? 'This page or project does not exist (any more).' : e.message) +
        '</p><p><a href="#/">Back to projects</a></p></div></div>';
    }
  }

  /* home */

  async function home() {
    const [list, cons] = await Promise.all([get('/api/projects'), get('/api/concepts').catch(() => [])]);
    const active = list.filter((p) => p.status === 'active');
    const done = list.filter((p) => p.status === 'done');
    const row = (p) => {
      const pct = p.total ? Math.round((p.done / p.total) * 100) : 0;
      const next = p.current
        ? '<a class="pn" href="#/p/' + enc(p.id) + '/' + enc(p.current.id) + '">Continue: ' + esc(p.current.title) + '</a>'
        : '<span class="pn muted">Every step done</span>';
      return '<li class="prow"><a class="pt" href="#/p/' + enc(p.id) + '">' + esc(p.title) + '</a>' +
        '<div class="pp"><div class="bar"><span style="width:' + pct + '%"></span></div>' +
        '<div class="pc"><span>' + p.done + ' of ' + p.total + ' steps</span><span>' + pct + '%</span></div></div>' +
        '<div class="pm">' + (p.repo ? '<span class="mono">' + esc(p.repo) + '</span>' : '') + '<span>' + esc(date(p.createdAt)) + '</span>' +
        (p.mode === 'plan' ? '<span>Planned, not pre-verified</span>' : '') + '</div>' +
        (p.status === 'active' ? next : '') + '</li>';
    };
    const practiced = cons.filter((c) => c.done > 0).sort((a, b) => b.done - a.done).slice(0, 8);
    const side = '<aside class="side"><h2>Concepts you have practiced</h2>' +
      (practiced.length
        ? '<ol>' + practiced.map((c) => '<li><a href="#/c/' + enc(c.id) + '">' + esc(c.title) + '</a><span class="n">' + c.done + '×</span></li>').join('') + '</ol>'
        : '<p>Each step you finish counts toward the concepts it teaches. They collect here.</p>') +
      (cons.length ? '<p style="margin-top:12px"><a href="#/concepts">All ' + cons.length + ' concepts</a></p>' : '') + '</aside>';
    const empty = '<div class="empty"><h2>No projects yet</h2><p>Start one in Claude Code, from the repo you are working in:</p>' +
      '<pre><code>/shifu &lt;the task or user story&gt;</code></pre><p class="muted">Claude builds and verifies it first, then the steps appear here.</p></div>';
    app.innerHTML = '<div class="wrap"><div class="home"><section><h1>Projects</h1>' +
      '<p class="lede">Built and verified first, then written up for you to build yourself.</p>' +
      (list.length ? '' : empty) +
      (active.length ? '<h2 class="sec">In progress</h2><ul class="plist">' + active.map(row).join('') + '</ul>' : '') +
      (done.length ? '<h2 class="sec">Finished</h2><ul class="plist done">' + done.map(row).join('') + '</ul>' : '') +
      '</section>' + side + '</div></div>';
    document.title = 'shifu';
  }

  /* project */

  function codeRows(rows) {
    return '<div class="code"><table><tbody>' + rows.map((r) => {
      const cls = r.op === '+' ? 'add' : r.op === '-' ? 'del' : '';
      return '<tr class="' + cls + '"><td class="lnum">' + (r.old || '') + '</td><td class="lnum">' + (r.new || '') +
        '</td><td class="mk">' + (r.op === ' ' ? '' : esc(r.op)) + '</td><td class="src">' + (r.html || ' ') + '</td></tr>';
    }).join('') + '</tbody></table></div>';
  }

  function fileRows(lines) {
    return '<div class="code"><table><tbody>' + lines.map((l, i) =>
      '<tr><td class="lnum">' + (i + 1) + '</td><td class="src">' + (l || ' ') + '</td></tr>').join('') + '</tbody></table></div>';
  }

  function block(b, p) {
    const btn = (label, text, msg) => '<button class="btn" type="button" data-copy="' + keep(text) + '"' + (msg ? ' data-msg="' + esc(msg) + '"' : '') + '>' + label + '</button>';
    const whole = b.fileRef && p.files[b.fileRef] ? '<button class="btn quiet" type="button" data-file="' + esc(b.fileRef) + '">Whole file</button>' : '';
    let kind = '';
    let body = '';
    let btns = '';
    switch (b.kind) {
      case 'file': {
        const f = p.files[b.fileRef];
        kind = p.mode === 'plan' ? 'Whole file' : 'New file';
        btns = btn('Copy file', b.copy);
        body = f ? fileRows(f.lines) : '';
        break;
      }
      case 'diff':
        kind = b.ambiguous
          ? '<span class="kind warn">Change at line ' + b.startLine + '. This code appears more than once, so go by the line number.</span>'
          : 'Change around line ' + b.startLine;
        btns = btn('Copy new code', b.copy) + btn('Copy old code', b.copyOld) + whole;
        body = codeRows(b.rows || []);
        break;
      case 'edit':
        kind = 'Find the first part, replace it with the second';
        btns = btn('Copy replacement', b.copy) + btn('Copy text to find', b.copyOld);
        body = codeRows(b.rows || []);
        break;
      case 'rename':
        kind = 'Rename from ' + esc(b.oldPath);
        btns = btn('Copy command', b.command);
        body = '<div class="note"><code>' + esc(b.command) + '</code></div>';
        break;
      case 'delete':
        kind = 'Delete this file';
        btns = btn('Copy command', b.command);
        body = '<div class="note"><code>' + esc(b.command) + '</code></div>';
        break;
      case 'generated':
        kind = 'Generated file';
        body = '<div class="note">Do not paste this one. Run the command in this step and the tool writes it for you.</div>';
        break;
    }
    if (kind && !kind.startsWith('<span')) kind = '<span class="kind">' + kind + '</span>';
    return '<div class="cb"><div class="chead"><span class="path">' + esc(b.path) + '</span>' + kind +
      '<span class="bt">' + btns + '</span></div>' + body + '</div>';
  }

  function part(label, html, cls) {
    if (!html) return '';
    return '<div class="part ' + (cls || '') + '"><div class="lab">' + label + '</div><div class="prose">' + html + '</div></div>';
  }

  function cmd(text) {
    return '<div class="cmd"><code>' + esc(text) + '</code><button class="btn" type="button" data-copy="' + keep(text) + '">Copy</button></div>';
  }

  function stepHTML(m, s, p, seen) {
    const label = m.index + '.' + s.index;
    const note = cur.prog.notes[s.id] || '';
    const answers = cur.qa.filter((a) => a.step === s.id);
    const blocks = (s.blocks || []).map((b) => block(b, p)).join('');
    const chips = (s.concepts || []).map((c) =>
      '<a class="chip' + (seen.has(c) ? ' seen' : '') + '" href="#/c/' + enc(c) + '"' + (seen.has(c) ? ' title="You met this in another project"' : '') + '>' + esc(conceptTitle(c, p)) + '</a>').join('');
    return '<div class="step" id="' + esc(s.id) + '" data-step="' + esc(s.id) + '">' +
      '<div class="step-head"><button class="seal" type="button" data-done="' + esc(s.id) + '" aria-pressed="false" aria-label="Mark step ' + label + ' done">' + sealSVG + '</button>' +
      '<h3><span class="num">' + label + '</span>' + esc(s.title) + '</h3></div>' +
      '<div class="step-body">' + part('What', s.whatHtml) + '</div>' + blocks +
      '<div class="step-body">' + part('Why', s.whyHtml, 'why') + part('Check', s.verifyHtml) + part('Watch out', s.watchHtml, 'watch') + '</div>' +
      '<div class="foot">' + chips + '<span class="sp"></span>' +
      '<button class="btn quiet" type="button" data-notes="' + esc(s.id) + '">' + (note ? 'Your notes' : 'Add a note') + '</button>' +
      '<button class="btn quiet" type="button" data-ask="' + esc(s.id) + '">Ask senior</button></div>' +
      '<div class="notes"' + (note ? '' : ' hidden') + '><textarea data-note="' + esc(s.id) + '" placeholder="In your own words: what does this step do, and why this way?">' + esc(note) + '</textarea></div>' +
      answers.map((a) => '<div class="qa"><div class="q">' + esc(a.q) + '</div><div class="prose">' + a.aHtml + '</div></div>').join('') +
      '</div>';
  }

  function conceptTitle(id, p) {
    const c = (p.concepts || []).find((x) => x.id === id);
    return c ? c.title : id.replace(/-/g, ' ');
  }

  function commitHTML(m, i, n, repoCount) {
    const c = m.commit;
    const push = c.push || {};
    return '<div class="commit"><div class="top2"><span class="ck">Commit ' + i + ' of ' + n + (repoCount > 1 ? ' in ' + esc(m.repo) : '') + '</span>' +
      '<span class="subj">' + esc(c.subject) + '</span></div>' +
      (c.whyHtml ? '<div class="why prose">' + c.whyHtml + '</div>' : '') +
      (c.commands || []).map(cmd).join('') +
      '<div class="push">' + (push.when === 'now'
        ? '<span class="ck now">Push now</span>' + cmd(push.command)
        : '<span class="ck">No push yet.</span> <span class="muted">Keep the commit local; you push after a later one.</span>') +
      (push.whyHtml ? '<div class="prose" style="margin-top:8px">' + push.whyHtml + '</div>' : '') + '</div></div>';
  }

  async function project(id, stepId) {
    if (cur && cur.id === id && app.querySelector('.proj')) {
      if (stepId) goTo(stepId, true);
      return;
    }
    const base = '/api/projects/' + enc(id);
    const [p, prog, qa, cons] = await Promise.all([get(base), get(base + '/progress'), get(base + '/qa'), get('/api/concepts').catch(() => [])]);
    copies = [];
    cur = { id, p, prog, qa, steps: [] };
    const seen = new Set(cons.filter((c) => c.projects > 1).map((c) => c.id));
    p.modules.forEach((m) => m.steps.forEach((s) => cur.steps.push({ id: s.id, title: s.title, label: m.index + '.' + s.index })));
    const repos = p.repos || [];
    const perRepo = {};
    p.modules.forEach((m) => { perRepo[m.repo] = (perRepo[m.repo] || 0) + 1; });
    const counter = {};

    const rail = '<a class="rlink" href="#overview" data-jump="overview">Overview</a><a class="rlink" href="#setup" data-jump="setup">Setup</a>' +
      p.modules.map((m) => '<div class="rmod"><div class="rmt"><span class="num">' + m.index + '</span><span>' + esc(m.title) + '</span></div><ol>' +
        m.steps.map((s) => '<li><a href="#/p/' + enc(id) + '/' + enc(s.id) + '" data-rail="' + esc(s.id) + '"><span class="d"></span><span class="t">' + esc(s.title) + '</span></a></li>').join('') +
        '</ol></div>').join('') +
      (p.pr ? '<a class="rlink" style="margin-top:16px" href="#pr" data-jump="pr">Pull request</a>' : '') +
      (p.practice ? '<a class="rlink" href="#practice" data-jump="practice">Code review practice</a>' : '');

    const facts = (repos.length ? '<div><dt>Repo</dt><dd class="mono">' + repos.map((r) => esc(r.name)).join(', ') + '</dd></div>' : '') +
      (repos.length ? '<div><dt>Branch</dt><dd><code>' + esc(repos[0].branch) + '</code></dd></div>' : '') +
      (repos.length ? '<div><dt>From</dt><dd class="mono">' + esc(repos[0].base) + '</dd></div>' : '') +
      '<div><dt>Mode</dt><dd' + (p.mode === 'plan' ? ' class="warn">Planned, not pre-verified' : '>Built and verified first') + '</dd></div>';

    const screens = (sec) => (sec.screens && sec.screens.length)
      ? '<div class="screens">' + sec.screens.map((s) => '<figure><img loading="lazy" src="/files/' + enc(id) + '/' + s.src.split('/').map(enc).join('/') + '" alt="' + esc(s.caption) + '"><figcaption>' + esc(s.caption) + '</figcaption></figure>').join('') + '</div>'
      : '';

    const modules = p.modules.map((m) => {
      counter[m.repo] = (counter[m.repo] || 0) + 1;
      return '<section class="module" id="' + esc(m.id) + '"><h2><span class="num">' + m.index + '</span>' + esc(m.title) + '</h2>' +
        (m.goalHtml ? '<div class="goal prose">' + m.goalHtml + '</div>' : '') +
        m.steps.map((s) => stepHTML(m, s, p, seen)).join('') +
        commitHTML(m, counter[m.repo], perRepo[m.repo], repos.length) +
        (m.reviewer || []).map((r) => '<details class="rev"><summary><span class="rk">If a reviewer asks</span><span>' + r.qHtml + '</span></summary><div class="prose">' + r.aHtml + '</div></details>').join('') +
        '</section>';
    }).join('');

    const pr = p.pr ? '<section id="pr" class="module"><h2>Pull request</h2><div class="prbox"><div class="t"><code>' + esc(p.pr.title) + '</code>' +
      '<button class="btn" type="button" data-copy="' + keep(p.pr.title) + '">Copy title</button>' +
      '<button class="btn" type="button" data-copy="' + keep(p.pr.bodyText) + '">Copy description</button></div><div class="prose">' + p.pr.bodyHtml + '</div></div></section>' : '';

    const practice = p.practice ? '<section id="practice" class="module"><h2>Code review practice</h2>' +
      '<p class="muted prose">Answer as you would in a review. Nothing here is graded by AI; check yourself against the explanation.</p>' +
      (p.practice.quiz || []).map((qz, i) => '<div class="quiz" data-quiz="' + i + '"><div class="prose">' + qz.qHtml + '</div><div class="opts">' +
        qz.options.map((o, j) => '<button class="opt" type="button" data-pick="' + i + ':' + j + '">' + o + '</button>').join('') +
        '</div><div class="explain prose" hidden>' + qz.explainHtml + '</div></div>').join('') +
      (p.practice.essays || []).map((es, i) => '<div class="essay" data-essay="' + i + '"><div class="prose">' + es.qHtml + '</div>' +
        '<textarea data-answer="' + i + '" placeholder="Write your answer before you look.">' + esc((cur.prog.essays[i] || {}).answer || '') + '</textarea>' +
        '<button class="btn" type="button" data-reveal="' + i + '">Show the model answer</button>' +
        '<div class="model" hidden><div class="lab">Key points</div><ul>' + es.keyPoints.map((k) => '<li>' + k + '</li>').join('') + '</ul>' +
        '<div class="lab">Model answer</div><div class="prose">' + es.modelHtml + '</div>' +
        '<div class="self">How did you do? ' + [['got', 'Got it'], ['partly', 'Partly'], ['missed', 'Missed it']].map(([v, l]) =>
          '<button class="btn" type="button" data-self="' + i + ':' + v + '" aria-pressed="false">' + l + '</button>').join('') + '</div></div></div>').join('') +
      '</section>' : '';

    const concepts = (p.concepts || []).length ? '<section class="module"><h2>Concepts in this project</h2><ul class="uses">' +
      p.concepts.map((c) => '<li><span></span><span><a href="#/c/' + enc(c.id) + '">' + esc(c.title) + '</a></span></li>').join('') + '</ul></section>' : '';

    app.innerHTML = '<div class="wrap proj"><header class="phead"><div><p class="crumb"><a href="#/">Projects</a></p><h1>' + esc(p.title) + '</h1>' +
      '<dl class="facts">' + facts + '</dl></div>' +
      '<div class="prog"><div class="big"><span id="doneN">0</span><span class="of">of ' + cur.steps.length + ' steps</span></div>' +
      '<div class="bar"><span id="doneBar" style="width:0"></span></div><a id="cont" class="cont" href="#/p/' + enc(id) + '">Start</a></div></header>' +
      '<details class="drawer"><summary>Steps</summary><nav class="rail" aria-label="Steps">' + rail + '</nav></details>' +
      '<div class="pgrid"><nav class="rail" aria-label="Steps">' + rail + '</nav><article class="body">' +
      '<section id="overview"><h2>Overview</h2><div class="prose">' + p.overview.html + '</div>' + screens(p.overview) + '</section>' +
      '<section id="setup" class="module"><h2>Setup</h2><div class="prose">' + p.setup.html + '</div>' + screens(p.setup) + '</section>' +
      modules + pr + practice + concepts + '</article></div></div>';
    document.title = p.title + ' · shifu';
    setSave('', '');
    paint();
    if (stepId) goTo(stepId, false);
    else window.scrollTo(0, 0);
  }

  function paint() {
    if (!cur) return;
    const steps = cur.prog.steps;
    let done = 0;
    let next = null;
    cur.steps.forEach((s) => {
      const d = !!(steps[s.id] && steps[s.id].done);
      if (d) done++;
      else if (!next) next = s;
      const el = document.getElementById(s.id);
      if (el) {
        el.classList.toggle('done', d);
        el.querySelector('.seal').setAttribute('aria-pressed', String(d));
      }
      document.querySelectorAll('[data-rail="' + CSS.escape(s.id) + '"]').forEach((a) => a.classList.toggle('done', d));
    });
    document.getElementById('doneN').textContent = done;
    document.getElementById('doneBar').style.width = (cur.steps.length ? (done / cur.steps.length) * 100 : 0) + '%';
    const cont = document.getElementById('cont');
    if (next) {
      cont.textContent = (done ? 'Continue at ' : 'Start at ') + next.label + ' ' + next.title;
      cont.href = '#/p/' + enc(cur.id) + '/' + enc(next.id);
      delete cont.dataset.jump;
    } else {
      const target = cur.p.pr ? 'pr' : cur.p.practice ? 'practice' : 'overview';
      cont.textContent = cur.p.pr ? 'Every step done. Open the pull request' : 'Every step done';
      cont.href = '#' + target;
      cont.dataset.jump = target;
    }
    (cur.p.practice ? cur.p.practice.quiz || [] : []).forEach((_, i) => {
      const pick = cur.prog.quiz[i];
      if (pick !== undefined) showPick(i, pick);
    });
    Object.entries(cur.prog.essays || {}).forEach(([i, e]) => {
      if (e && e.self) markSelf(i, e.self);
    });
  }

  function setCurrent(id) {
    if (!cur) return;
    document.querySelectorAll('.step.cur').forEach((el) => el.classList.remove('cur'));
    document.querySelectorAll('.rail a.cur').forEach((el) => el.classList.remove('cur'));
    const el = document.getElementById(id);
    if (!el) return;
    el.classList.add('cur');
    document.querySelectorAll('[data-rail="' + CSS.escape(id) + '"]').forEach((a) => a.classList.add('cur'));
  }

  function goTo(id, smooth) {
    const el = document.getElementById(id);
    if (!el) return;
    el.scrollIntoView({ block: 'start', behavior: smooth && !matchMedia('(prefers-reduced-motion: reduce)').matches ? 'smooth' : 'auto' });
    setCurrent(id);
    if (cur && cur.prog.lastStep !== id) {
      cur.prog.lastStep = id;
      queueSave();
    }
  }

  function currentStep() {
    const el = document.querySelector('.step.cur');
    if (el) return el.dataset.step;
    return cur && cur.steps.length ? cur.steps[0].id : null;
  }

  function toggleDone(id) {
    if (!cur || !id) return;
    const was = !!(cur.prog.steps[id] && cur.prog.steps[id].done);
    cur.prog.steps[id] = { done: !was, at: new Date().toISOString() };
    cur.prog.lastStep = id;
    setCurrent(id);
    paint();
    queueSave();
  }

  function showPick(i, j) {
    const box = app.querySelector('[data-quiz="' + i + '"]');
    if (!box) return;
    const answer = cur.p.practice.quiz[i].answer;
    box.querySelectorAll('.opt').forEach((b, k) => {
      b.disabled = true;
      b.classList.toggle('right', k === answer);
      b.classList.toggle('wrong', k === Number(j) && k !== answer);
    });
    box.querySelector('.explain').hidden = false;
  }

  function markSelf(i, v) {
    const box = app.querySelector('[data-essay="' + i + '"]');
    if (!box) return;
    box.querySelector('.model').hidden = false;
    box.querySelectorAll('[data-self]').forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.self === i + ':' + v)));
  }

  let ticking = false;
  window.addEventListener('scroll', () => {
    if (!cur || ticking) return;
    ticking = true;
    requestAnimationFrame(() => {
      ticking = false;
      const steps = app.querySelectorAll('.step');
      for (const el of steps) {
        if (el.getBoundingClientRect().bottom > 140) { setCurrent(el.dataset.step); break; }
      }
    });
  }, { passive: true });

  /* concepts */

  async function concepts() {
    const rows = await get('/api/concepts');
    app.innerHTML = '<div class="wrap"><h1 style="font-size:40px">Concepts</h1><p class="muted">Every idea a course explained, with how often you have practiced it.</p>' +
      (rows.length ? '<ul class="clist">' + rows.map((c) => '<li><a href="#/c/' + enc(c.id) + '">' + esc(c.title) + '</a><span class="n">' +
        c.projects + (c.projects === 1 ? ' project' : ' projects') + '</span><span class="n">' + (c.done ? 'practiced ' + c.done + '×' : 'not practiced yet') + '</span></li>').join('') + '</ul>'
        : '<div class="empty"><p>No concepts yet. They appear as courses explain them.</p></div>') + '</div>';
    document.title = 'Concepts · shifu';
  }

  async function concept(id) {
    const c = await get('/api/concepts/' + enc(id));
    app.innerHTML = '<div class="wrap"><p class="crumb"><a href="#/concepts">Concepts</a></p><h1 style="font-size:40px;margin-bottom:20px">' + esc(c.title) + '</h1>' +
      (c.defs.length ? c.defs.map((d) => '<div class="cdef"><div class="from">Explained in <a href="#/p/' + enc(d.project) + '">' + esc(d.projectTitle) + '</a></div><div class="prose">' + d.html + '</div></div>').join('') : '') +
      '<h2 class="sec">Where you used it</h2>' +
      (c.uses.length ? '<ul class="uses">' + c.uses.map((u) => '<li><span class="d' + (u.done ? ' done' : '') + '"></span><span><a href="#/p/' + enc(u.project) + '/' + enc(u.step) + '">' + esc(u.stepTitle) + '</a> <span class="muted">in ' + esc(u.projectTitle) + '</span></span></li>').join('') + '</ul>'
        : '<p class="muted">No steps use it yet.</p>') + '</div>';
    document.title = c.title + ' · shifu';
  }

  /* search */

  function mark(text, terms) {
    let out = esc(text);
    terms.forEach((t) => {
      if (!t) return;
      const re = new RegExp('(' + esc(t).replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + ')', 'gi');
      out = out.replace(re, '<mark>$1</mark>');
    });
    return out;
  }

  async function search(query) {
    if (q.value !== query) q.value = query;
    if (!searchIndex) searchIndex = await get('/api/search');
    const terms = query.toLowerCase().split(/\s+/).filter(Boolean);
    const hits = terms.length ? searchIndex.filter((e) => {
      const hay = (e.title + ' ' + e.text).toLowerCase();
      return terms.every((t) => hay.includes(t));
    }).slice(0, 60) : [];
    const link = (e) => e.kind === 'concept' ? '#/c/' + enc(e.step) : e.kind === 'step' ? '#/p/' + enc(e.project) + '/' + enc(e.step) : '#/p/' + enc(e.project);
    const word = { project: 'project', step: 'step', concept: 'concept' };
    app.innerHTML = '<div class="wrap"><h1 style="font-size:32px;margin-bottom:16px">' + (terms.length ? 'Results for “' + esc(query) + '”' : 'Search') + '</h1>' +
      (terms.length && !hits.length ? '<p class="muted">Nothing matches. Try one word, or the name of a class or library.</p>' : '') +
      '<ul class="hits">' + hits.map((e) => '<li><a href="' + link(e) + '">' + mark(e.title, terms) + '</a><span class="w">' + word[e.kind] + '</span>' +
        (e.text ? '<p>' + mark(e.text, terms) + '</p>' : '') + '</li>').join('') + '</ul></div>';
    document.title = 'Search · shifu';
  }

  /* events */

  app.addEventListener('click', (ev) => {
    const t = ev.target.closest('button, a');
    if (!t) return;
    const d = t.dataset;
    if (d.copy !== undefined) return copy(copies[Number(d.copy)], d.msg);
    if (d.done) return toggleDone(d.done);
    if (d.file) return openFile(d.file);
    if (d.jump) {
      ev.preventDefault();
      const el = document.getElementById(d.jump);
      if (el) el.scrollIntoView({ block: 'start' });
      t.closest('details.drawer')?.removeAttribute('open');
      return;
    }
    if (d.rail) t.closest('details.drawer')?.removeAttribute('open');
    if (d.notes) {
      const box = document.getElementById(d.notes).querySelector('.notes');
      box.hidden = !box.hidden;
      if (!box.hidden) box.querySelector('textarea').focus();
      return;
    }
    if (d.ask) {
      setCurrent(d.ask);
      return copy('/shifu ask ' + cur.id + ' ' + d.ask + ' ', 'Copied. Paste it in Claude Code and type your question after it.');
    }
    if (d.pick) {
      const [i, j] = d.pick.split(':').map(Number);
      cur.prog.quiz[i] = j;
      showPick(i, j);
      return queueSave();
    }
    if (d.reveal) {
      const box = app.querySelector('[data-essay="' + d.reveal + '"] .model');
      box.hidden = false;
      return;
    }
    if (d.self) {
      const [i, v] = d.self.split(':');
      cur.prog.essays[i] = Object.assign({}, cur.prog.essays[i], { self: v });
      markSelf(i, v);
      return queueSave();
    }
  });

  app.addEventListener('input', (ev) => {
    const t = ev.target;
    if (!cur) return;
    if (t.dataset.note) {
      const v = t.value;
      if (v.trim()) cur.prog.notes[t.dataset.note] = v;
      else delete cur.prog.notes[t.dataset.note];
      queueSave();
    } else if (t.dataset.answer !== undefined) {
      const i = t.dataset.answer;
      cur.prog.essays[i] = Object.assign({}, cur.prog.essays[i], { answer: t.value });
      queueSave();
    }
  });

  function openFile(ref) {
    const f = cur && cur.p.files[ref];
    if (!f) return;
    document.getElementById('file-title').textContent = f.path;
    document.getElementById('file-lines').innerHTML = '<tbody>' + f.lines.map((l, i) => '<tr><td class="lnum">' + (i + 1) + '</td><td class="src">' + (l || ' ') + '</td></tr>').join('') + '</tbody>';
    document.getElementById('file-copy').onclick = () => copy(f.text, 'File copied');
    fileDlg.showModal();
  }

  document.querySelectorAll('dialog [data-close]').forEach((b) => b.addEventListener('click', () => b.closest('dialog').close()));

  document.getElementById('find').addEventListener('submit', (ev) => {
    ev.preventDefault();
    location.hash = '#/search?q=' + enc(q.value.trim());
  });
  q.addEventListener('input', () => {
    if (location.hash.startsWith('#/search')) history.replaceState(null, '', '#/search?q=' + enc(q.value.trim()));
    if (location.hash.startsWith('#/search')) search(q.value.trim());
  });

  let gWait = false;
  document.addEventListener('keydown', (ev) => {
    const tag = ev.target.tagName;
    if (tag === 'INPUT' || tag === 'TEXTAREA') {
      if (ev.key === 'Escape') ev.target.blur();
      return;
    }
    if (ev.metaKey || ev.ctrlKey || ev.altKey || document.querySelector('dialog[open]')) return;
    if (ev.key === '/') { ev.preventDefault(); q.focus(); q.select(); return; }
    if (ev.key === '?') { helpDlg.showModal(); return; }
    if (gWait && ev.key === 'h') { gWait = false; location.hash = '#/'; return; }
    if (ev.key === 'g') { gWait = true; setTimeout(() => { gWait = false; }, 900); return; }
    if (!cur) return;
    if (ev.key === 'j' || ev.key === 'k') {
      const ids = cur.steps.map((s) => s.id);
      const at = ids.indexOf(currentStep());
      const next = ids[Math.min(ids.length - 1, Math.max(0, at + (ev.key === 'j' ? 1 : -1)))];
      if (next) goTo(next, true);
    } else if (ev.key === 'x') {
      toggleDone(currentStep());
    }
  });

  window.addEventListener('hashchange', route);
  route();
}
