package main

const pageTpl = `<!doctype html>
<html lang="tr">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} · Claude Duet</title>
<meta name="color-scheme" content="light dark">
<link rel="stylesheet" href="{{.Root}}style.css">
<link rel="alternate" type="application/rss+xml" title="{{.RSSTitle}}" href="{{.Root}}{{.RSS}}">
<script>try{var t=localStorage.getItem("theme");if(t)document.documentElement.dataset.theme=t}catch(e){}</script>
</head>
<body>
<header class="top">
  <div class="wrap bar">
    <a class="brand" href="{{.Root}}"><span class="logo" aria-hidden="true"></span>Claude Duet</a>
    <div class="actions">
      <a class="btn" href="{{.Root}}{{.RSS}}" title="{{.RSSTitle}} RSS">
        <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path fill="currentColor" d="M5 3a16 16 0 0 1 16 16h-3A13 13 0 0 0 5 6zm0 6a10 10 0 0 1 10 10h-3a7 7 0 0 0-7-7zm2 6a2 2 0 1 1 0 4 2 2 0 0 1 0-4z"/></svg>
        <span>RSS</span>
      </a>
      <button class="btn" id="theme" type="button" title="Açık / koyu tema" aria-label="Tema değiştir">
        <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path fill="currentColor" d="M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm0 2v16a8 8 0 0 1 0-16z"/></svg>
      </button>
    </div>
  </div>
  <nav class="wrap tabs" aria-label="Akışlar">
    <a href="{{.Root}}"{{if eq .Active ""}} class="on"{{end}}>Son eklenenler</a>
    {{- range .Feeds}}
    <a href="{{$.Root}}{{.ID}}/"{{if eq .ID $.Active}} class="on"{{end}}><i class="dot dot-{{.ID}}"></i>{{.Title}}</a>
    {{- end}}
  </nav>
</header>

<main class="wrap">
  <div class="head">
    <div>
      <h1>{{.Heading}}</h1>
      {{with .Sub}}<p class="sub">{{.}}</p>{{end}}
    </div>
    <input id="q" type="search" placeholder="Ara: başlık, özet, etiket" autocomplete="off" aria-label="Ara">
  </div>

  {{if not .Groups}}<p class="empty">Henüz kayıt yok.</p>{{end}}
  <p class="empty" id="nohit" hidden>Aramaya uyan kayıt yok.</p>

  {{range .Groups}}
  <section class="day">
    <h2>{{.Label}}</h2>
    {{range .Items}}
    <article class="card feed-{{.Feed}}" id="{{.ID}}">
      <div class="meta">
        <a class="chip" href="{{$.Root}}{{.Feed}}/">{{feedTitle .Feed}}</a>
        {{if hm .}}<time datetime="{{iso .}}">{{hm .}}</time>{{end}}
        <a class="anchor" href="#{{.ID}}" aria-label="Bu kaydın bağlantısı">#</a>
      </div>
      <h3><a href="{{(index .Links 0).URL}}" rel="noopener" target="_blank">{{.Title}}</a></h3>
      <p class="sum">{{.Summary}}</p>
      <div class="foot-row">
        <div class="links">{{range .Links}}<a href="{{.URL}}" rel="noopener" target="_blank">{{.Title}}<span aria-hidden="true"> ↗</span></a>{{end}}</div>
        {{with .Tags}}<div class="tags">{{range .}}<button type="button" class="tag" data-tag="{{.}}">#{{.}}</button>{{end}}</div>{{end}}
      </div>
    </article>
    {{end}}
  </section>
  {{end}}

  {{with .More}}<p class="more">{{.}}</p>{{end}}
  {{with .Years}}<nav class="years" aria-label="Yıllık arşiv"><span>Arşiv</span>{{range .}}<a href="{{.}}/">{{.}}</a>{{end}}</nav>{{end}}
</main>

<footer class="wrap foot">
  <div class="feeds">
    <a href="{{.Root}}feed.xml">Tüm akışlar RSS</a>
    {{- range .Feeds}} · <a href="{{$.Root}}{{.ID}}/feed.xml">{{.Title}} RSS</a>{{end}}
    · <a href="{{.Root}}api/items.json">JSON</a>
  </div>
  <div class="built">Son derleme {{.Built}}</div>
</footer>

<script>
(function () {
  var root = document.documentElement;
  document.getElementById("theme").addEventListener("click", function () {
    var dark = root.dataset.theme ? root.dataset.theme === "dark"
      : matchMedia("(prefers-color-scheme: dark)").matches;
    root.dataset.theme = dark ? "light" : "dark";
    try { localStorage.setItem("theme", root.dataset.theme) } catch (e) {}
  });

  var q = document.getElementById("q");
  var cards = Array.prototype.slice.call(document.querySelectorAll(".card"));
  var days = Array.prototype.slice.call(document.querySelectorAll(".day"));
  var nohit = document.getElementById("nohit");
  cards.forEach(function (c) { c._t = c.textContent.toLocaleLowerCase("tr") });
  function run() {
    var words = q.value.toLocaleLowerCase("tr").split(/\s+/).filter(Boolean);
    var any = false;
    cards.forEach(function (c) {
      var ok = words.every(function (w) { return c._t.indexOf(w) >= 0 });
      c.hidden = !ok; if (ok) any = true;
    });
    days.forEach(function (d) { d.hidden = !d.querySelector(".card:not([hidden])") });
    nohit.hidden = any || !cards.length;
  }
  q.addEventListener("input", run);
  document.addEventListener("click", function (e) {
    var t = e.target.closest && e.target.closest(".tag");
    if (!t) return;
    q.value = "#" + t.dataset.tag; run(); q.focus();
  });
  if (location.hash.length > 1) {
    var el = document.getElementById(decodeURIComponent(location.hash.slice(1)));
    if (el) el.classList.add("hit");
  }
})();
</script>
</body>
</html>
`

