package main

// The page is a single chronological timeline in the style of a social feed
// (Bluesky / X column, daily.dev post anatomy): one stream of posts across all
// feeds, newest first, with day separators, a sticky filter bar and a sidebar
// on wide screens.

const pageTpl = `{{define "post" -}}
{{- $v := view . -}}
<article class="post f-{{.Feed}}" id="{{.ID}}" data-feed="{{.Feed}}" data-tags="{{range .Tags}}{{.}} {{end}}">
  <a class="av" href="{{$v.SourceURL}}" rel="noopener" target="_blank" aria-hidden="true" tabindex="-1">
    <img src="{{$v.Avatar}}" alt="" loading="lazy" decoding="async" width="40" height="40" onerror="this.remove()">
    <span class="av-fb">{{$v.Initial}}</span>
  </a>
  <div class="pb">
    <div class="ph">
      <a class="src" href="{{$v.SourceURL}}" rel="noopener" target="_blank">{{$v.Source}}</a>
      <span class="badge">{{short .Feed}}</span>
      <span class="dot" aria-hidden="true">·</span>
      <a class="when" href="#{{.ID}}"><time datetime="{{iso .}}" title="{{full .}}">{{clock .}}</time></a>
    </div>
    <h2 class="pt"><a href="{{(index .Links 0).URL}}" rel="noopener" target="_blank">{{.Title}}</a></h2>
    <p class="ps">{{$v.Summary}}</p>
    {{- if $v.Preview}}
    <a class="card" href="{{(index .Links 0).URL}}" rel="noopener" target="_blank" aria-label="{{.Title}} GitHub sayfası">
      <img src="{{$v.Preview}}" alt="" loading="lazy" decoding="async" width="1200" height="600" onerror="this.parentNode.remove()">
    </a>
    {{- end}}
    <div class="pf">
      {{- if $v.Lang}}<span class="lang"><i style="background:{{$v.LangColor}}"></i>{{$v.Lang}}</span>{{end}}
      {{- if $v.Stars}}<span class="stars"><svg viewBox="0 0 16 16" width="13" height="13" aria-hidden="true"><path d="M8 1.6l1.9 3.9 4.3.6-3.1 3 .7 4.3L8 11.4l-3.8 2 .7-4.3-3.1-3 4.3-.6z" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/></svg>{{$v.Stars}}</span>{{end}}
      {{- range .Tags}}<button type="button" class="tag" data-tag="{{.}}">#{{.}}</button>{{end}}
      {{- range $i, $l := .Links}}{{if $i}}<a class="xl" href="{{$l.URL}}" rel="noopener" target="_blank">{{$l.Title}} ↗</a>{{end}}{{end}}
      <span class="host">{{domain .}}</span>
    </div>
  </div>
</article>
{{- end}}<!doctype html>
<html lang="tr" data-theme="dark">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>{{.Title}} · claude-duet</title>
<meta name="description" content="Claude Duet akışı: AI haberleri, yeni repolar, dil güncellemeleri">
<meta name="theme-color" content="#09090b">
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect width='32' height='32' rx='8' fill='%2309090b'/%3E%3Ccircle cx='13' cy='16' r='7' fill='none' stroke='%23e8e8ec' stroke-width='2.5'/%3E%3Ccircle cx='19' cy='16' r='7' fill='none' stroke='%23d97757' stroke-width='2.5'/%3E%3C/svg%3E">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:opsz,wght@14..32,400;14..32,500;14..32,600;14..32,700&family=JetBrains+Mono:wght@400;500&display=swap">
<link rel="stylesheet" href="{{.Root}}style.css?v={{.CSSv}}">
<link rel="alternate" type="application/rss+xml" title="{{.RSSTitle}}" href="{{.Root}}{{.RSS}}">
<script>try{var t=localStorage.getItem("theme");if(t)document.documentElement.dataset.theme=t}catch(e){}</script>
</head>
<body>
<header class="top">
  <div class="top-in">
    <a class="brand" href="{{.Root}}" aria-label="claude-duet akış">
      <svg viewBox="0 0 32 32" width="24" height="24" aria-hidden="true"><circle cx="13" cy="16" r="7.5" fill="none" stroke="currentColor" stroke-width="2.4"/><circle cx="19" cy="16" r="7.5" fill="none" stroke="var(--accent)" stroke-width="2.4"/></svg>
      <span>claude-duet</span>
    </a>
    <label class="search">
      <svg viewBox="0 0 16 16" width="15" height="15" aria-hidden="true"><circle cx="7" cy="7" r="4.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="m10.5 10.5 3 3" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>
      <input id="q" type="search" placeholder="Akışta ara" autocomplete="off" aria-label="Akışta ara">
      <kbd>/</kbd>
    </label>
    <a class="ib" href="{{.Root}}{{.RSS}}" title="{{.RSSTitle}} (RSS)" aria-label="RSS">
      <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M3 2.5a10.5 10.5 0 0 1 10.5 10.5M3 6.5A6.5 6.5 0 0 1 9.5 13" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/><circle cx="3.75" cy="12.25" r="1.25" fill="currentColor"/></svg>
    </a>
    <button class="ib" id="theme" type="button" title="Tema" aria-label="Açık / koyu tema">
      <svg class="i-sun" viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><circle cx="8" cy="8" r="3" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M8 1.5v1.5M8 13v1.5M1.5 8H3M13 8h1.5M3.4 3.4l1 1M11.6 11.6l1 1M3.4 12.6l1-1M11.6 4.4l1-1" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>
      <svg class="i-moon" viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M13.5 9.5A5.5 5.5 0 0 1 6.5 2.5a5.5 5.5 0 1 0 7 7z" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/></svg>
    </button>
  </div>
</header>

<div class="shell">
<main class="col">
  <nav class="chips" aria-label="Akış filtresi">
    <a class="chip{{if eq .Active ""}} on{{end}}" href="{{.Root}}">Tümü<span>{{.Total}}</span></a>
    {{- range .Feeds}}
    <a class="chip f-{{.ID}}{{if eq .ID $.Active}} on{{end}}" href="{{$.Root}}{{.ID}}/"><i></i>{{short .ID}}<span>{{index $.Counts .ID}}</span></a>
    {{- end}}
  </nav>
  {{- with .Heading}}<div class="colhead"><h1>{{.}}</h1>{{with $.Sub}}<p>{{.}}</p>{{end}}</div>{{end}}

  <div class="tl" id="tl">
  {{- range .Groups}}
    <div class="day" data-day="{{.Key}}"><span>{{.Label}}</span></div>
    {{- range .Items}}{{template "post" .}}{{end}}
  {{- else}}
    <p class="empty">Henüz kayıt yok. Rutinler yazdıkça burada akacak.</p>
  {{- end}}
  </div>
  <p class="empty" id="nohit" hidden>Aramaya uyan kayıt yok.</p>
  <div id="more" class="more" hidden><span class="spin" aria-hidden="true"></span>Yükleniyor</div>
  <div class="end" id="end">
    {{- with .More}}<p>{{.}}</p>{{end}}
    {{- with .Years}}<p class="years">Arşiv: {{range .}}<a href="{{.}}/">{{.}}</a>{{end}}</p>{{end}}
    <p class="fin">Akışın sonu</p>
  </div>
</main>

<aside class="side">
  <section class="box">
    <h3>Bu akış</h3>
    <p class="muted">Claude Duet rutinlerinin özetleri. Her kayıt repoda düz bir JSON dosyası, her akış RSS ile takip edilebilir.</p>
    <ul class="stats">
      {{- range .Feeds}}
      <li class="f-{{.ID}}"><a href="{{$.Root}}{{.ID}}/"><i></i><span class="nm">{{.Title}}</span><span class="ct">{{index $.Counts .ID}}</span></a></li>
      {{- end}}
    </ul>
  </section>
  {{- with .TopTags}}
  <section class="box">
    <h3>Etiketler</h3>
    <div class="tagcloud">{{range .}}<button type="button" class="tag" data-tag="{{.Tag}}">#{{.Tag}}<span>{{.N}}</span></button>{{end}}</div>
  </section>
  {{- end}}
  <section class="box">
    <h3>Abone ol</h3>
    <ul class="subs">
      <li><a href="{{.Root}}feed.xml">Tüm akışlar <code>feed.xml</code></a></li>
      {{- range .Feeds}}<li><a href="{{$.Root}}{{.ID}}/feed.xml">{{.Title}} <code>{{.ID}}</code></a></li>{{end}}
      <li><a href="{{.Root}}api/items.json">JSON <code>api/items.json</code></a></li>
    </ul>
  </section>
  <p class="built">derleme {{.Built}}</p>
</aside>
</div>

<button class="totop" id="totop" type="button" aria-label="Başa dön" hidden>
  <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M8 13V3M3.5 7.5 8 3l4.5 4.5" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>
</button>

<script>
(function () {
  var root = document.documentElement;
  document.getElementById("theme").addEventListener("click", function () {
    root.dataset.theme = root.dataset.theme === "light" ? "dark" : "light";
    try { localStorage.setItem("theme", root.dataset.theme) } catch (e) {}
  });

  // relative time and day labels, computed in the reader's browser so they never go stale
  var DAY = 864e5, now = new Date();
  function ago(d) {
    var s = (now - d) / 1000;
    if (s < 60) return "şimdi";
    if (s < 3600) return Math.floor(s / 60) + " dk";
    if (s < 86400) return Math.floor(s / 3600) + " sa";
    if (s < 7 * 86400) return Math.floor(s / 86400) + " gün";
    return null;
  }
  [].forEach.call(document.querySelectorAll("time[datetime]"), function (t) {
    var d = new Date(t.getAttribute("datetime")), a = ago(d);
    if (a) t.textContent = a;
  });
  function ymd(d) { return d.toLocaleDateString("sv-SE", { timeZone: "Europe/Istanbul" }) }
  var today = ymd(now), yest = ymd(new Date(now - DAY));
  [].forEach.call(document.querySelectorAll(".day"), function (el) {
    var k = el.dataset.day;
    if (k === today) el.firstChild.textContent = "Bugün";
    else if (k === yest) el.firstChild.textContent = "Dün";
  });

  // progressive reveal: render everything statically, show it in pages while scrolling
  var PAGE = 20;
  var posts = [].slice.call(document.querySelectorAll(".post"));
  var days = [].slice.call(document.querySelectorAll(".day"));
  var shown = 0, filtering = false;
  var more = document.getElementById("more"), end = document.getElementById("end");
  function syncDays() {
    days.forEach(function (d) {
      var n = d.nextElementSibling, vis = false;
      while (n && !n.classList.contains("day")) { if (!n.hidden) { vis = true; break } n = n.nextElementSibling }
      d.hidden = !vis;
    });
  }
  function reveal(n) {
    shown = Math.min(posts.length, shown + n);
    posts.forEach(function (p, i) { p.hidden = i >= shown });
    syncDays();
    var done = shown >= posts.length;
    more.hidden = done; end.hidden = !done;
  }
  reveal(PAGE);
  if ("IntersectionObserver" in window) {
    new IntersectionObserver(function (es) {
      if (!filtering && es[0].isIntersecting && shown < posts.length) setTimeout(function () { reveal(PAGE) }, 120);
    }, { rootMargin: "600px 0px" }).observe(more);
  } else reveal(posts.length);

  // search and tag filter
  var q = document.getElementById("q"), nohit = document.getElementById("nohit");
  posts.forEach(function (p) { p._t = p.textContent.toLocaleLowerCase("tr") + " " + p.dataset.tags });
  function run() {
    var words = q.value.toLocaleLowerCase("tr").replace(/#/g, "").split(/\s+/).filter(Boolean);
    filtering = words.length > 0;
    if (!filtering) { shown = 0; reveal(PAGE); nohit.hidden = true; return }
    var any = false;
    posts.forEach(function (p) {
      var ok = words.every(function (w) { return p._t.indexOf(w) >= 0 });
      p.hidden = !ok; if (ok) any = true;
    });
    syncDays();
    more.hidden = true; end.hidden = true;
    nohit.hidden = any;
  }
  q.addEventListener("input", run);
  document.addEventListener("keydown", function (e) {
    if (e.key === "/" && document.activeElement !== q) { e.preventDefault(); q.focus(); }
    else if (e.key === "Escape" && document.activeElement === q) { q.value = ""; run(); q.blur(); }
  });
  document.addEventListener("click", function (e) {
    var t = e.target.closest && e.target.closest(".tag");
    if (t) { q.value = "#" + t.dataset.tag; run(); window.scrollTo({ top: 0, behavior: "smooth" }); return; }
    var p = e.target.closest && e.target.closest(".post");
    if (p && !e.target.closest("a,button") && !getSelection().toString()) p.classList.toggle("open");
  });

  var top = document.getElementById("totop");
  window.addEventListener("scroll", function () { top.hidden = scrollY < 900 }, { passive: true });
  top.addEventListener("click", function () { window.scrollTo({ top: 0, behavior: "smooth" }) });

  if (location.hash.length > 1) {
    var el = document.getElementById(decodeURIComponent(location.hash.slice(1)));
    if (el) {
      var i = posts.indexOf(el);
      if (i >= shown) reveal(i - shown + PAGE);
      el.classList.add("hit", "open");
      el.scrollIntoView({ block: "center" });
    }
  }
})();
</script>
</body>
</html>
`

