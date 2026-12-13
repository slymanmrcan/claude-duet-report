package main

const pageTpl = `{{define "row" -}}
<li class="row feed-{{.Feed}}" id="{{.ID}}">
  <div class="r-body">
    <div class="r-top">
      <a class="r-title" href="{{(index .Links 0).URL}}" rel="noopener" target="_blank">{{.Title}}</a>
      <svg class="r-arrow" viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M5 11 11 5M6 5h5v5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>
    </div>
    <p class="r-sum">{{.Summary}}</p>
    <div class="r-meta">
      <span class="r-feed"><i class="g"></i>{{feedTitle .Feed}}</span>
      <span class="r-dom">{{domain .}}</span>
      {{- if hm .}}<time datetime="{{iso .}}">{{hm .}}</time>{{end}}
      {{- range $i, $l := .Links}}{{if $i}}<a class="r-link" href="{{$l.URL}}" rel="noopener" target="_blank">{{$l.Title}} ↗</a>{{end}}{{end}}
      {{- with .Tags}}<span class="pills">{{range .}}<button type="button" class="pill" data-tag="{{.}}">{{.}}</button>{{end}}</span>{{end}}
    </div>
  </div>
  <a class="r-anchor" href="#{{.ID}}" aria-label="Bu kaydın bağlantısı">#</a>
</li>
{{- end}}<!doctype html>
<html lang="tr" data-theme="dark">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} · claude-duet</title>
<meta name="description" content="Claude Duet özet arşivi: AI haberleri, yeni repolar, dil güncellemeleri">
<meta name="theme-color" content="#0b0b0d">
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect width='32' height='32' rx='8' fill='%230b0b0d'/%3E%3Ccircle cx='13' cy='16' r='7' fill='none' stroke='%23e8e8ec' stroke-width='2.5'/%3E%3Ccircle cx='19' cy='16' r='7' fill='none' stroke='%23d97757' stroke-width='2.5'/%3E%3C/svg%3E">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Geist:wght@400;500;600;700&family=JetBrains+Mono:wght@400;500&display=swap">
<link rel="stylesheet" href="{{.Root}}style.css?v={{.CSSv}}">
<link rel="alternate" type="application/rss+xml" title="{{.RSSTitle}}" href="{{.Root}}{{.RSS}}">
<script>try{var t=localStorage.getItem("theme");if(t)document.documentElement.dataset.theme=t}catch(e){}</script>
</head>
<body class="{{if .Home}}is-home{{else}}is-feed{{end}}">
<header class="hd">
  <div class="w hd-top">
    <a class="brand" href="{{.Root}}" aria-label="claude-duet ana sayfa">
      <svg class="mark" viewBox="0 0 32 32" width="26" height="26" aria-hidden="true"><circle cx="13" cy="16" r="7.5" fill="none" stroke="currentColor" stroke-width="2.4"/><circle cx="19" cy="16" r="7.5" fill="none" stroke="var(--accent)" stroke-width="2.4"/></svg>
      <span class="brand-name">claude-duet</span><span class="brand-sub">/report</span>
    </a>
    <div class="hd-act">
      <label class="search">
        <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><circle cx="7" cy="7" r="4.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="m10.5 10.5 3 3" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>
        <input id="q" type="search" placeholder="Ara" autocomplete="off" aria-label="Ara">
        <kbd>/</kbd>
      </label>
      <a class="ib" href="{{.Root}}{{.RSS}}" title="{{.RSSTitle}} (RSS)" aria-label="RSS">
        <svg viewBox="0 0 16 16" width="15" height="15" aria-hidden="true"><path d="M3 2.5a10.5 10.5 0 0 1 10.5 10.5M3 6.5A6.5 6.5 0 0 1 9.5 13" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/><circle cx="3.75" cy="12.25" r="1.25" fill="currentColor"/></svg>
      </a>
      <button class="ib" id="theme" type="button" title="Tema" aria-label="Açık / koyu tema">
        <svg class="i-sun" viewBox="0 0 16 16" width="15" height="15" aria-hidden="true"><circle cx="8" cy="8" r="3" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M8 1.5v1.5M8 13v1.5M1.5 8H3M13 8h1.5M3.4 3.4l1 1M11.6 11.6l1 1M3.4 12.6l1-1M11.6 4.4l1-1" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>
        <svg class="i-moon" viewBox="0 0 16 16" width="15" height="15" aria-hidden="true"><path d="M13.5 9.5A5.5 5.5 0 0 1 6.5 2.5a5.5 5.5 0 1 0 7 7z" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/></svg>
      </button>
    </div>
  </div>
  <nav class="w tabs" aria-label="Akışlar">
    <a class="tab{{if eq .Active ""}} on{{end}}" href="{{.Root}}">Genel bakış<span class="n">{{.Total}}</span></a>
    {{- range .Feeds}}
    <a class="tab feed-{{.ID}}{{if eq .ID $.Active}} on{{end}}" href="{{$.Root}}{{.ID}}/"><i class="g"></i>{{.Title}}<span class="n">{{index $.Counts .ID}}</span></a>
    {{- end}}
  </nav>
</header>

<main class="w">
{{- if .Home}}
  <section class="hero">
    <p class="eyebrow">Son güncelleme</p>
    <h1>{{if .DayLabel}}{{.DayLabel}}{{else}}Henüz kayıt yok{{end}}</h1>
    <p class="sub">AI haberleri, yeni repolar ve dil güncellemeleri. Her şey düz JSON, RSS ile takip edilebilir.</p>
  </section>

  {{- range .Sections}}
  <section class="fs feed-{{.Feed.ID}}" data-block>
    <div class="fs-h">
      <i class="g"></i>
      <h2>{{.Feed.Title}}</h2>
      <span class="n">{{len .Items}}</span>
      <a class="fs-more" href="{{$.Root}}{{.Feed.ID}}/">Tümü <span aria-hidden="true">→</span></a>
    </div>
    {{- if .Items}}
    <ol class="list">{{range .Items}}{{template "row" .}}{{end}}</ol>
    {{- else}}
    <p class="none">Bu gün kayıt yok.</p>
    {{- end}}
  </section>
  {{- end}}

  {{- if .Groups}}
  <h2 class="sep">Önceki günler</h2>
  {{- end}}
{{- else}}
  <section class="hero hero-feed feed-{{.Active}}">
    <p class="eyebrow"><i class="g"></i>Akış</p>
    <h1>{{.Heading}}</h1>
    <p class="sub">{{.Sub}} <span class="dim">· {{.Count}} kayıt</span></p>
  </section>
  {{- if not .Groups}}<p class="none">Henüz kayıt yok.</p>{{end}}
{{- end}}

  {{- range .Groups}}
  <section class="day" data-block>
    <h3 class="day-h">{{.Label}}</h3>
    <ol class="list">{{range .Items}}{{template "row" .}}{{end}}</ol>
  </section>
  {{- end}}

  <p class="none" id="nohit" hidden>Aramaya uyan kayıt yok.</p>
  {{- with .More}}<p class="none">{{.}}</p>{{end}}
  {{- with .Years}}<nav class="years" aria-label="Yıllık arşiv"><span>Arşiv</span>{{range .}}<a href="{{.}}/">{{.}}</a>{{end}}</nav>{{end}}
</main>

<footer class="w ft">
  <div class="ft-links">
    <a href="{{.Root}}feed.xml">rss: tümü</a>
    {{- range .Feeds}}<a href="{{$.Root}}{{.ID}}/feed.xml">rss: {{.ID}}</a>{{end}}
    <a href="{{.Root}}api/items.json">json</a>
  </div>
  <div class="ft-built">derleme {{.Built}}</div>
</footer>

<script>
(function () {
  var root = document.documentElement;
  document.getElementById("theme").addEventListener("click", function () {
    root.dataset.theme = root.dataset.theme === "light" ? "dark" : "light";
    try { localStorage.setItem("theme", root.dataset.theme) } catch (e) {}
  });

  var q = document.getElementById("q");
  var rows = [].slice.call(document.querySelectorAll(".row"));
  var blocks = [].slice.call(document.querySelectorAll("[data-block]"));
  var sep = document.querySelector(".sep");
  var nohit = document.getElementById("nohit");
  rows.forEach(function (r) { r._t = r.textContent.toLocaleLowerCase("tr") });
  function run() {
    var words = q.value.toLocaleLowerCase("tr").split(/\s+/).filter(Boolean);
    var any = false;
    rows.forEach(function (r) {
      var ok = words.every(function (w) { return r._t.indexOf(w) >= 0 });
      r.hidden = !ok; if (ok) any = true;
    });
    blocks.forEach(function (b) {
      var has = b.querySelector(".row:not([hidden])");
      b.hidden = words.length > 0 && !has;
    });
    if (sep) sep.hidden = words.length > 0 && !document.querySelector(".day .row:not([hidden])");
    nohit.hidden = any || !rows.length || !words.length;
  }
  q.addEventListener("input", run);
  document.addEventListener("keydown", function (e) {
    if (e.key === "/" && document.activeElement !== q) { e.preventDefault(); q.focus(); }
    else if (e.key === "Escape" && document.activeElement === q) { q.value = ""; run(); q.blur(); }
  });
  document.addEventListener("click", function (e) {
    var t = e.target.closest && e.target.closest(".pill");
    if (t) { q.value = t.dataset.tag; run(); q.focus(); return; }
    var r = e.target.closest && e.target.closest(".row");
    if (r && !e.target.closest("a,button")) r.classList.toggle("open");
  });
  if (location.hash.length > 1) {
    var el = document.getElementById(decodeURIComponent(location.hash.slice(1)));
    if (el) el.classList.add("hit", "open");
  }
})();
</script>
</body>
</html>
`