const styleCSS = `:root {
  --bg: #f7f6f3;
  --card: #ffffff;
  --text: #1f1d1a;
  --muted: #6f6a63;
  --line: #e6e2db;
  --accent: #c4562c;
  --accent-soft: #f6e3d9;
  --c-ai-news: #7c5cd6;
  --c-repos: #1f8a5b;
  --c-lang-updates: #2f6fd1;
  --shadow: 0 1px 2px rgba(30, 25, 20, .04), 0 2px 8px rgba(30, 25, 20, .04);
  --radius: 14px;
  color-scheme: light;
}
@media (prefers-color-scheme: dark) {
  :root:not([data-theme="light"]) {
    --bg: #121110; --card: #1b1a18; --text: #ece9e4; --muted: #a29d95; --line: #2c2a27;
    --accent: #ec8a5e; --accent-soft: #3a2519;
    --c-ai-news: #a993f0; --c-repos: #55c493; --c-lang-updates: #7aa7f0;
    --shadow: none; color-scheme: dark;
  }
}
:root[data-theme="dark"] {
  --bg: #121110; --card: #1b1a18; --text: #ece9e4; --muted: #a29d95; --line: #2c2a27;
  --accent: #ec8a5e; --accent-soft: #3a2519;
  --c-ai-news: #a993f0; --c-repos: #55c493; --c-lang-updates: #7aa7f0;
  --shadow: none; color-scheme: dark;
}

* { box-sizing: border-box; }
html { -webkit-text-size-adjust: 100%; }
body {
  margin: 0; background: var(--bg); color: var(--text);
  font: 16px/1.6 ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
}
a { color: inherit; }
[hidden] { display: none !important; }
.wrap { max-width: 820px; margin: 0 auto; padding: 0 20px; }

/* header */
.top {
  position: sticky; top: 0; z-index: 10;
  background: color-mix(in srgb, var(--bg) 88%, transparent);
  backdrop-filter: saturate(160%) blur(10px); -webkit-backdrop-filter: saturate(160%) blur(10px);
  border-bottom: 1px solid var(--line);
}
.bar { display: flex; align-items: center; justify-content: space-between; height: 58px; }
.brand { display: flex; align-items: center; gap: 10px; font-weight: 700; letter-spacing: -.01em; text-decoration: none; font-size: 17px; }
.logo {
  width: 22px; height: 22px; border-radius: 7px; position: relative;
  background: linear-gradient(135deg, var(--accent), color-mix(in srgb, var(--accent) 55%, #f3c46b));
}
.logo::after { content: ""; position: absolute; inset: 6px; border-radius: 50%; background: var(--bg); opacity: .9; }
.actions { display: flex; gap: 8px; }
.btn {
  display: inline-flex; align-items: center; gap: 6px; height: 34px; padding: 0 11px;
  border: 1px solid var(--line); border-radius: 10px; background: var(--card); color: var(--muted);
  font: inherit; font-size: 13px; font-weight: 600; text-decoration: none; cursor: pointer;
}
.btn:hover { color: var(--text); border-color: color-mix(in srgb, var(--text) 25%, var(--line)); }
.tabs { display: flex; gap: 4px; overflow-x: auto; scrollbar-width: none; padding-bottom: 10px; }
.tabs::-webkit-scrollbar { display: none; }
.tabs a {
  display: inline-flex; align-items: center; gap: 7px; white-space: nowrap;
  padding: 6px 12px; border-radius: 999px; text-decoration: none; color: var(--muted); font-size: 14px; font-weight: 500;
}
.tabs a:hover { color: var(--text); background: var(--card); }
.tabs a.on { color: var(--text); background: var(--card); box-shadow: inset 0 0 0 1px var(--line); font-weight: 600; }
.dot { width: 8px; height: 8px; border-radius: 50%; display: inline-block; }
.dot-ai-news { background: var(--c-ai-news); }
.dot-repos { background: var(--c-repos); }
.dot-lang-updates { background: var(--c-lang-updates); }

/* page head */
.head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; flex-wrap: wrap; margin: 30px 0 8px; }
h1 { margin: 0; font-size: 28px; line-height: 1.2; letter-spacing: -.02em; }
.sub { margin: 4px 0 0; color: var(--muted); }
#q {
  flex: 1 1 220px; max-width: 300px; height: 38px; padding: 0 14px;
  border: 1px solid var(--line); border-radius: 10px; background: var(--card); color: var(--text); font: inherit; font-size: 14px;
}
#q:focus { outline: 2px solid color-mix(in srgb, var(--accent) 50%, transparent); outline-offset: 1px; }
.empty, .more { color: var(--muted); margin: 32px 0; }

/* days & cards */
.day { margin-top: 26px; }
.day h2 {
  position: sticky; top: 104px; z-index: 1; margin: 0 0 10px; padding: 6px 0;
  font-size: 13px; font-weight: 600; text-transform: uppercase; letter-spacing: .06em; color: var(--muted);
  background: var(--bg);
}
.card {
  --c: var(--accent);
  background: var(--card); border: 1px solid var(--line); border-radius: var(--radius);
  padding: 16px 18px 14px; margin-bottom: 12px; box-shadow: var(--shadow);
  border-left: 3px solid var(--c); scroll-margin-top: 140px;
}
.card.feed-ai-news { --c: var(--c-ai-news); }
.card.feed-repos { --c: var(--c-repos); }
.card.feed-lang-updates { --c: var(--c-lang-updates); }
.card.hit { box-shadow: 0 0 0 2px var(--c); }
.meta { display: flex; align-items: center; gap: 10px; font-size: 12.5px; color: var(--muted); }
.chip {
  text-decoration: none; font-weight: 600; color: var(--c);
  background: color-mix(in srgb, var(--c) 12%, transparent); padding: 2px 9px; border-radius: 999px;
}
.anchor { margin-left: auto; text-decoration: none; opacity: 0; transition: opacity .15s; }
.card:hover .anchor, .anchor:focus { opacity: .7; }
h3 { margin: 8px 0 4px; font-size: 18px; line-height: 1.35; letter-spacing: -.01em; overflow-wrap: anywhere; }
h3 a { text-decoration: none; }
h3 a:hover { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
.sum { margin: 0; white-space: pre-line; color: color-mix(in srgb, var(--text) 86%, var(--muted)); overflow-wrap: anywhere; }
.foot-row { display: flex; flex-wrap: wrap; gap: 8px 14px; align-items: center; margin-top: 12px; }
.links { display: flex; flex-wrap: wrap; gap: 6px; }
.links a {
  font-size: 13px; font-weight: 600; text-decoration: none; padding: 4px 10px; border-radius: 8px;
  border: 1px solid var(--line); color: var(--text);
}
.links a:hover { border-color: var(--c); color: var(--c); }
.tags { display: flex; flex-wrap: wrap; gap: 4px; }
.tag {
  border: 0; background: none; padding: 2px 6px; border-radius: 6px; cursor: pointer;
  font: inherit; font-size: 12.5px; color: var(--muted);
}
.tag:hover { color: var(--text); background: color-mix(in srgb, var(--text) 7%, transparent); }

.years { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; margin: 28px 0; font-size: 14px; color: var(--muted); }
.years a { padding: 4px 10px; border: 1px solid var(--line); border-radius: 8px; text-decoration: none; color: var(--text); }

.foot { margin-top: 48px; padding-top: 18px; padding-bottom: 40px; border-top: 1px solid var(--line); font-size: 13px; color: var(--muted); }
.foot a { color: var(--muted); }
.foot a:hover { color: var(--text); }
.built { margin-top: 6px; opacity: .8; }

@media (max-width: 560px) {
  .wrap { padding: 0 14px; }
  h1 { font-size: 23px; }
  #q { max-width: none; }
  .card { padding: 14px 14px 12px; }
  h3 { font-size: 16.5px; }
  .btn span { display: none; }
}
`