const styleCSS = `:root {
  --bg: #09090b;
  --bg-2: #0f0f12;
  --card: #111114;
  --hover: #131317;
  --line: #1f1f24;
  --line-2: #2a2a31;
  --text: #ededf0;
  --text-2: #a9a9b3;
  --muted: #71717a;
  --accent: #e0805f;
  --f-ai-news: #a78bfa;
  --f-repos: #34d399;
  --f-lang-updates: #60a5fa;
  --glass: rgba(9, 9, 11, .78);
  --sans: "Inter", ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
  --mono: "JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  color-scheme: dark;
}
:root[data-theme="light"] {
  --bg: #ffffff;
  --bg-2: #f7f7f8;
  --card: #fafafa;
  --hover: #f8f8f9;
  --line: #ececef;
  --line-2: #dedee3;
  --text: #0f0f12;
  --text-2: #4b4b55;
  --muted: #80808a;
  --accent: #c4613d;
  --f-ai-news: #7c3aed;
  --f-repos: #059669;
  --f-lang-updates: #2563eb;
  --glass: rgba(255, 255, 255, .82);
  color-scheme: light;
}

*, *::before, *::after { box-sizing: border-box; }
html { -webkit-text-size-adjust: 100%; scroll-padding-top: 120px; }
body {
  margin: 0; min-height: 100vh; background: var(--bg); color: var(--text);
  font: 15px/1.55 var(--sans); font-feature-settings: "cv11", "ss01";
  -webkit-font-smoothing: antialiased; -moz-osx-font-smoothing: grayscale;
}
a { color: inherit; text-decoration: none; }
button { font: inherit; color: inherit; }
:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; border-radius: 6px; }
[hidden] { display: none !important; }

.f-ai-news { --fc: var(--f-ai-news); }
.f-repos { --fc: var(--f-repos); }
.f-lang-updates { --fc: var(--f-lang-updates); }

/* top bar */
.top {
  position: sticky; top: 0; z-index: 30; background: var(--glass);
  backdrop-filter: saturate(180%) blur(14px); -webkit-backdrop-filter: saturate(180%) blur(14px);
  border-bottom: 1px solid var(--line);
}
.top-in {
  max-width: 1040px; margin: 0 auto; height: 56px; padding: 0 16px;
  display: flex; align-items: center; gap: 10px;
}
.brand { display: flex; align-items: center; gap: 8px; font: 600 15px/1 var(--mono); letter-spacing: -.02em; margin-right: auto; }
.search {
  display: flex; align-items: center; gap: 8px; height: 36px; width: 280px; padding: 0 10px 0 12px;
  background: var(--bg-2); border: 1px solid var(--line); border-radius: 999px; color: var(--muted);
  transition: border-color .15s, background .15s;
}
.search:focus-within { border-color: var(--line-2); background: var(--bg); }
.search input { flex: 1; min-width: 0; border: 0; outline: 0; background: transparent; color: var(--text); font: inherit; font-size: 14px; }
.search input::-webkit-search-cancel-button { display: none; }
.search kbd { font: 11px/1 var(--mono); padding: 3px 6px; border: 1px solid var(--line-2); border-radius: 5px; }
.ib {
  width: 36px; height: 36px; display: grid; place-items: center; border-radius: 999px;
  border: 0; background: transparent; color: var(--text-2); cursor: pointer; transition: background .15s, color .15s;
}
.ib:hover { background: var(--hover); color: var(--text); }
:root[data-theme="light"] .i-sun, :root:not([data-theme="light"]) .i-moon { display: none; }

/* layout */
.shell { max-width: 1040px; margin: 0 auto; padding: 0 16px; display: grid; grid-template-columns: minmax(0, 620px) 300px; gap: 32px; justify-content: center; }
.col { border-left: 1px solid var(--line); border-right: 1px solid var(--line); min-height: calc(100vh - 56px); }
.side { padding-top: 16px; position: sticky; top: 56px; align-self: start; max-height: calc(100vh - 56px); overflow: auto; scrollbar-width: none; }

/* filter chips */
.chips {
  position: sticky; top: 56px; z-index: 20; display: flex; gap: 6px; padding: 10px 14px;
  overflow-x: auto; scrollbar-width: none; background: var(--glass);
  backdrop-filter: saturate(180%) blur(14px); -webkit-backdrop-filter: saturate(180%) blur(14px);
  border-bottom: 1px solid var(--line);
}
.chips::-webkit-scrollbar { display: none; }
.chip {
  flex: none; display: inline-flex; align-items: center; gap: 7px; height: 32px; padding: 0 12px;
  border: 1px solid var(--line-2); border-radius: 999px; font-size: 13.5px; font-weight: 500; color: var(--text-2);
  transition: background .15s, color .15s, border-color .15s;
}
.chip:hover { color: var(--text); background: var(--hover); }
.chip i { width: 7px; height: 7px; border-radius: 50%; background: var(--fc); }
.chip span { font: 500 11.5px/1 var(--mono); color: var(--muted); }
.chip.on { background: var(--text); color: var(--bg); border-color: var(--text); }
.chip.on span { color: inherit; opacity: .6; }

.colhead { padding: 18px 18px 14px; border-bottom: 1px solid var(--line); }
.colhead h1 { margin: 0; font-size: 20px; font-weight: 700; letter-spacing: -.02em; }
.colhead p { margin: 2px 0 0; color: var(--muted); font-size: 14px; }

/* day separator */
.day {
  display: flex; align-items: center; gap: 10px; padding: 14px 18px 6px;
  font: 500 11.5px/1 var(--mono); letter-spacing: .06em; text-transform: uppercase; color: var(--muted);
}
.day::after { content: ""; flex: 1; height: 1px; background: var(--line); }

/* post */
.post {
  display: grid; grid-template-columns: 40px minmax(0, 1fr); gap: 12px; padding: 14px 18px 14px;
  border-bottom: 1px solid var(--line); cursor: pointer; transition: background .15s;
  animation: in .35s ease both;
}
.post:hover { background: var(--hover); }
.post.hit { background: color-mix(in srgb, var(--accent) 8%, transparent); }
@keyframes in { from { opacity: 0; transform: translateY(6px); } }

.av {
  position: relative; width: 40px; height: 40px; border-radius: 10px; overflow: hidden;
  background: color-mix(in srgb, var(--fc) 16%, var(--bg-2)); border: 1px solid var(--line);
  display: grid; place-items: center;
}
.f-repos .av { border-radius: 50%; }
.av img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; z-index: 1; background: var(--bg-2); }
.f-ai-news .av img, .f-lang-updates .av img { inset: 9px; width: 20px; height: 20px; background: transparent; }
.av-fb { font: 600 15px/1 var(--sans); color: var(--fc); }

.pb { min-width: 0; }
.ph { display: flex; align-items: center; gap: 6px; min-width: 0; font-size: 14px; line-height: 20px; }
.src { font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.src:hover { text-decoration: underline; }
.badge {
  flex: none; font: 500 11px/1 var(--mono); padding: 3px 7px; border-radius: 6px;
  color: var(--fc); background: color-mix(in srgb, var(--fc) 13%, transparent);
}
.dot, .when { color: var(--muted); flex: none; }
.when:hover { text-decoration: underline; }

.pt { margin: 3px 0 0; font-size: 16px; line-height: 1.35; font-weight: 600; letter-spacing: -.012em; }
.pt a:hover { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
.ps {
  margin: 5px 0 0; color: var(--text-2); font-size: 14.5px; line-height: 1.55;
  display: -webkit-box; -webkit-line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden;
}
.post.open .ps { -webkit-line-clamp: unset; display: block; }

.card {
  display: block; margin-top: 10px; border: 1px solid var(--line-2); border-radius: 14px; overflow: hidden;
  background: var(--bg-2); aspect-ratio: 2 / 1; transition: border-color .15s;
}
.card:hover { border-color: var(--muted); }
.card img { display: block; width: 100%; height: 100%; object-fit: cover; }
:root:not([data-theme="light"]) .card img { filter: brightness(.82); transition: filter .2s; }
:root:not([data-theme="light"]) .card:hover img { filter: none; }

.pf { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 10px; margin-top: 10px; font-size: 12.5px; color: var(--muted); }
.lang, .stars { display: inline-flex; align-items: center; gap: 5px; color: var(--text-2); font-weight: 500; }
.lang i { width: 9px; height: 9px; border-radius: 50%; }
.tag {
  border: 0; background: transparent; padding: 0; cursor: pointer; color: var(--muted);
  font: 400 12.5px/1.6 var(--mono);
}
.tag:hover { color: var(--accent); }
.xl { color: var(--text-2); }
.xl:hover { color: var(--accent); }
.host { margin-left: auto; font: 400 12px/1.6 var(--mono); }

.empty { padding: 48px 18px; text-align: center; color: var(--muted); margin: 0; }
.more { display: flex; justify-content: center; align-items: center; gap: 8px; padding: 22px; color: var(--muted); font-size: 13px; }
.spin { width: 14px; height: 14px; border: 2px solid var(--line-2); border-top-color: var(--text-2); border-radius: 50%; animation: sp .7s linear infinite; }
@keyframes sp { to { transform: rotate(360deg); } }
.end { padding: 28px 18px 60px; text-align: center; color: var(--muted); font-size: 13px; }
.end p { margin: 4px 0; }
.end .fin { font: 500 11.5px/1 var(--mono); letter-spacing: .06em; text-transform: uppercase; margin-top: 14px; }
.years a { margin-left: 8px; color: var(--text-2); text-decoration: underline; text-underline-offset: 3px; }

/* sidebar */
.box { border: 1px solid var(--line); border-radius: 16px; padding: 14px 16px; margin-bottom: 14px; background: var(--card); }
.box h3 { margin: 0 0 8px; font-size: 15px; font-weight: 700; letter-spacing: -.01em; }
.muted { color: var(--muted); font-size: 13.5px; margin: 0 0 10px; }
.stats, .subs { list-style: none; margin: 0; padding: 0; }
.stats a { display: flex; align-items: center; gap: 9px; padding: 7px 0; font-size: 14px; border-top: 1px solid var(--line); }
.stats li:first-child a { border-top: 0; }
.stats i { width: 8px; height: 8px; border-radius: 50%; background: var(--fc); }
.stats .nm { flex: 1; }
.stats .ct { font: 500 12px/1 var(--mono); color: var(--muted); }
.stats a:hover .nm { text-decoration: underline; }
.tagcloud { display: flex; flex-wrap: wrap; gap: 6px; }
.tagcloud .tag { padding: 3px 9px; border: 1px solid var(--line-2); border-radius: 999px; font-size: 12px; color: var(--text-2); }
.tagcloud .tag:hover { border-color: var(--accent); }
.tagcloud .tag span { margin-left: 5px; color: var(--muted); }
.subs a { display: flex; justify-content: space-between; gap: 8px; padding: 6px 0; font-size: 13.5px; color: var(--text-2); }
.subs a:hover { color: var(--text); }
.subs code { font: 11.5px/1.6 var(--mono); color: var(--muted); }
.built { font: 11.5px/1 var(--mono); color: var(--muted); padding: 0 4px 24px; }

.totop {
  position: fixed; right: 20px; bottom: 20px; z-index: 40; width: 44px; height: 44px; border-radius: 50%;
  display: grid; place-items: center; cursor: pointer; border: 1px solid var(--line-2);
  background: var(--glass); backdrop-filter: blur(12px); -webkit-backdrop-filter: blur(12px); color: var(--text);
  box-shadow: 0 6px 24px rgba(0, 0, 0, .25);
}

@media (max-width: 980px) {
  .shell { grid-template-columns: minmax(0, 640px); }
  .side { display: none; }
}
@media (max-width: 680px) {
  .shell { padding: 0; }
  .col { border: 0; }
  .search { width: auto; flex: 1; margin-left: 8px; }
  .search kbd { display: none; }
  .brand span { display: none; }
  .brand { margin-right: 0; }
  .post { padding: 12px 14px; gap: 10px; }
  .day { padding: 14px 14px 6px; }
  .chips { padding: 10px 12px; }
  .host { display: none; }
}
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { animation: none !important; transition: none !important; scroll-behavior: auto !important; }
}
`