const styleCSS = `:root {
  --bg: #0b0b0d;
  --bg-2: #111114;
  --surface: #131317;
  --surface-h: #18181d;
  --line: #222228;
  --line-2: #2c2c34;
  --text: #ececf1;
  --text-2: #b4b4bd;
  --muted: #7c7c87;
  --accent: #d97757;
  --f-ai-news: #a78bfa;
  --f-repos: #4ade80;
  --f-lang-updates: #60a5fa;
  --glow: rgba(217, 119, 87, .10);
  --sans: "Geist", ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
  --mono: "JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  color-scheme: dark;
}
:root[data-theme="light"] {
  --bg: #fafaf9;
  --bg-2: #f3f3f1;
  --surface: #ffffff;
  --surface-h: #fbfbfa;
  --line: #e7e6e3;
  --line-2: #d9d8d4;
  --text: #121214;
  --text-2: #45454c;
  --muted: #78787f;
  --accent: #c15f3c;
  --f-ai-news: #7c3aed;
  --f-repos: #15803d;
  --f-lang-updates: #2563eb;
  --glow: rgba(193, 95, 60, .07);
  color-scheme: light;
}

*, *::before, *::after { box-sizing: border-box; }
html { -webkit-text-size-adjust: 100%; scroll-padding-top: 130px; }
body {
  margin: 0; min-height: 100vh; color: var(--text); font: 15px/1.6 var(--sans);
  background:
    radial-gradient(900px 380px at 50% -140px, var(--glow), transparent 70%),
    var(--bg);
  -webkit-font-smoothing: antialiased; -moz-osx-font-smoothing: grayscale;
}
a { color: inherit; text-decoration: none; }
[hidden] { display: none !important; }
:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; border-radius: 6px; }
.w { width: 100%; max-width: 860px; margin: 0 auto; padding: 0 24px; }

.feed-ai-news { --f: var(--f-ai-news); }
.feed-repos { --f: var(--f-repos); }
.feed-lang-updates { --f: var(--f-lang-updates); }
.g { width: 7px; height: 7px; border-radius: 2px; background: var(--f, var(--muted)); display: inline-block; flex: none; box-shadow: 0 0 0 3px color-mix(in srgb, var(--f, var(--muted)) 18%, transparent); }

/* header */
.hd {
  position: sticky; top: 0; z-index: 20;
  background: color-mix(in srgb, var(--bg) 80%, transparent);
  backdrop-filter: blur(14px) saturate(140%); -webkit-backdrop-filter: blur(14px) saturate(140%);
  border-bottom: 1px solid var(--line);
}
.hd-top { display: flex; align-items: center; justify-content: space-between; gap: 16px; height: 60px; }
.brand { display: flex; align-items: center; gap: 10px; color: var(--text); }
.mark { flex: none; }
.brand-name { font: 600 15px/1 var(--mono); letter-spacing: -.02em; }
.brand-sub { font: 400 15px/1 var(--mono); color: var(--muted); margin-left: -6px; }
.hd-act { display: flex; align-items: center; gap: 6px; }
.search {
  display: flex; align-items: center; gap: 8px; height: 34px; padding: 0 8px 0 11px; width: 220px;
  border: 1px solid var(--line); border-radius: 9px; background: var(--bg-2); color: var(--muted);
  transition: border-color .15s, background .15s;
}
.search:focus-within { border-color: var(--line-2); background: var(--surface); }
.search input { flex: 1; min-width: 0; border: 0; outline: 0; background: none; color: var(--text); font: 400 13.5px var(--sans); }
.search input::placeholder { color: var(--muted); }
.search input::-webkit-search-cancel-button { display: none; }
kbd {
  font: 500 11px/1 var(--mono); color: var(--muted); padding: 3px 6px; border-radius: 5px;
  border: 1px solid var(--line-2); background: var(--surface);
}
.ib {
  display: grid; place-items: center; width: 34px; height: 34px; border-radius: 9px; cursor: pointer;
  border: 1px solid transparent; background: none; color: var(--muted); transition: color .15s, background .15s, border-color .15s;
}
.ib:hover { color: var(--text); background: var(--bg-2); border-color: var(--line); }
:root[data-theme="light"] .i-sun, :root:not([data-theme="light"]) .i-moon { display: none; }

.tabs { display: flex; gap: 2px; overflow-x: auto; scrollbar-width: none; margin-bottom: -1px; }
.tabs::-webkit-scrollbar { display: none; }
.tab {
  display: inline-flex; align-items: center; gap: 8px; white-space: nowrap; padding: 10px 12px 12px;
  font-size: 13.5px; font-weight: 500; color: var(--muted); border-bottom: 2px solid transparent;
  transition: color .15s, border-color .15s;
}
.tab:first-child { padding-left: 0; }
.tab:hover { color: var(--text); }
.tab.on { color: var(--text); border-bottom-color: var(--f, var(--text)); }
.n { font: 500 11.5px/1 var(--mono); color: var(--muted); padding: 3px 6px; border-radius: 6px; background: var(--bg-2); border: 1px solid var(--line); }
.tab.on .n { color: var(--text-2); }

/* hero */
.hero { padding: 52px 0 8px; }
.eyebrow {
  display: flex; align-items: center; gap: 9px; margin: 0 0 12px;
  font: 500 11.5px/1 var(--mono); letter-spacing: .08em; text-transform: uppercase; color: var(--accent);
}
.hero-feed .eyebrow { color: var(--f); }
h1 { margin: 0; font-size: clamp(28px, 4.4vw, 40px); line-height: 1.1; font-weight: 600; letter-spacing: -.035em; }
.sub { margin: 12px 0 0; max-width: 560px; color: var(--text-2); font-size: 15.5px; }
.dim { color: var(--muted); }

/* home sections */
.fs { margin-top: 40px; }
.fs-h { display: flex; align-items: center; gap: 10px; margin-bottom: 12px; }
.fs-h h2 { margin: 0; font-size: 15px; font-weight: 600; letter-spacing: -.01em; }
.fs-more { margin-left: auto; font-size: 13px; color: var(--muted); transition: color .15s; }
.fs-more:hover { color: var(--text); }
.sep {
  display: flex; align-items: center; gap: 14px; margin: 56px 0 4px;
  font: 500 11.5px/1 var(--mono); letter-spacing: .08em; text-transform: uppercase; color: var(--muted);
}
.sep::after { content: ""; flex: 1; height: 1px; background: var(--line); }
.none { color: var(--muted); font-size: 14px; margin: 0; padding: 18px 20px; border: 1px dashed var(--line-2); border-radius: 12px; }
main > .none { margin-top: 28px; }

/* list & rows */
.list { list-style: none; margin: 0; padding: 0; border: 1px solid var(--line); border-radius: 14px; background: var(--surface); overflow: hidden; }
.row { position: relative; display: flex; gap: 12px; padding: 16px 20px 15px; border-top: 1px solid var(--line); transition: background .15s; }
.row:first-child { border-top: 0; }
.row:hover { background: var(--surface-h); }
.row::before { content: ""; position: absolute; left: 0; top: 16px; bottom: 16px; width: 2px; border-radius: 2px; background: var(--f); opacity: 0; transition: opacity .15s; }
.row:hover::before, .row.hit::before { opacity: 1; }
.row.hit { background: color-mix(in srgb, var(--f) 7%, var(--surface)); }
.r-body { flex: 1; min-width: 0; }
.r-top { display: flex; align-items: baseline; gap: 6px; }
.r-title { font-size: 15.5px; font-weight: 600; letter-spacing: -.012em; line-height: 1.4; color: var(--text); overflow-wrap: anywhere; }
.r-title:hover { text-decoration: underline; text-decoration-color: var(--line-2); text-underline-offset: 3px; }
.r-arrow { flex: none; color: var(--muted); opacity: 0; transform: translate(-2px, 2px); transition: opacity .15s, transform .15s; }
.row:hover .r-arrow { opacity: 1; transform: none; }
.r-sum {
  margin: 4px 0 0; color: var(--text-2); font-size: 14px; line-height: 1.6; white-space: pre-line; overflow-wrap: anywhere;
  display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; cursor: pointer;
}
.row.open .r-sum { -webkit-line-clamp: unset; display: block; }
.r-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 12px; margin-top: 10px; font: 400 12px/1.4 var(--mono); color: var(--muted); }
.r-feed { display: inline-flex; align-items: center; gap: 7px; color: var(--text-2); }
.r-feed .g { width: 6px; height: 6px; box-shadow: none; }
.is-feed .r-feed, .fs .r-feed { display: none; }
.r-link { color: var(--text-2); }
.r-link:hover { color: var(--text); }
.pills { display: inline-flex; flex-wrap: wrap; gap: 4px; }
.pill {
  font: 400 11.5px/1 var(--mono); color: var(--muted); padding: 4px 7px; border-radius: 6px; cursor: pointer;
  background: var(--bg-2); border: 1px solid var(--line); transition: color .15s, border-color .15s;
}
.pill:hover { color: var(--text); border-color: var(--line-2); }
.r-anchor { align-self: flex-start; font: 500 13px var(--mono); color: var(--muted); opacity: 0; transition: opacity .15s; padding: 0 2px; }
.row:hover .r-anchor, .r-anchor:focus-visible { opacity: .8; }

/* day groups */
.day { display: grid; grid-template-columns: 148px 1fr; gap: 0 24px; margin-top: 28px; }
.is-feed .day:first-of-type { margin-top: 36px; }
.day-h {
  position: sticky; top: 126px; align-self: start; margin: 14px 0 0;
  font: 500 12px/1.5 var(--mono); color: var(--muted); letter-spacing: .01em;
}

.years { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; margin: 40px 0 0; font: 500 12px var(--mono); color: var(--muted); }
.years a { padding: 5px 10px; border: 1px solid var(--line); border-radius: 8px; color: var(--text-2); background: var(--surface); }
.years a:hover { color: var(--text); border-color: var(--line-2); }

.ft { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 10px; margin-top: 72px; padding-top: 20px; padding-bottom: 48px; border-top: 1px solid var(--line); font: 400 12px/1.6 var(--mono); color: var(--muted); }
.ft-links { display: flex; flex-wrap: wrap; gap: 4px 16px; }
.ft a:hover { color: var(--text); }

@media (max-width: 720px) {
  .w { padding: 0 16px; }
  .search { width: 150px; }
  .search kbd { display: none; }
  .hero { padding-top: 36px; }
  .day { grid-template-columns: 1fr; }
  .day-h { position: static; margin: 0 0 10px; }
  .row { padding: 14px 16px 13px; }
  .r-arrow, .r-anchor { display: none; }
  html { scroll-padding-top: 120px; }
}
@media (max-width: 420px) {
  .brand-sub { display: none; }
  .search { width: 118px; }
}
@media (prefers-reduced-motion: reduce) { * { transition: none !important; } }
`
