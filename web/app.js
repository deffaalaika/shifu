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

  const I18N = {
    en: {
      saving: 'Saving', saved: 'Saved', notSaved: 'Not saved, retrying',
      stopped: 'The website has stopped. Start it again with /shifu open in Claude Code.',
      courseChanged: 'This course was updated. Reload the page to continue.', reload: 'Reload',
      nothingHere: 'Nothing here', wentWrong: 'Something went wrong', gone: 'This page or project does not exist (any more).', backToProjects: 'Back to projects',
      projects: 'Projects', concepts: 'Concepts', lede: 'Built and verified first, then written up for you to build yourself.',
      inProgress: 'In progress', finished: 'Finished', continueTo: 'Continue: ', everyDone: 'Every step done', stepsOf: '{done} of {total} steps',
      planned: 'Planned, not pre-verified', verified: 'Built and verified first', practicedTitle: 'Concepts you have practiced',
      practicedEmpty: 'Each step you finish counts toward the concepts it teaches. They collect here.', allConcepts: 'All {n} concepts',
      noProjects: 'No projects yet', startHint: 'Start one in Claude Code, from the repo you are working in:', taskHint: '/shifu <the task or user story>',
      startAfter: 'Claude builds and verifies it first, then the steps appear here.',
      repo: 'Repo', branch: 'Branch', from: 'From', mode: 'Mode', ofSteps: 'of {n} steps', start: 'Start', continueAt: 'Continue at ', startAt: 'Start at ',
      doneOpenPR: 'Every step done. Open the pull request', overview: 'Overview', setup: 'Setup', pullRequest: 'Pull request', practice: 'Code review practice',
      conceptsHere: 'Concepts in this project', steps: 'Steps', what: 'What', why: 'Why', check: 'Check', watch: 'Watch out',
      addNote: 'Add a note', yourNotes: 'Your notes', askSenior: 'Ask senior', notePlaceholder: 'In your own words: what does this step do, and why this way?',
      markDone: 'Mark step {n} done', metBefore: 'You met this in another project',
      newFile: 'New file', wholeFile: 'Whole file', changeAround: 'Change around line {n}',
      ambiguous: 'Change at line {n}. This code appears more than once, so go by the line number.', findReplace: 'Find the first part, replace it with the second',
      renameFrom: 'Rename from {p}', deleteFile: 'Delete this file', generated: 'Generated file',
      generatedNote: 'Do not paste this one. Run the command in this step and the tool writes it for you.',
      copyFile: 'Copy file', copyNew: 'Copy new code', copyOld: 'Copy old code', copyReplacement: 'Copy replacement', copyFind: 'Copy text to find',
      copyCommand: 'Copy command', copy: 'Copy', commitOf: 'Commit {i} of {n}', inRepo: ' in {r}', pushNow: 'Push now', noPush: 'No push yet.',
      noPushWhy: 'Keep the commit local; you push after a later one.', reviewerAsks: 'If a reviewer asks', copyTitle: 'Copy title', copyDescription: 'Copy description',
      practiceIntro: 'Answer as you would in a review. Nothing here is graded by AI; check yourself against the explanation.',
      essayPlaceholder: 'Write your answer before you look.', showModel: 'Show the model answer', keyPoints: 'Key points', modelAnswer: 'Model answer',
      howDid: 'How did you do? ', got: 'Got it', partly: 'Partly', missed: 'Missed it',
      copied: 'Copied', askCopied: 'Copied. Paste it in Claude Code and type your question after it.', fileCopied: 'File copied',
      conceptsLede: 'Every idea a course explained, with how often you have practiced it.', nProjects: '{n} projects', oneProject: '1 project',
      practicedN: 'practiced {n}×', notPracticed: 'not practiced yet', noConcepts: 'No concepts yet. They appear as courses explain them.',
      explainedIn: 'Explained in ', whereUsed: 'Where you used it', inProject: 'in {p}', noUses: 'No steps use it yet.',
      resultsFor: 'Results for “{q}”', search: 'Search', noMatch: 'Nothing matches. Try one word, or the name of a class or library.',
      kindProject: 'project', kindStep: 'step', kindConcept: 'concept', searchPlaceholder: 'Search steps and concepts', close: 'Close', keyboard: 'Keyboard',
      keyMove: 'Next or previous step', keyDone: 'Mark the current step done, or undo', keySearch: 'Search', keyHome: 'Back to projects', keyHelp: 'This list',
    },
    id: {
      saving: 'Menyimpan', saved: 'Tersimpan', notSaved: 'Belum tersimpan, mencoba lagi',
      stopped: 'Website-nya berhenti. Jalankan lagi dengan /shifu open di Claude Code.',
      courseChanged: 'Kursus ini sudah diperbarui. Muat ulang halaman untuk lanjut.', reload: 'Muat ulang',
      nothingHere: 'Tidak ada apa-apa di sini', wentWrong: 'Ada yang salah', gone: 'Halaman atau project ini tidak ada (lagi).', backToProjects: 'Kembali ke daftar project',
      projects: 'Project', concepts: 'Konsep', lede: 'Dibangun dan diverifikasi dulu, lalu ditulis supaya kamu bisa membangunnya sendiri.',
      inProgress: 'Sedang dikerjakan', finished: 'Selesai', continueTo: 'Lanjut: ', everyDone: 'Semua step selesai', stepsOf: '{done} dari {total} step',
      planned: 'Rencana, belum diverifikasi', verified: 'Dibangun dan diverifikasi dulu', practicedTitle: 'Konsep yang sudah kamu latih',
      practicedEmpty: 'Setiap step yang kamu selesaikan menambah hitungan konsep yang diajarkannya. Semuanya terkumpul di sini.', allConcepts: 'Semua {n} konsep',
      noProjects: 'Belum ada project', startHint: 'Mulai dari Claude Code, di repo yang sedang kamu kerjakan:', taskHint: '/shifu <task atau user story>',
      startAfter: 'Claude membangun dan memverifikasinya dulu, lalu step-nya muncul di sini.',
      repo: 'Repo', branch: 'Branch', from: 'Dari', mode: 'Mode', ofSteps: 'dari {n} step', start: 'Mulai', continueAt: 'Lanjut di ', startAt: 'Mulai di ',
      doneOpenPR: 'Semua step selesai. Buka bagian pull request', overview: 'Gambaran', setup: 'Persiapan', pullRequest: 'Pull request', practice: 'Latihan code review',
      conceptsHere: 'Konsep di project ini', steps: 'Step', what: 'Apa', why: 'Kenapa', check: 'Cek', watch: 'Awas',
      addNote: 'Tambah catatan', yourNotes: 'Catatanmu', askSenior: 'Tanya senior', notePlaceholder: 'Dengan kata-katamu sendiri: step ini melakukan apa, dan kenapa begini?',
      markDone: 'Tandai step {n} selesai', metBefore: 'Kamu sudah ketemu ini di project lain',
      newFile: 'File baru', wholeFile: 'File utuh', changeAround: 'Perubahan sekitar baris {n}',
      ambiguous: 'Perubahan di baris {n}. Kode ini muncul lebih dari sekali, jadi pakai nomor barisnya.', findReplace: 'Cari bagian pertama, ganti dengan bagian kedua',
      renameFrom: 'Ganti nama dari {p}', deleteFile: 'Hapus file ini', generated: 'File hasil generate',
      generatedNote: 'Jangan di-paste. Jalankan perintah di step ini, file-nya dibuat oleh tool-nya.',
      copyFile: 'Salin file', copyNew: 'Salin kode baru', copyOld: 'Salin kode lama', copyReplacement: 'Salin pengganti', copyFind: 'Salin teks yang dicari',
      copyCommand: 'Salin perintah', copy: 'Salin', commitOf: 'Commit {i} dari {n}', inRepo: ' di {r}', pushNow: 'Push sekarang', noPush: 'Belum push.',
      noPushWhy: 'Simpan commit ini di lokal; push setelah commit berikutnya.', reviewerAsks: 'Kalau reviewer bertanya', copyTitle: 'Salin judul', copyDescription: 'Salin deskripsi',
      practiceIntro: 'Jawab seperti saat review. Tidak ada yang dinilai AI; cek sendiri dengan penjelasannya.',
      essayPlaceholder: 'Tulis jawabanmu sebelum melihat.', showModel: 'Lihat jawaban contoh', keyPoints: 'Poin kunci', modelAnswer: 'Jawaban contoh',
      howDid: 'Bagaimana hasilmu? ', got: 'Paham', partly: 'Sebagian', missed: 'Meleset',
      copied: 'Tersalin', askCopied: 'Tersalin. Tempel di Claude Code lalu ketik pertanyaanmu setelahnya.', fileCopied: 'File tersalin',
      conceptsLede: 'Setiap ide yang pernah dijelaskan kelas, dan seberapa sering kamu melatihnya.', nProjects: '{n} project', oneProject: '1 project',
      practicedN: 'dilatih {n}×', notPracticed: 'belum dilatih', noConcepts: 'Belum ada konsep. Konsep muncul saat kelas menjelaskannya.',
      explainedIn: 'Dijelaskan di ', whereUsed: 'Di mana kamu memakainya', inProject: 'di {p}', noUses: 'Belum ada step yang memakainya.',
      resultsFor: 'Hasil untuk “{q}”', search: 'Cari', noMatch: 'Tidak ada yang cocok. Coba satu kata, atau nama class atau library.',
      kindProject: 'project', kindStep: 'step', kindConcept: 'konsep', searchPlaceholder: 'Cari step dan konsep', close: 'Tutup', keyboard: 'Keyboard',
      keyMove: 'Step berikutnya atau sebelumnya', keyDone: 'Tandai step ini selesai, atau batalkan', keySearch: 'Cari', keyHome: 'Kembali ke daftar project', keyHelp: 'Daftar ini',
    },
  };
  let T = I18N.en;
  const t = (key, vars) => String(T[key] ?? I18N.en[key] ?? key).replace(/\{(\w+)\}/g, (_, k) => (vars && vars[k] !== undefined ? vars[k] : ''));

  function setLang(lang) {
    T = I18N[String(lang || '').toLowerCase().slice(0, 2)] || I18N.en;
    document.documentElement.lang = I18N[String(lang || '').slice(0, 2)] ? lang : 'en';
    document.querySelectorAll('[data-t]').forEach((el) => { el.textContent = t(el.dataset.t); });
    q.placeholder = t('searchPlaceholder');
  }
  const sealSVG = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6.5 12.5l3.6 3.6 7.4-8.2" fill="none" stroke="#fbeee9" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/></svg>';

  let cur = null; // { id, p, prog, qa, steps: [{id, title, label}] }
  let copies = [];
  let searchIndex = null;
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
    toast(msg || t('copied'));
  }

  /* saving progress */

  function setSave(text, cls) {
    saveEl.textContent = text;
    saveEl.className = 'save ' + (cls || '');
  }

  // Saves progress per project: a change waits 400 ms (more changes join it), a failed save is
  // retried every 3 s, and nothing depends on the page shown, so leaving a project right after a
  // change still saves it. leave() sends what is still waiting when the page closes.
  function makeSaver(put, show, timer) {
    const pending = new Map();
    let busy = false, handle = null, flight = Promise.resolve();
    const later = (ms) => { timer.clear(handle); handle = timer.set(run, ms); };
    function run() {
      if (busy || !pending.size) return flight;
      busy = true;
      flight = (async () => {
        let failed = false;
        while (pending.size && !failed) {
          const jobs = [...pending];
          pending.clear();
          for (const [id, prog] of jobs) {
            try { await put(id, prog, false); } catch { failed = true; if (!pending.has(id)) pending.set(id, prog); }
          }
        }
        busy = false;
        if (failed) { show('bad'); later(3000); } else show('ok');
      })();
      return flight;
    }
    return {
      queue(id, prog) { pending.set(id, prog); show('saving'); later(400); },
      async settle() { timer.clear(handle); await run(); await flight; },
      leave() { for (const [id, prog] of pending) put(id, prog, true).catch(() => {}); pending.clear(); },
    };
  }

  const built = {}; // project id -> the compile its page shows; the server refuses saves from an older one
  const saver = makeSaver(
    async (id, prog, keepalive) => {
      const r = await fetch('/api/projects/' + enc(id) + '/progress', {
        method: 'PUT',
        keepalive,
        headers: { 'Content-Type': 'application/json', 'X-Shifu': '1', 'X-Shifu-Built': built[id] || '' },
        body: JSON.stringify(prog),
      });
      if (r.status === 409) { notice('changed', t('courseChanged'), true); return; }
      if (!r.ok) throw new Error(String(r.status));
    },
    (state) => {
      if (!cur) return;
      if (state === 'saving') setSave(t('saving'), '');
      else if (state === 'ok') setSave(t('saved'), 'ok');
      else setSave(t('notSaved'), 'bad');
    },
    { set: (f, ms) => setTimeout(f, ms), clear: (h) => clearTimeout(h) },
  );

  function queueSave() {
    if (cur) saver.queue(cur.id, cur.prog);
  }

  /* notices: the website stopped, or the course changed under this page */

  let noticeEl = null;
  function notice(kind, text, reload) {
    if (!text) {
      if (noticeEl && (!kind || noticeEl.dataset.kind === kind)) { noticeEl.remove(); noticeEl = null; }
      return;
    }
    if (!noticeEl) {
      noticeEl = document.createElement('div');
      noticeEl.className = 'notice';
      noticeEl.setAttribute('role', 'status');
      document.body.appendChild(noticeEl);
    }
    noticeEl.dataset.kind = kind;
    noticeEl.textContent = text;
    if (reload) {
      const b = document.createElement('button');
      b.textContent = t('reload');
      b.addEventListener('click', () => location.reload());
      noticeEl.append(b);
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
      app.innerHTML = '<div class="wrap"><div class="empty"><h2>' + (e.status === 404 ? t('nothingHere') : t('wentWrong')) +
        '</h2><p class="muted">' + esc(e.status === 404 ? t('gone') : e.message) +
        '</p><p><a href="#/">' + t('backToProjects') + '</a></p></div></div>';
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
        ? '<a class="pn" href="#/p/' + enc(p.id) + '/' + enc(p.current.id) + '">' + t('continueTo') + esc(p.current.title) + '</a>'
        : '<span class="pn muted">' + t('everyDone') + '</span>';
      return '<li class="prow"><a class="pt" href="#/p/' + enc(p.id) + '">' + esc(p.title) + '</a>' +
        '<div class="pp"><div class="bar"><span style="width:' + pct + '%"></span></div>' +
        '<div class="pc"><span>' + t('stepsOf', { done: p.done, total: p.total }) + '</span><span>' + pct + '%</span></div></div>' +
        '<div class="pm">' + (p.repo ? '<span class="mono">' + esc(p.repo) + '</span>' : '') + '<span>' + esc(date(p.createdAt)) + '</span>' +
        (p.mode === 'plan' ? '<span>' + t('planned') + '</span>' : '') + '</div>' +
        (p.status === 'active' ? next : '') + '</li>';
    };
    const practiced = cons.filter((c) => c.done > 0).sort((a, b) => b.done - a.done).slice(0, 8);
    const side = '<aside class="side"><h2>' + t('practicedTitle') + '</h2>' +
      (practiced.length
        ? '<ol>' + practiced.map((c) => '<li><a href="#/c/' + enc(c.id) + '">' + esc(c.title) + '</a><span class="n">' + c.done + '×</span></li>').join('') + '</ol>'
        : '<p>' + t('practicedEmpty') + '</p>') +
      (cons.length ? '<p style="margin-top:12px"><a href="#/concepts">' + t('allConcepts', { n: cons.length }) + '</a></p>' : '') + '</aside>';
    const empty = '<div class="empty"><h2>' + t('noProjects') + '</h2><p>' + t('startHint') + '</p>' +
      '<pre><code>' + esc(t('taskHint')) + '</code></pre><p class="muted">' + t('startAfter') + '</p></div>';
    app.innerHTML = '<div class="wrap"><div class="home"><section><h1>' + t('projects') + '</h1>' +
      '<p class="lede">' + t('lede') + '</p>' +
      (list.length ? '' : empty) +
      (active.length ? '<h2 class="sec">' + t('inProgress') + '</h2><ul class="plist">' + active.map(row).join('') + '</ul>' : '') +
      (done.length ? '<h2 class="sec">' + t('finished') + '</h2><ul class="plist done">' + done.map(row).join('') + '</ul>' : '') +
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
    const whole = b.fileRef && p.files[b.fileRef] ? '<button class="btn quiet" type="button" data-file="' + esc(b.fileRef) + '">' + t('wholeFile') + '</button>' : '';
    let kind = '';
    let body = '';
    let btns = '';
    switch (b.kind) {
      case 'file': {
        const f = p.files[b.fileRef];
        kind = p.mode === 'plan' ? t('wholeFile') : t('newFile');
        btns = btn(t('copyFile'), b.copy);
        body = f ? fileRows(f.lines) : '';
        break;
      }
      case 'diff':
        kind = b.ambiguous
          ? '<span class="kind warn">' + t('ambiguous', { n: b.startLine }) + '</span>'
          : t('changeAround', { n: b.startLine });
        btns = btn(t('copyNew'), b.copy) + btn(t('copyOld'), b.copyOld) + whole;
        body = codeRows(b.rows || []);
        break;
      case 'edit':
        kind = t('findReplace');
        btns = btn(t('copyReplacement'), b.copy) + btn(t('copyFind'), b.copyOld);
        body = codeRows(b.rows || []);
        break;
      case 'rename':
        kind = t('renameFrom', { p: esc(b.oldPath) });
        btns = btn('Copy command', b.command);
        body = '<div class="note"><code>' + esc(b.command) + '</code></div>';
        break;
      case 'delete':
        kind = t('deleteFile');
        btns = btn('Copy command', b.command);
        body = '<div class="note"><code>' + esc(b.command) + '</code></div>';
        break;
      case 'generated':
        kind = t('generated');
        body = '<div class="note">' + t('generatedNote') + '</div>';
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
    return '<div class="cmd"><code>' + esc(text) + '</code><button class="btn" type="button" data-copy="' + keep(text) + '">' + t('copy') + '</button></div>';
  }

  function stepHTML(m, s, p, seen) {
    const label = m.index + '.' + s.index;
    const note = cur.prog.notes[s.id] || '';
    const answers = cur.qa.filter((a) => a.step === s.id);
    const blocks = (s.blocks || []).map((b) => block(b, p)).join('');
    const chips = (s.concepts || []).map((c) =>
      '<a class="chip' + (seen.has(c) ? ' seen' : '') + '" href="#/c/' + enc(c) + '"' + (seen.has(c) ? ' title="' + esc(t('metBefore')) + '"' : '') + '>' + esc(conceptTitle(c, p)) + '</a>').join('');
    return '<div class="step" id="' + esc(s.id) + '" data-step="' + esc(s.id) + '">' +
      '<div class="step-head"><button class="seal" type="button" data-done="' + esc(s.id) + '" aria-pressed="false" aria-label="' + esc(t('markDone', { n: label })) + '">' + sealSVG + '</button>' +
      '<h3><span class="num">' + label + '</span>' + esc(s.title) + '</h3></div>' +
      '<div class="step-body">' + part(t('what'), s.whatHtml) + '</div>' + blocks +
      '<div class="step-body">' + part(t('why'), s.whyHtml, 'why') + part(t('check'), s.verifyHtml) + part(t('watch'), s.watchHtml, 'watch') + '</div>' +
      '<div class="foot">' + chips + '<span class="sp"></span>' +
      '<button class="btn quiet" type="button" data-notes="' + esc(s.id) + '">' + (note ? t('yourNotes') : t('addNote')) + '</button>' +
      '<button class="btn quiet" type="button" data-ask="' + esc(s.id) + '">' + t('askSenior') + '</button></div>' +
      '<div class="notes"' + (note ? '' : ' hidden') + '><textarea data-note="' + esc(s.id) + '" placeholder="' + esc(t('notePlaceholder')) + '">' + esc(note) + '</textarea></div>' +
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
    return '<div class="commit"><div class="top2"><span class="ck">' + t('commitOf', { i, n }) + (repoCount > 1 ? t('inRepo', { r: esc(m.repo) }) : '') + '</span>' +
      '<span class="subj">' + esc(c.subject) + '</span></div>' +
      (c.whyHtml ? '<div class="why prose">' + c.whyHtml + '</div>' : '') +
      (c.commands || []).map(cmd).join('') +
      '<div class="push">' + (push.when === 'now'
        ? '<span class="ck now">' + t('pushNow') + '</span>' + cmd(push.command)
        : '<span class="ck">' + t('noPush') + '</span> <span class="muted">' + t('noPushWhy') + '</span>') +
      (push.whyHtml ? '<div class="prose" style="margin-top:8px">' + push.whyHtml + '</div>' : '') + '</div></div>';
  }

  async function project(id, stepId) {
    if (cur && cur.id === id && app.querySelector('.proj')) {
      if (stepId) goTo(stepId, true);
      return;
    }
    await saver.settle(); // its last changes first, so they are in what we load
    const base = '/api/projects/' + enc(id);
    const [p, prog, qa, cons] = await Promise.all([get(base), get(base + '/progress'), get(base + '/qa'), get('/api/concepts').catch(() => [])]);
    copies = [];
    cur = { id, p, prog, qa, steps: [] };
    built[id] = p.built || '';
    const seen = new Set(cons.filter((c) => c.projects > 1).map((c) => c.id));
    p.modules.forEach((m) => m.steps.forEach((s) => cur.steps.push({ id: s.id, title: s.title, label: m.index + '.' + s.index })));
    const repos = p.repos || [];
    const perRepo = {};
    p.modules.forEach((m) => { perRepo[m.repo] = (perRepo[m.repo] || 0) + 1; });
    const counter = {};

    const rail = '<a class="rlink" href="#overview" data-jump="overview">' + t('overview') + '</a><a class="rlink" href="#setup" data-jump="setup">' + t('setup') + '</a>' +
      p.modules.map((m) => '<div class="rmod"><div class="rmt"><span class="num">' + m.index + '</span><span>' + esc(m.title) + '</span></div><ol>' +
        m.steps.map((s) => '<li><a href="#/p/' + enc(id) + '/' + enc(s.id) + '" data-rail="' + esc(s.id) + '"><span class="d"></span><span class="t">' + esc(s.title) + '</span></a></li>').join('') +
        '</ol></div>').join('') +
      (p.pr ? '<a class="rlink" style="margin-top:16px" href="#pr" data-jump="pr">' + t('pullRequest') + '</a>' : '') +
      (p.practice ? '<a class="rlink" href="#practice" data-jump="practice">' + t('practice') + '</a>' : '');

    const facts = (repos.length ? '<div><dt>' + t('repo') + '</dt><dd class="mono">' + repos.map((r) => esc(r.name)).join(', ') + '</dd></div>' : '') +
      (repos.length ? '<div><dt>' + t('branch') + '</dt><dd><code>' + esc(repos[0].branch) + '</code></dd></div>' : '') +
      (repos.length ? '<div><dt>' + t('from') + '</dt><dd class="mono">' + esc(repos[0].base) + '</dd></div>' : '') +
      '<div><dt>' + t('mode') + '</dt><dd' + (p.mode === 'plan' ? ' class="warn">' + t('planned') : '>' + t('verified')) + '</dd></div>';

    const screens = (sec) => (sec.screens && sec.screens.length)
      ? '<div class="screens">' + sec.screens.map((s) => '<figure><img loading="lazy" src="/files/' + enc(id) + '/' + s.src.split('/').map(enc).join('/') + '" alt="' + esc(s.caption) + '"><figcaption>' + esc(s.caption) + '</figcaption></figure>').join('') + '</div>'
      : '';

    const modules = p.modules.map((m) => {
      counter[m.repo] = (counter[m.repo] || 0) + 1;
      return '<section class="module" id="' + esc(m.id) + '"><h2><span class="num">' + m.index + '</span>' + esc(m.title) + '</h2>' +
        (m.goalHtml ? '<div class="goal prose">' + m.goalHtml + '</div>' : '') +
        m.steps.map((s) => stepHTML(m, s, p, seen)).join('') +
        commitHTML(m, counter[m.repo], perRepo[m.repo], repos.length) +
        (m.reviewer || []).map((r) => '<details class="rev"><summary><span class="rk">' + t('reviewerAsks') + '</span><span>' + r.qHtml + '</span></summary><div class="prose">' + r.aHtml + '</div></details>').join('') +
        '</section>';
    }).join('');

    const pr = p.pr ? '<section id="pr" class="module"><h2>' + t('pullRequest') + '</h2><div class="prbox"><div class="t"><code>' + esc(p.pr.title) + '</code>' +
      '<button class="btn" type="button" data-copy="' + keep(p.pr.title) + '">' + t('copyTitle') + '</button>' +
      '<button class="btn" type="button" data-copy="' + keep(p.pr.bodyText) + '">' + t('copyDescription') + '</button></div><div class="prose">' + p.pr.bodyHtml + '</div></div></section>' : '';

    const practice = p.practice ? '<section id="practice" class="module"><h2>' + t('practice') + '</h2>' +
      '<p class="muted prose">' + t('practiceIntro') + '</p>' +
      (p.practice.quiz || []).map((qz, i) => '<div class="quiz" data-quiz="' + i + '"><div class="prose">' + qz.qHtml + '</div><div class="opts">' +
        qz.options.map((o, j) => '<button class="opt" type="button" data-pick="' + i + ':' + j + '">' + o + '</button>').join('') +
        '</div><div class="explain prose" hidden>' + qz.explainHtml + '</div></div>').join('') +
      (p.practice.essays || []).map((es, i) => '<div class="essay" data-essay="' + i + '"><div class="prose">' + es.qHtml + '</div>' +
        '<textarea data-answer="' + i + '" placeholder="' + esc(t('essayPlaceholder')) + '">' + esc((cur.prog.essays[i] || {}).answer || '') + '</textarea>' +
        '<button class="btn" type="button" data-reveal="' + i + '">' + t('showModel') + '</button>' +
        '<div class="model" hidden><div class="lab">' + t('keyPoints') + '</div><ul>' + es.keyPoints.map((k) => '<li>' + k + '</li>').join('') + '</ul>' +
        '<div class="lab">' + t('modelAnswer') + '</div><div class="prose">' + es.modelHtml + '</div>' +
        '<div class="self">' + t('howDid') + [['got', t('got')], ['partly', t('partly')], ['missed', t('missed')]].map(([v, l]) =>
          '<button class="btn" type="button" data-self="' + i + ':' + v + '" aria-pressed="false">' + l + '</button>').join('') + '</div></div></div>').join('') +
      '</section>' : '';

    const concepts = (p.concepts || []).length ? '<section class="module"><h2>' + t('conceptsHere') + '</h2><ul class="uses">' +
      p.concepts.map((c) => '<li><span></span><span><a href="#/c/' + enc(c.id) + '">' + esc(c.title) + '</a></span></li>').join('') + '</ul></section>' : '';

    app.innerHTML = '<div class="wrap proj"><header class="phead"><div><p class="crumb"><a href="#/">' + t('projects') + '</a></p><h1>' + esc(p.title) + '</h1>' +
      '<dl class="facts">' + facts + '</dl></div>' +
      '<div class="prog"><div class="big"><span id="doneN">0</span><span class="of">' + t('ofSteps', { n: cur.steps.length }) + '</span></div>' +
      '<div class="bar"><span id="doneBar" style="width:0"></span></div><a id="cont" class="cont" href="#/p/' + enc(id) + '">' + t('start') + '</a></div></header>' +
      '<details class="drawer"><summary>' + t('steps') + '</summary><nav class="rail" aria-label="Steps">' + rail + '</nav></details>' +
      '<div class="pgrid"><nav class="rail" aria-label="Steps">' + rail + '</nav><article class="body">' +
      '<section id="overview"><h2>' + t('overview') + '</h2><div class="prose">' + p.overview.html + '</div>' + screens(p.overview) + '</section>' +
      '<section id="setup" class="module"><h2>' + t('setup') + '</h2><div class="prose">' + p.setup.html + '</div>' + screens(p.setup) + '</section>' +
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
      cont.textContent = (done ? t('continueAt') : t('startAt')) + next.label + ' ' + next.title;
      cont.href = '#/p/' + enc(cur.id) + '/' + enc(next.id);
      delete cont.dataset.jump;
    } else {
      const target = cur.p.pr ? 'pr' : cur.p.practice ? 'practice' : 'overview';
      cont.textContent = cur.p.pr ? t('doneOpenPR') : t('everyDone');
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
    app.innerHTML = '<div class="wrap"><h1 style="font-size:40px">' + t('concepts') + '</h1><p class="muted">' + t('conceptsLede') + '</p>' +
      (rows.length ? '<ul class="clist">' + rows.map((c) => '<li><a href="#/c/' + enc(c.id) + '">' + esc(c.title) + '</a><span class="n">' +
        (c.projects === 1 ? t('oneProject') : t('nProjects', { n: c.projects })) + '</span><span class="n">' + (c.done ? t('practicedN', { n: c.done }) : t('notPracticed')) + '</span></li>').join('') + '</ul>'
        : '<div class="empty"><p>' + t('noConcepts') + '</p></div>') + '</div>';
    document.title = 'Concepts · shifu';
  }

  async function concept(id) {
    const c = await get('/api/concepts/' + enc(id));
    app.innerHTML = '<div class="wrap"><p class="crumb"><a href="#/concepts">' + t('concepts') + '</a></p><h1 style="font-size:40px;margin-bottom:20px">' + esc(c.title) + '</h1>' +
      (c.defs.length ? c.defs.map((d) => '<div class="cdef"><div class="from">' + t('explainedIn') + '<a href="#/p/' + enc(d.project) + '">' + esc(d.projectTitle) + '</a></div><div class="prose">' + d.html + '</div></div>').join('') : '') +
      '<h2 class="sec">' + t('whereUsed') + '</h2>' +
      (c.uses.length ? '<ul class="uses">' + c.uses.map((u) => '<li><span class="d' + (u.done ? ' done' : '') + '"></span><span><a href="#/p/' + enc(u.project) + '/' + enc(u.step) + '">' + esc(u.stepTitle) + '</a> <span class="muted">' + t('inProject', { p: esc(u.projectTitle) }) + '</span></span></li>').join('') + '</ul>'
        : '<p class="muted">' + t('noUses') + '</p>') + '</div>';
    document.title = c.title + ' · shifu';
  }

  /* search */

  function mark(text, terms) {
    // Find matches in the raw text, then escape each piece: a query can never land inside
    // an HTML entity such as &amp;.
    const raw = String(text ?? '');
    const lower = raw.toLowerCase();
    const ranges = [];
    terms.forEach((term) => {
      const t = String(term).toLowerCase();
      if (!t) return;
      for (let i = lower.indexOf(t); i !== -1; i = lower.indexOf(t, i + t.length)) ranges.push([i, i + t.length]);
    });
    if (!ranges.length) return esc(raw);
    ranges.sort((a, b) => a[0] - b[0]);
    const merged = [];
    ranges.forEach(([from, to]) => {
      const last = merged[merged.length - 1];
      if (last && from <= last[1]) last[1] = Math.max(last[1], to);
      else merged.push([from, to]);
    });
    let out = '';
    let pos = 0;
    merged.forEach(([from, to]) => {
      out += esc(raw.slice(pos, from)) + '<mark>' + esc(raw.slice(from, to)) + '</mark>';
      pos = to;
    });
    return out + esc(raw.slice(pos));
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
    const word = { project: t('kindProject'), step: t('kindStep'), concept: t('kindConcept') };
    app.innerHTML = '<div class="wrap"><h1 style="font-size:32px;margin-bottom:16px">' + (terms.length ? t('resultsFor', { q: esc(query) }) : t('search')) + '</h1>' +
      (terms.length && !hits.length ? '<p class="muted">' + t('noMatch') + '</p>' : '') +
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
      return copy('/shifu ask ' + cur.id + ' ' + d.ask + ' ', t('askCopied'));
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
    document.getElementById('file-copy').onclick = () => copy(f.text, t('fileCopied'));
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
  window.addEventListener('pagehide', () => saver.leave());

  // The website runs only while it is used: an open page says so every minute, and the server
  // stops on its own 30 minutes after the last page closed.
  setInterval(() => {
    fetch('/api/health', { cache: 'no-store' })
      .then((r) => { if (!r.ok) throw new Error(String(r.status)); notice('stopped', ''); })
      .catch(() => notice('stopped', t('stopped')));
  }, 60000);
  get('/api/settings').then((s) => setLang(s.language)).catch(() => setLang('en')).finally(route);
}
