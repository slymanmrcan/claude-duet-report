package main

// The page is a single chronological timeline in the style of a social feed
// (Bluesky / X column, daily.dev post anatomy): one stream of posts across all
// feeds, newest first, with day separators, a sticky filter bar and a sidebar
// on wide screens.

const pageTpl = `{{define "post" -}}
{{- $r := .Root -}}{{- with .It -}}
{{- $v := view . -}}
<article class="post f-{{.Feed}}" id="{{.ID}}" data-feed="{{.Feed}}" data-href="{{$r}}{{istr .}}" data-tags="{{range .Tags}}{{.}} {{end}}">
  <a class="av" href="{{$v.SourceURL}}" rel="noopener" target="_blank" aria-hidden="true" tabindex="-1">
    <img src="{{$v.Avatar}}" alt="" loading="lazy" decoding="async" width="40" height="40" onerror="this.remove()">
    <span class="av-fb">{{$v.Initial}}</span>
  </a>
  <div class="pb">
    <div class="ph">
      <a class="src" href="{{$v.SourceURL}}" rel="noopener" target="_blank">{{$v.Source}}</a>
      <span class="badge">{{short .Feed}}</span>
      <span class="dot" aria-hidden="true">·</span>
      <a class="when" href="{{$r}}{{istr .}}"><time datetime="{{iso .}}" title="{{full .}}">{{clock .}}</time></a>
    </div>
    <h2 class="pt"><a href="{{$r}}{{istr .}}">{{.Title}}</a></h2>
    <p class="ps">{{$v.Summary}}</p>
    {{- if $v.Preview}}
    <a class="card" href="{{$r}}{{istr .}}" aria-label="{{.Title}} detayı">
      <img src="{{$v.Preview}}" alt="" loading="lazy" decoding="async" width="1200" height="600" onerror="this.parentNode.remove()">
    </a>
    {{- end}}
    <div class="pf">
      {{- if $v.Lang}}<span class="lang"><i style="background:{{$v.LangColor}}"></i>{{$v.Lang}}</span>{{end}}
      {{- if $v.Stars}}<span class="stars"><svg viewBox="0 0 16 16" width="13" height="13" aria-hidden="true"><path d="M8 1.6l1.9 3.9 4.3.6-3.1 3 .7 4.3L8 11.4l-3.8 2 .7-4.3-3.1-3 4.3-.6z" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/></svg>{{$v.Stars}}</span>{{end}}
      {{- range .Tags}}<button type="button" class="tag" data-tag="{{.}}">#{{.}}</button>{{end}}
      <a class="host" href="{{(index .Links 0).URL}}" rel="noopener" target="_blank" title="Kaynağı aç">{{domain .}} ↗</a>
    </div>
  </div>
</article>
{{- end}}{{- end}}

{{define "cmds" -}}
{{- range .}}
<div class="cmd">
  {{- with .Label}}<div class="cmd-l">{{.}}</div>{{end}}
  <pre><code>{{.Cmd}}</code></pre>
</div>
{{- end}}
{{- end}}

{{define "detail" -}}
{{- $r := .Root -}}{{- with .Detail -}}{{- $v := .V -}}{{- with .It -}}
<div class="crumb">
  <a href="{{$r}}" class="back"><svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M13 8H3M7.5 3.5 3 8l4.5 4.5" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>Akış</a>
  <span class="sep">/</span><a href="{{$r}}{{.Feed}}/" class="cf f-{{.Feed}}"><i></i>{{$.Detail.FeedTitle}}</a>
</div>
<article class="detail f-{{.Feed}}" id="{{.ID}}">
  <div class="dh">
    <a class="av" href="{{$v.SourceURL}}" rel="noopener" target="_blank" aria-hidden="true" tabindex="-1">
      <img src="{{$v.Avatar}}" alt="" decoding="async" width="40" height="40" onerror="this.remove()">
      <span class="av-fb">{{$v.Initial}}</span>
    </a>
    <div class="dh-t">
      <div class="ph">
        <a class="src" href="{{$v.SourceURL}}" rel="noopener" target="_blank">{{$v.Source}}</a>
        <span class="badge">{{short .Feed}}</span>
      </div>
      <div class="dmeta"><time datetime="{{iso .}}" data-abs>{{full .}}</time></div>
    </div>
  </div>
  <h1 class="dt">{{.Title}}</h1>
  <div class="lead">{{range lines $v.Summary}}{{with .}}<p>{{.}}</p>{{end}}{{end}}</div>

  {{- if or $v.Lang $v.Stars $.Detail.Facts}}
  <dl class="facts">
    {{- if $v.Lang}}<div><dt>Dil</dt><dd><span class="lang"><i style="background:{{$v.LangColor}}"></i>{{$v.Lang}}</span></dd></div>{{end}}
    {{- if $v.Stars}}<div><dt>Yıldız</dt><dd class="mono">{{$v.Stars}}</dd></div>{{end}}
    {{- range $.Detail.Facts}}<div><dt>{{.K}}</dt><dd{{if .Mono}} class="mono"{{end}}>{{if .URL}}<a href="{{.URL}}" rel="noopener" target="_blank">{{.V}}</a>{{else}}{{.V}}{{end}}</dd></div>{{end}}
  </dl>
  {{- end}}

  {{- if $v.Preview}}
  <a class="card" href="{{(index .Links 0).URL}}" rel="noopener" target="_blank" aria-label="{{.Title}} kaynağı">
    <img src="{{$v.Preview}}" alt="" decoding="async" width="1200" height="600" onerror="this.parentNode.remove()">
  </a>
  {{- end}}

  {{- with .News}}
  {{- with .Points}}<section class="sec"><h2>Özet</h2><ul class="pts">{{range .}}<li>{{.}}</li>{{end}}</ul></section>{{end}}
  {{- with .Why}}<section class="sec"><h2>Neden önemli</h2>{{range lines .}}{{with .}}<p>{{.}}</p>{{end}}{{end}}</section>{{end}}
  {{- if or .Impact $.Detail.Impact}}<section class="sec"><h2>Go, .NET ve Next.js işine etkisi{{with $.Detail.Impact}} <span class="lv {{$.Detail.ImpactCls}}">{{.}}</span>{{end}}</h2>{{range lines .Impact}}{{with .}}<p>{{.}}</p>{{end}}{{end}}</section>{{end}}
  {{- end}}

  {{- with .Repo}}
  {{- with .Highlights}}<section class="sec"><h2>Öne çıkanlar</h2><ul class="pts">{{range .}}<li>{{.}}</li>{{end}}</ul></section>{{end}}
  {{- with .Install}}<section class="sec"><h2>Kurulum</h2>{{template "cmds" .}}</section>{{end}}
  {{- with .Compare}}<section class="sec"><h2>Benzerlerinden farkı</h2>{{range lines .}}{{with .}}<p>{{.}}</p>{{end}}{{end}}</section>{{end}}
  {{- end}}

  {{- with .Advisory}}
  {{- with .Highlights}}<section class="sec"><h2>Neler değişti</h2><ul class="pts">{{range .}}<li>{{.}}</li>{{end}}</ul></section>{{end}}
  {{- with .Upgrade}}<section class="sec"><h2>Yükseltme</h2>{{template "cmds" .}}</section>{{end}}
  {{- end}}

  {{- with $.Detail.Body}}<section class="sec md">{{.}}</section>{{end}}

  <section class="sec">
    <h2>Kaynaklar</h2>
    <ul class="srcs">
      {{- range .Links}}
      <li><a href="{{.URL}}" rel="noopener" target="_blank"><img src="https://icons.duckduckgo.com/ip3/{{host .URL}}.ico" alt="" width="16" height="16" loading="lazy" onerror="this.remove()"><span class="st">{{.Title}}</span><span class="sh">{{host .URL}} ↗</span></a></li>
      {{- end}}
    </ul>
  </section>
  {{- with .Tags}}<div class="dtags">{{range .}}<a class="tag" href="{{$r}}?q=%23{{.}}">#{{.}}</a>{{end}}</div>{{end}}
</article>
{{- if or $.Detail.Newer $.Detail.Older}}
<nav class="pn" aria-label="Önceki ve sonraki kayıt">
  {{- with $.Detail.Newer}}<a class="pn-a" href="{{$r}}{{istr .}}"><span>← Daha yeni</span><b>{{.Title}}</b></a>{{else}}<span></span>{{end}}
  {{- with $.Detail.Older}}<a class="pn-a nx" href="{{$r}}{{istr .}}"><span>Daha eski →</span><b>{{.Title}}</b></a>{{end}}
</nav>
{{- else}}<div class="pn-end"></div>{{end}}
{{- end}}{{- end}}
{{- end}}<!doctype html>
<html lang="tr" data-theme="dark">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>{{.Title}} · claude-duet</title>
<meta name="description" content="{{.Desc}}">
<meta property="og:site_name" content="claude-duet">
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Desc}}">
<meta property="og:type" content="{{if .Detail}}article{{else}}website{{end}}">
<meta property="og:locale" content="tr_TR">
{{- with .OGURL}}
<meta property="og:url" content="{{.}}">
<link rel="canonical" href="{{.}}">{{end}}
{{- with .OGImage}}
<meta property="og:image" content="{{.}}">
<meta name="twitter:card" content="summary_large_image">{{else}}
<meta name="twitter:card" content="summary">{{end}}
<meta name="theme-color" content="#09090b">
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect width='32' height='32' rx='8' fill='%2309090b'/%3E%3Ccircle cx='13' cy='16' r='7' fill='none' stroke='%23e8e8ec' stroke-width='2.5'/%3E%3Ccircle cx='19' cy='16' r='7' fill='none' stroke='%23d97757' stroke-width='2.5'/%3E%3C/svg%3E">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:opsz,wght@14..32,400;14..32,500;14..32,600;14..32,700&family=JetBrains+Mono:wght@400;500&display=swap">
<link rel="stylesheet" href="{{.Root}}style.css?v={{.CSSv}}">
<link rel="alternate" type="application/rss+xml" title="{{.RSSTitle}}" href="{{.Root}}{{.RSS}}">
<script>try{var t=localStorage.getItem("theme");if(t)document.documentElement.dataset.theme=t}catch(e){}</script>
</head>
<body data-root="{{.Root}}">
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
  {{- if .Detail}}
  {{template "detail" .}}
  {{- else}}
  {{- with .Heading}}<div class="colhead"><h1>{{.}}</h1>{{with $.Sub}}<p>{{.}}</p>{{end}}</div>{{end}}

  <div class="tl" id="tl">
  {{- range .Groups}}
    <div class="day" data-day="{{.Key}}"><span>{{.Label}}</span></div>
    {{- range .Items}}{{template "post" (pv . $.Root)}}{{end}}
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
  {{- end}}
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
  var root = document.documentElement, base = document.body.dataset.root || "";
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
    if (!a) return;
    if (t.hasAttribute("data-abs")) t.textContent += " · " + (a === "şimdi" ? a : a + " önce");
    else t.textContent = a;
  });
  function ymd(d) { return d.toLocaleDateString("sv-SE", { timeZone: "Europe/Istanbul" }) }
  var today = ymd(now), yest = ymd(new Date(now - DAY));
  [].forEach.call(document.querySelectorAll(".day"), function (el) {
    var k = el.dataset.day;
    if (k === today) el.firstChild.textContent = "Bugün";
    else if (k === yest) el.firstChild.textContent = "Dün";
  });

  // every code block of a detail page gets a header with its label and a copy button
  [].forEach.call(document.querySelectorAll(".detail pre"), function (pre) {
    var box = document.createElement("div"), bar = document.createElement("div"), lab = document.createElement("span");
    box.className = "cb"; bar.className = "cb-h";
    var prev = pre.previousElementSibling, code = pre.querySelector("code");
    if (prev && prev.classList.contains("cmd-l")) { lab.textContent = prev.textContent; prev.remove(); }
    else {
      var m = code && /language-([\w+-]+)/.exec(code.className);
      lab.textContent = m ? m[1] : "kod";
    }
    var b = document.createElement("button");
    b.type = "button"; b.className = "copy"; b.textContent = "Kopyala";
    b.addEventListener("click", function () {
      var txt = (code || pre).innerText.replace(/\n$/, "");
      function ok() { b.textContent = "Kopyalandı"; b.classList.add("ok"); setTimeout(function () { b.textContent = "Kopyala"; b.classList.remove("ok") }, 1400) }
      if (navigator.clipboard) navigator.clipboard.writeText(txt).then(ok, function () {});
      else { var r = document.createRange(); r.selectNodeContents(pre); var s = getSelection(); s.removeAllRanges(); s.addRange(r); document.execCommand("copy"); s.removeAllRanges(); ok(); }
    });
    bar.appendChild(lab); bar.appendChild(b);
    pre.parentNode.insertBefore(box, pre);
    box.appendChild(bar); box.appendChild(pre);
  });

  var q = document.getElementById("q");
  var tl = document.getElementById("tl");
  var topBtn = document.getElementById("totop");
  window.addEventListener("scroll", function () { topBtn.hidden = scrollY < 900 }, { passive: true });
  topBtn.addEventListener("click", function () { window.scrollTo({ top: 0, behavior: "smooth" }) });
  document.addEventListener("keydown", function (e) {
    if (e.key === "/" && document.activeElement !== q) { e.preventDefault(); q.focus(); }
  });

  // pages without a timeline (detail pages): search and tags go to the home feed
  if (!tl) {
    q.addEventListener("keydown", function (e) {
      if (e.key === "Enter" && q.value.trim()) location.href = base + "?q=" + encodeURIComponent(q.value.trim());
    });
    document.addEventListener("click", function (e) {
      var t = e.target.closest && e.target.closest("button.tag");
      if (t) location.href = base + "?q=" + encodeURIComponent("#" + t.dataset.tag);
    });
    return;
  }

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
  var nohit = document.getElementById("nohit");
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
  q.addEventListener("keydown", function (e) {
    if (e.key === "Escape") { q.value = ""; run(); q.blur(); }
  });
  var qs = new URLSearchParams(location.search).get("q");
  if (qs) { q.value = qs; run(); }
  document.addEventListener("click", function (e) {
    var t = e.target.closest && e.target.closest(".tag");
    if (t) { q.value = "#" + t.dataset.tag; run(); window.scrollTo({ top: 0, behavior: "smooth" }); return; }
    var p = e.target.closest && e.target.closest(".post");
    if (p && !e.target.closest("a,button") && !getSelection().toString()) {
      if (e.metaKey || e.ctrlKey) window.open(p.dataset.href, "_blank");
      else location.href = p.dataset.href;
    }
  });

  if (location.hash.length > 1) {
    var el = document.getElementById(decodeURIComponent(location.hash.slice(1)));
    if (el) {
      var i = posts.indexOf(el);
      if (i >= shown) reveal(i - shown + PAGE);
      el.classList.add("hit");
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
.host { margin-left: auto; font: 400 12px/1.6 var(--mono); color: var(--muted); }
.host:hover { color: var(--accent); }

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

/* detail page */
.crumb { display: flex; align-items: center; gap: 8px; padding: 12px 18px; border-bottom: 1px solid var(--line); font-size: 14px; color: var(--muted); }
.crumb a { display: inline-flex; align-items: center; gap: 6px; color: var(--text-2); }
.crumb a:hover { color: var(--text); }
.crumb .back { font-weight: 600; color: var(--text); }
.crumb .cf i { width: 7px; height: 7px; border-radius: 50%; background: var(--fc); }
.detail { padding: 18px 18px 8px; }
.dh { display: flex; align-items: center; gap: 12px; }
.dh-t { min-width: 0; }
.dmeta { color: var(--muted); font-size: 13px; }
.dt { margin: 16px 0 0; font-size: 26px; line-height: 1.22; font-weight: 700; letter-spacing: -.025em; text-wrap: balance; }
.lead { margin: 10px 0 0; color: var(--text-2); font-size: 16.5px; line-height: 1.6; }
.lead p { margin: 0 0 8px; }
.lead p:last-child { margin-bottom: 0; }
.pn-end { height: 48px; }
.sec h2 .lv { margin-left: 6px; text-transform: none; letter-spacing: 0; font-family: var(--sans); vertical-align: 1px; }
.facts {
  margin: 18px 0 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  border: 1px solid var(--line); border-radius: 14px; overflow: hidden; background: var(--card);
}
.facts div { padding: 11px 14px; border-right: 1px solid var(--line); border-bottom: 1px solid var(--line); margin: 0 -1px -1px 0; min-width: 0; }
.facts dt { font: 500 10.5px/1 var(--mono); letter-spacing: .06em; text-transform: uppercase; color: var(--muted); }
.facts dd { margin: 6px 0 0; font-size: 14px; font-weight: 500; overflow-wrap: anywhere; }
.facts dd.mono { font: 500 13px/1.4 var(--mono); }
.facts a { text-decoration: underline; text-decoration-color: var(--line-2); text-underline-offset: 3px; }
.facts a:hover { color: var(--accent); }
.lv { display: inline-block; font-size: 12.5px; padding: 2px 8px; border-radius: 999px; background: var(--bg-2); border: 1px solid var(--line-2); }
.lv-none { color: var(--muted); }
.lv-low { color: #60a5fa; border-color: color-mix(in srgb, #60a5fa 40%, transparent); }
.lv-medium { color: #f59e0b; border-color: color-mix(in srgb, #f59e0b 40%, transparent); }
.lv-high { color: #f87171; border-color: color-mix(in srgb, #f87171 45%, transparent); }
.detail .card { margin-top: 16px; }
.sec { margin-top: 26px; }
.sec h2, .md h2 { margin: 0 0 10px; font-size: 13px; font-weight: 600; letter-spacing: .06em; text-transform: uppercase; color: var(--muted); font-family: var(--mono); }
.sec p, .md p, .md li { color: var(--text); font-size: 15.5px; line-height: 1.7; }
.sec p { margin: 0 0 10px; }
.pts { margin: 0; padding: 0; list-style: none; }
.pts li { position: relative; padding: 0 0 8px 20px; font-size: 15.5px; line-height: 1.6; }
.pts li::before { content: ""; position: absolute; left: 4px; top: .62em; width: 6px; height: 6px; border-radius: 50%; background: var(--fc); }
.md > :first-child { margin-top: 0; }
.md h2 { margin-top: 24px; }
.md h3 { margin: 20px 0 8px; font-size: 16px; font-weight: 600; }
.md ul, .md ol { padding-left: 22px; margin: 0 0 12px; }
.md a { color: var(--accent); text-decoration: underline; text-underline-offset: 3px; }
.md code, .sec p code { font: 13px/1.5 var(--mono); padding: 1px 5px; border-radius: 5px; background: var(--bg-2); border: 1px solid var(--line); }
.md blockquote { margin: 0 0 12px; padding: 2px 14px; border-left: 3px solid var(--line-2); color: var(--text-2); }
.md table { border-collapse: collapse; width: 100%; font-size: 14px; margin: 0 0 14px; display: block; overflow-x: auto; }
.md th, .md td { border: 1px solid var(--line); padding: 6px 10px; text-align: left; }
.md th { background: var(--bg-2); }
.cmd { margin: 0; }
.cmd-l { font: 500 12px/1 var(--mono); color: var(--text-2); margin: 0 0 6px; }
.cb { margin: 0 0 12px; border: 1px solid var(--line); border-radius: 12px; overflow: hidden; background: var(--bg-2); }
.cb-h {
  display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 5px 6px 5px 14px;
  border-bottom: 1px solid var(--line); font: 500 12px/1.4 var(--mono); color: var(--muted);
}
.detail pre { margin: 0 0 12px; padding: 12px 14px; overflow-x: auto; font: 13px/1.6 var(--mono); color: var(--text); background: var(--bg-2); border: 1px solid var(--line); border-radius: 12px; }
.cb pre { margin: 0; border: 0; border-radius: 0; }
.detail pre code { font: inherit; padding: 0; border: 0; background: none; white-space: pre; }
.copy {
  flex: none; height: 26px; padding: 0 10px; border-radius: 7px; cursor: pointer;
  border: 1px solid var(--line-2); background: var(--bg); color: var(--text-2); font: 500 11.5px/1 var(--mono);
}
.copy:hover { color: var(--text); border-color: var(--muted); }
.copy.ok { color: var(--f-repos); border-color: var(--f-repos); }
.srcs { list-style: none; margin: 0; padding: 0; border: 1px solid var(--line); border-radius: 14px; overflow: hidden; }
.srcs li + li { border-top: 1px solid var(--line); }
.srcs a { display: flex; align-items: center; gap: 10px; padding: 11px 14px; font-size: 14.5px; transition: background .15s; }
.srcs a:hover { background: var(--hover); }
.srcs img { width: 16px; height: 16px; border-radius: 3px; flex: none; }
.srcs .st { flex: 1; min-width: 0; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.srcs .sh { font: 12px/1 var(--mono); color: var(--muted); flex: none; }
.dtags { display: flex; flex-wrap: wrap; gap: 4px 12px; margin: 18px 0 6px; }
.dtags .tag { font-size: 13px; }
.pn { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; padding: 14px 18px 60px; border-top: 1px solid var(--line); margin-top: 18px; }
.pn-a { display: block; padding: 12px 14px; border: 1px solid var(--line); border-radius: 14px; min-width: 0; transition: border-color .15s, background .15s; }
.pn-a:hover { border-color: var(--line-2); background: var(--hover); }
.pn-a span { display: block; font: 500 11.5px/1 var(--mono); color: var(--muted); margin-bottom: 6px; }
.pn-a b { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; font-size: 14px; font-weight: 600; line-height: 1.4; }
.pn-a.nx { text-align: right; grid-column: 2; }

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
  .detail { padding: 16px 14px 8px; }
  .crumb { padding: 12px 14px; }
  .dt { font-size: 22px; }
  .lead { font-size: 15.5px; }
  .pn { padding: 14px 14px 60px; }
}
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { animation: none !important; transition: none !important; scroll-behavior: auto !important; }
}
`
