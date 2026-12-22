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
let tool = 0, worker;

const line = (tag, text, cls) => { const e = document.createElement(tag); e.textContent = text; if (cls) e.className = cls; return e; };

function show({ tool: k, text, result, error }) {
  button.disabled = false;
  if (error) { worker.terminate(); worker = undefined; out.replaceChildren(line('p', T.fail)); return; }
  if (k !== tool) return;
  if (k) { out.replaceChildren(line('p', result || T.badSum, result ? 'big' : '')); return; }
  const chars = [...text.normalize('NFC')], p = line('p', '', 'big'), unsure = [];
  let at = 0, fixed = 0;
  for (const i of result.issues || []) {
    const s = i.status === 'error' && i.suggestions && i.suggestions[0];
    if (!s) { unsure.push(i.word); continue; }
    p.append(chars.slice(at, i.offset).join(''), line('del', i.word), ' ', line('ins', s.word));
    at = i.offset + [...i.word].length; fixed++;
  }
  p.append(chars.slice(at).join(''));
  out.replaceChildren(...(fixed ? [line('p', T.found, 'cap'), p] : [line('p', T.ok)]), ...(unsure.length ? [line('p', T.unsure + ' ' + [...new Set(unsure)].join(', '))] : []));
}

form.addEventListener('submit', (e) => {
  e.preventDefault();
  if (!input.value.trim()) { input.focus(); return; }
  if (!worker) { worker = new Worker(files.worker); worker.onmessage = (m) => show(m.data); worker.onerror = () => show({ error: 1 }); out.replaceChildren(line('p', T.loading, 'wait')); }
  button.disabled = true;
  worker.postMessage({ files, tool, text: input.value });
});
form.querySelector('.tabs').addEventListener('pick', ({ detail: t }) => {
  texts[tool] = input.value;
  tool = [...t.parentNode.children].indexOf(t);
  form.querySelector('label').textContent = t.dataset.label;
  form.querySelector('[role=tabpanel]').setAttribute('aria-labelledby', t.id);
  input.value = texts[tool]; input.rows = tool === 1 ? 1 : 3; input.inputMode = tool === 1 ? 'decimal' : 'text';
  out.replaceChildren();
});
