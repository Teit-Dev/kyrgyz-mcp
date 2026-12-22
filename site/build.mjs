// Builds the site into site/dist without dependencies: node site/build.mjs
// Needs Go for the demo. On Cloudflare Pages see site/README.md.
import { execFileSync } from 'node:child_process';
import { cpSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { createHash } from 'node:crypto';
import { tmpdir } from 'node:os';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { T, LANGS, EXAMPLES, DEMO } from './content.mjs';

const here = dirname(fileURLToPath(import.meta.url)), root = dirname(here), dist = join(here, 'dist');
const SITE = 'https://kyrgyz-mcp.teit.dev', REPO = 'https://github.com/Teit-Dev/kyrgyz-mcp';
const run = (cmd, args, env = {}) => execFileSync(cmd, args, { cwd: root, encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'], env: { ...process.env, ...env } });

for (const [lang, t] of Object.entries(T)) for (const k of Object.keys(T.ru)) if (JSON.stringify(t[k])?.length === undefined || (Array.isArray(T.ru[k]) && t[k].length !== T.ru[k].length)) throw new Error(`${lang}: ${k}`);

rmSync(dist, { recursive: true, force: true });
cpSync(join(here, 'static'), dist, { recursive: true });
mkdirSync(join(dist, 'data'), { recursive: true });
mkdirSync(join(dist, 'licenses'));

// The demo: the same Go code as in the server, compiled for the browser.
const put = (name, body) => { const h = createHash('sha256').update(body).digest('hex').slice(0, 10); const f = name.replace('.', `-${h}.`); writeFileSync(join(dist, 'data', f), body); return '/data/' + f; };
const tmp = mkdtempSync(join(tmpdir(), 'kyrgyz-site-'));
run('go', ['build', '-trimpath', '-ldflags=-s -w', '-o', join(tmp, 'demo.wasm'), './site/wasm'], { GOOS: 'js', GOARCH: 'wasm' });
const from = process.env.PACKAGES ? ['--from', process.env.PACKAGES] : [];
run('go', ['run', './cmd/kyrgyz-mcp', 'data', 'install', ...from, 'morphology'], { KYRGYZ_MCP_DATA: join(tmp, 'data') });
const pack = join(tmp, 'data', readdirSync(join(tmp, 'data')).find((d) => d.startsWith('morphology-')));
const files = {
  wasm: put('demo.wasm', readFileSync(join(tmp, 'demo.wasm'))),
  words: put('analyser.att.bin', readFileSync(join(pack, 'analyser.att.gz'))),
  glue: put('wasm_exec.js', readFileSync(join(run('go', ['env', 'GOROOT']).trim(), 'lib/wasm/wasm_exec.js'))),
};
for (const f of ['COPYING', 'AUTHORS', 'README.md']) if (existsSync(join(pack, f))) cpSync(join(pack, f), join(dist, 'licenses', f === 'README.md' ? 'README.txt' : f + '.txt'));
cpSync(join(root, 'THIRD_PARTY_LICENSES'), join(dist, 'licenses', 'THIRD_PARTY.txt'));
rmSync(tmp, { recursive: true, force: true });
files.worker = put('worker.js', readFileSync(join(here, 'worker.js')));

const css = readFileSync(join(here, 'style.css'), 'utf8'), js = readFileSync(join(here, 'page.js'), 'utf8');
const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/"/g, '&quot;');
const pre = (s) => `<pre><code>${esc(s)}</code></pre>`;

// Shyrdak: a cross of ram horns, Ө is the heart of the pattern, Ң or Ү stands in the corners.
const HORN = 'M0 4V-34C0 -62 -14 -84 -36 -84C-54 -84 -62 -70 -59 -57C-56 -45 -41 -42 -35 -52M0 -34C0 -62 14 -84 36 -84C54 -84 62 -70 59 -57C56 -45 41 -42 35 -52';
const tile = (x, y, a) => `<g transform="translate(${x * 372 + 186} ${y * 372 + 186})"><rect x="-186.5" y="-186.5" width="373" height="373" fill="${a ? '#E9B53A' : '#0B4DB0'}"/><g fill="none" stroke="${a ? '#021D60' : '#fff'}" stroke-width="17" stroke-linecap="round" stroke-linejoin="round">${[0, 90, 180, 270].map((r) => `<path transform="rotate(${r}) translate(0 -68) scale(1.12)" d="${HORN}"/>`).join('')}</g><g fill="${a ? '#fff' : '#E9B53A'}" font-size="64" font-weight="800" text-anchor="middle">${[[-130, -108], [130, -108], [-130, 152], [130, 152]].map(([i, j]) => `<text x="${i}" y="${j}">${a ? 'Ң' : 'Ү'}</text>`).join('')}<path d="M0-66 66 0 0 66-66 0Z"/></g><text y="28" font-size="78" font-weight="700" fill="#021D60" text-anchor="middle">Ө</text></g>`;
const carpet = `<svg class="carpet" viewBox="0 0 744 1116" preserveAspectRatio="xMinYMid slice" aria-hidden="true">${[0, 1, 2].flatMap((y) => [0, 1].map((x) => tile(x, y, (x + y) % 2))).join('')}</svg>`;

const CLIENTS = { claude: 'Claude', chatgpt: 'ChatGPT', codex: 'Codex', cursor: 'Cursor', vscode: 'VS Code', code: 'Claude Code', local: 'LM Studio, Ollama' };
const command = (k, p) => ({
  codex: `codex mcp add kyrgyz -- ${p}`, code: `claude mcp add --scope user kyrgyz -- ${p}`,
  cursor: JSON.stringify({ mcpServers: { kyrgyz: { command: p } } }, null, 2),
  local: JSON.stringify({ mcpServers: { kyrgyz: { command: p } } }, null, 2),
  vscode: JSON.stringify({ servers: { kyrgyz: { type: 'stdio', command: p } } }, null, 2),
})[k];

function page(lang) {
  const t = T[lang], url = `${SITE}/${lang}/`;
  const steps = (k) => k === 'claude' ? t.claude : [t.prog, t.mac + pre('xattr -d com.apple.quarantine kyrgyz-mcp\n./kyrgyz-mcp data install') + `<p>${t.win}</p>`, t.add[k] + (command(k, t.path) ? pre(command(k, t.path)) : '')];
  const ld = { '@context': 'https://schema.org', '@type': 'SoftwareApplication', name: 'Kyrgyz MCP', description: t.desc, url, applicationCategory: 'UtilitiesApplication', operatingSystem: 'macOS, Windows, Linux', isAccessibleForFree: true, offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' }, license: 'https://www.apache.org/licenses/LICENSE-2.0', codeRepository: REPO, author: { '@type': 'Organization', name: 'Teit Dev', url: 'https://teit.dev' } };
  delete ld.codeRepository; ld.sameAs = REPO;
  return `<!doctype html>
<html lang="${lang}">
<head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>${esc(t.title)}</title><meta name="description" content="${esc(t.desc)}">
<link rel="canonical" href="${url}">
${Object.keys(T).map((l) => `<link rel="alternate" hreflang="${l}" href="${SITE}/${l}/">`).join('')}<link rel="alternate" hreflang="x-default" href="${SITE}/en/">
<meta property="og:type" content="website"><meta property="og:site_name" content="Kyrgyz MCP"><meta property="og:title" content="${esc(t.title)}"><meta property="og:description" content="${esc(t.desc)}"><meta property="og:url" content="${url}"><meta property="og:image" content="${SITE}/og/${lang}.jpg"><meta property="og:image:width" content="1200"><meta property="og:image:height" content="627"><meta name="twitter:card" content="summary_large_image">
<meta name="theme-color" content="#F4F8FF"><link rel="icon" href="/favicon.svg" type="image/svg+xml">
<style>${css}</style>
<noscript><style>.steps[hidden]{display:grid}.try,.pick{display:none}.apps{display:block}.steps{margin-top:2rem}.steps:before{content:attr(data-app);font-weight:700;color:var(--ink);margin-left:-1.6rem}</style></noscript>
<script type="application/ld+json">${JSON.stringify(ld).replace(/</g, '\\u003c')}</script>
</head>
<body>
<header class="wrap top">
  <a class="logo" href="https://teit.dev/${lang}/" aria-label="Teit Dev"><img src="/logo.svg" alt="" width="136" height="40"></a>
  <nav class="langs" aria-label="Language">${Object.entries(LANGS).map(([l, n]) => `<a href="/${l}/" hreflang="${l}" lang="${l}" title="${n}"${l === lang ? ' aria-current="page"' : ''}>${l.toUpperCase()}</a>`).join('')}</nav>
</header>
<main>
<section class="hero"><div class="wrap">
  <div class="say">
    <h1>${t.h1}</h1>
    <p class="lead">${t.lead}</p>
    <p class="go"><a class="btn" href="${REPO}/releases/latest/download/kyrgyz-mcp.mcpb">${t.get}</a><a class="more" href="#install">${t.other}</a></p>
  </div>${carpet}
</div></section>
<section class="try" id="try"><div class="wrap">
  <div><h2>${t.try}</h2><p>${t.tryLead}</p></div>
  <form class="demo" data-files='${JSON.stringify(files)}' data-t="${esc(JSON.stringify({ loading: t.loading, ok: t.ok, nothing: t.nothing, context: t.context, found: t.found, unsure: t.unsure, badSum: t.badSum, fail: t.fail }))}">
    <div class="tabs" role="tablist">${t.tabs.map((x, i) => `<button type="button" role="tab" id="tab${i}" aria-controls="panel" aria-selected="${!i}"${i ? ' tabindex="-1"' : ''} data-label="${esc(t.labels[i])}" data-sample="${esc(Object.values(DEMO)[i])}">${x}</button>`).join('')}</div>
    <div role="tabpanel" id="panel" aria-labelledby="tab0">
      <label for="in">${t.labels[0]}</label>
      <textarea id="in" rows="3" maxlength="2000" lang="ky" spellcheck="false">${DEMO.text}</textarea>
      <button class="btn gold">${t.check}</button>
      <div class="out" aria-live="polite"></div>
    </div>
  </form>
</div></section>
<section class="wrap install" id="install">
  <h2>${t.install}</h2><p class="lead">${t.installLead}</p>
  <div class="apps">
    <div class="pick" role="tablist" aria-orientation="vertical">${Object.entries(CLIENTS).map(([k, n], i) => `<button type="button" role="tab" id="app-${k}" aria-controls="how-${k}" aria-selected="${!i}"${i ? ' tabindex="-1"' : ''}>${n}${i ? '' : ` <small>${t.simple}</small>`}</button>`).join('')}</div>
    ${Object.keys(CLIENTS).map((k, i) => `<ol class="steps" role="tabpanel" id="how-${k}" aria-labelledby="app-${k}" data-app="${CLIENTS[k]}"${i ? ' hidden' : ''}>${steps(k).map((s) => `<li>${s}</li>`).join('')}</ol>`).join('')}
  </div>
</section>
<section class="wrap can"><h2>${t.can}</h2>
  <table>${t.tools.map((x, i) => `<tr><th scope="row">${x}</th><td lang="ky">${EXAMPLES[i]}</td></tr>`).join('')}</table>
</section>
<section class="wrap qa">${t.qa.map(([q, a]) => `<div><h3>${q}</h3><p>${a}</p></div>`).join('')}</section>
</main>
<footer><div class="wrap"><p>${t.foot} <a href="${REPO}">${t.src}</a></p><p class="lic">${t.lic}</p></div></footer>
<script>${js}</script>
</body></html>`;
}

for (const l of Object.keys(T)) {
  const html = page(l);
  if (/>undefined|undefined</.test(html)) throw new Error(`${l}: a text is missing`);
  mkdirSync(join(dist, l), { recursive: true });
  writeFileSync(join(dist, l, 'index.html'), html);
}
writeFileSync(join(dist, 'index.html'), `<!doctype html><html lang="en"><meta charset="utf-8"><title>Kyrgyz MCP</title><link rel="canonical" href="${SITE}/en/"><script>var l=(navigator.language||'en').slice(0,2).toLowerCase();location.replace('/'+(${JSON.stringify(Object.keys(T))}.indexOf(l)<0?'en':l)+'/')</script><noscript><meta http-equiv="refresh" content="0;url=/en/"></noscript></html>`);
writeFileSync(join(dist, '404.html'), `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><meta name="robots" content="noindex"><title>404: Kyrgyz MCP</title><style>body{font:18px/1.5 system-ui;margin:15vh auto;max-width:30rem;padding:0 1.5rem;color:#021D60}</style><h1>404</h1><p>There is no such page. <a href="/">Go to Kyrgyz MCP</a></p></html>`);
writeFileSync(join(dist, 'robots.txt'), `User-agent: *\nAllow: /\n\nSitemap: ${SITE}/sitemap.xml\n`);
writeFileSync(join(dist, 'sitemap.xml'), `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">${Object.keys(T).map((l) => `<url><loc>${SITE}/${l}/</loc>${Object.keys(T).map((a) => `<xhtml:link rel="alternate" hreflang="${a}" href="${SITE}/${a}/"/>`).join('')}</url>`).join('')}</urlset>\n`);
writeFileSync(join(dist, '_headers'), `/*
  Content-Security-Policy: default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; worker-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'
  X-Content-Type-Options: nosniff
  Referrer-Policy: strict-origin-when-cross-origin
/data/*
  Cache-Control: public, max-age=31536000, immutable
/fonts/*
  Cache-Control: public, max-age=2592000
`);
console.log('built', Object.keys(T).length, 'languages', files);
