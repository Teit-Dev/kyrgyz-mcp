// Tabs: arrow keys move between them, as in the ARIA pattern.
document.querySelectorAll('[role=tablist]').forEach((list) => {
  const tabs = [...list.children];
  const pick = (t) => tabs.forEach((x) => { x.setAttribute('aria-selected', x === t); x.tabIndex = x === t ? 0 : -1; });
  list.addEventListener('click', (e) => { const t = e.target.closest('[role=tab]'); if (t) { pick(t); list.dispatchEvent(new CustomEvent('pick', { detail: t })); } });
  list.addEventListener('keydown', (e) => {
    const d = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
    if (!d) return;
    e.preventDefault();
    const t = tabs[(tabs.indexOf(document.activeElement) + d + tabs.length) % tabs.length];
    t.focus(); t.click();
  });
});
document.querySelector('.pick').addEventListener('pick', ({ detail: t }) => document.querySelectorAll('.steps').forEach((s) => { s.hidden = s.id !== t.getAttribute('aria-controls'); }));

const form = document.querySelector('.demo'), input = form.querySelector('textarea'), out = form.querySelector('.out'), button = form.querySelector('.gold');
const files = JSON.parse(form.dataset.files), T = JSON.parse(form.dataset.t);
const texts = [...form.querySelectorAll('[role=tab]')].map((t) => t.dataset.sample);
let tool = 0, worker, busy = false;
const results = [];
const wait = (on) => { busy = on; button.setAttribute('aria-disabled', on); };

const line = (tag, text, cls) => { const e = document.createElement(tag); e.textContent = text; if (cls) e.className = cls; return e; };

function show({ tool: k, text, result, error }) {
  wait(false);
  if (error) { worker.terminate(); worker = undefined; out.replaceChildren(line('p', T.fail)); return; }
  results[k] = k ? [line('p', result || T.badSum, result ? 'big' : '')] : spelling(text, result);
  if (k === tool) out.replaceChildren(...results[k]); else out.replaceChildren();
}

function spelling(text, result) {
  if (!result.words) return [line('p', T.nothing)];
  const chars = [...text.normalize('NFC')], p = line('p', '', 'big'), unsure = [], doubt = [], errors = [];
  let at = 0, fixed = 0;
  for (const i of result.issues || []) {
    const s = i.suggestions && i.suggestions[0];
    if (i.status === 'context') doubt.push(i.word + ' → ' + s.word);
    else if (i.status === 'error' && s) i.offsets.forEach((o) => errors.push([o, i.word, s.word]));
    else unsure.push(i.word);
  }
  for (const [o, wrong, right] of errors.sort((a, b) => a[0] - b[0])) {
    p.append(chars.slice(at, o).join(''), line('del', wrong + ' '), line('ins', right));
    at = o + [...wrong].length; fixed++;
  }
  p.append(chars.slice(at).join(''));
  const notes = [[T.context, doubt], [T.unsure, unsure]].filter(([, l]) => l.length).map(([t, l]) => line('p', t + ' ' + [...new Set(l)].join(', ')));
  return [...(fixed ? [line('p', T.found, 'cap'), p] : notes.length ? [] : [line('p', T.ok)]), ...notes];
}

form.addEventListener('submit', (e) => {
  e.preventDefault();
  if (busy) return;
  if (!input.value.trim()) { input.focus(); return; }
  if (!worker) { worker = new Worker(files.worker); worker.onmessage = (m) => show(m.data); worker.onerror = () => show({ error: 1 }); out.replaceChildren(line('p', T.loading, 'wait')); }
  wait(true);
  worker.postMessage({ files, tool, text: input.value });
});
form.querySelector('.tabs').addEventListener('pick', ({ detail: t }) => {
  texts[tool] = input.value;
  tool = [...t.parentNode.children].indexOf(t);
  form.querySelector('label').textContent = t.dataset.label;
  form.querySelector('[role=tabpanel]').setAttribute('aria-labelledby', t.id);
  input.value = texts[tool]; input.rows = tool === 1 ? 1 : 3; input.inputMode = tool === 1 ? 'decimal' : 'text';
  if (busy) out.replaceChildren(line('p', T.loading, 'wait')); else out.replaceChildren(...(results[tool] || []));
});
