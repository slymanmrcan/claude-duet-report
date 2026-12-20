package main

// The site is a research index, not a news feed: a searchable grid of sourced
// records (desktop apps, repositories, release and security notes, AI
// developments) with category and platform filters, and a dossier-style
// detail page for every record.

const pageTpl = `{{define "card" -}}
{{- $r := .Root -}}{{- with .It -}}
{{- $v := view . -}}
<article class="rc f-{{.Feed}}" id="{{.ID}}" data-feed="{{.Feed}}" data-href="{{$r}}{{istr .}}" data-tags="{{range .Tags}}{{.}} {{end}}" data-plats="{{plats .}}" data-date="{{iso .}}">
  <div class="rc-h">
    <span class="cat"><i></i>{{short .Feed}}</span>
    <span class="who"><img src="{{$v.Avatar}}" alt="" loading="lazy" decoding="async" width="16" height="16" onerror="this.remove()">{{$v.Source}}</span>
    <time class="when" datetime="{{iso .}}" title="{{full .}}">{{clock .}}</time>
  </div>
  <h2 class="rc-t"><a href="{{$r}}{{istr .}}">{{.Title}}</a></h2>
  <p class="rc-s">{{$v.Summary}}</p>
  {{- with chips .}}
  <div class="rc-c">{{range .}}<span class="ch {{.Cls}}">{{.T}}</span>{{end}}</div>
  {{- end}}
  <div class="rc-f">
    <span class="nsrc" title="Kaynak sayısı"><svg viewBox="0 0 16 16" width="12" height="12" aria-hidden="true"><path d="M6.5 9.5 9.5 6.5M7 4.5l1.2-1.2a2.5 2.5 0 0 1 3.5 3.5L10.5 8M9 11.5l-1.2 1.2a2.5 2.5 0 0 1-3.5-3.5L5.5 8" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/></svg>{{nsrc .}} kaynak</span>
    {{- range $i, $t := .Tags}}{{if lt $i 3}}<button type="button" class="tag" data-tag="{{$t}}">#{{$t}}</button>{{end}}{{end}}
    <a class="host" href="{{(index .Links 0).URL}}" rel="noopener" target="_blank" title="Kaynağı aç">{{domain .}} ↗</a>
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
{{- $r := .Root -}}{{- with .Detail -}}{{- $v := .V -}}{{- $d := . -}}{{- with .It -}}
<nav class="crumb" aria-label="Konum">
  <a href="{{$r}}" class="back"><svg viewBox="0 0 16 16" width="15" height="15" aria-hidden="true"><path d="M13 8H3M7.5 3.5 3 8l4.5 4.5" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>Dizin</a>
  <span class="sep">/</span><a href="{{$r}}{{.Feed}}/" class="cf f-{{.Feed}}"><i></i>{{$d.FeedTitle}}</a>
</nav>
<div class="dossier f-{{.Feed}}">
<article class="detail" id="{{.ID}}">
  <div class="d-meta"><span class="cat"><i></i>{{$d.FeedTitle}}</span><time datetime="{{iso .}}" data-abs>{{full .}}</time></div>
  <h1 class="dt">{{.Title}}</h1>
  <div class="lead">{{range lines $v.Summary}}{{with .}}<p>{{.}}</p>{{end}}{{end}}</div>

  {{- if $v.Preview}}
  <a class="card" href="{{(index .Links 0).URL}}" rel="noopener" target="_blank" aria-label="{{.Title}} kaynağı">
    <img src="{{$v.Preview}}" alt="" decoding="async" width="1200" height="600" onerror="this.parentNode.remove()">
  </a>
  {{- end}}

  {{- with .News}}
  {{- with .Points}}<section class="sec"><h2>Özet</h2><ul class="pts">{{range .}}<li>{{.}}</li>{{end}}</ul></section>{{end}}
  {{- with .Why}}<section class="sec"><h2>Neden önemli</h2>{{range lines .}}{{with .}}<p>{{.}}</p>{{end}}{{end}}</section>{{end}}
  {{- if or .Impact $d.Impact}}<section class="sec"><h2>Go, .NET ve Next.js işine etkisi{{with $d.Impact}} <span class="lv {{$d.ImpactCls}}">{{.}}</span>{{end}}</h2>{{range lines .Impact}}{{with .}}<p>{{.}}</p>{{end}}{{end}}</section>{{end}}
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

  {{- with $d.Body}}<section class="sec md"><h2>Notlar</h2>{{.}}</section>{{end}}
</article>

<aside class="dpanel">
  <section class="pbox">
    <h3>Künye</h3>
    <dl class="kv">
      <div><dt>Kategori</dt><dd>{{$d.FeedTitle}}</dd></div>
      <div><dt>Tarih</dt><dd>{{full .}}</dd></div>
      {{- if $v.Lang}}<div><dt>Dil</dt><dd><span class="lang"><i style="background:{{$v.LangColor}}"></i>{{$v.Lang}}</span></dd></div>{{end}}
      {{- if $v.Stars}}<div><dt>Yıldız</dt><dd class="mono">{{$v.Stars}}</dd></div>{{end}}
      {{- range $d.Facts}}<div><dt>{{.K}}</dt><dd{{if .Mono}} class="mono"{{end}}>{{if .URL}}<a href="{{.URL}}" rel="noopener" target="_blank">{{.V}}</a>{{else}}{{.V}}{{end}}</dd></div>{{end}}
      <div><dt>Kaynak</dt><dd>{{nsrc .}}</dd></div>
    </dl>
  </section>
  <section class="pbox">
    <h3>Kaynaklar</h3>
    <ul class="srcs">
      {{- range .Links}}
      <li><a href="{{.URL}}" rel="noopener" target="_blank"><img src="https://icons.duckduckgo.com/ip3/{{host .URL}}.ico" alt="" width="16" height="16" loading="lazy" onerror="this.remove()"><span class="st">{{.Title}}</span><span class="sh">{{host .URL}} ↗</span></a></li>
      {{- end}}
    </ul>
  </section>
  {{- with .Tags}}<div class="dtags">{{range .}}<a class="tag" href="{{$r}}?q=%23{{.}}">#{{.}}</a>{{end}}</div>{{end}}
</aside>
</div>
{{- if or $d.Newer $d.Older}}
<nav class="pn" aria-label="Aynı kategoride önceki ve sonraki kayıt">
  {{- with $d.Newer}}<a class="pn-a" href="{{$r}}{{istr .}}"><span>← Daha yeni</span><b>{{.Title}}</b></a>{{else}}<span></span>{{end}}
  {{- with $d.Older}}<a class="pn-a nx" href="{{$r}}{{istr .}}"><span>Daha eski →</span><b>{{.Title}}</b></a>{{end}}
</nav>
{{- end}}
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
<meta name="theme-color" content="#0a0a0c">
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect width='32' height='32' rx='8' fill='%230a0a0c'/%3E%3Ccircle cx='14' cy='14' r='6.5' fill='none' stroke='%23e8e8ec' stroke-width='2.5'/%3E%3Cpath d='m19 19 6 6' stroke='%23e0805f' stroke-width='2.8' stroke-linecap='round'/%3E%3C/svg%3E">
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
    <a class="brand" href="{{.Root}}" aria-label="claude-duet araştırma dizini">
      <svg viewBox="0 0 32 32" width="22" height="22" aria-hidden="true"><circle cx="14" cy="14" r="7" fill="none" stroke="currentColor" stroke-width="2.6"/><path d="m19.5 19.5 6 6" stroke="var(--accent)" stroke-width="3" stroke-linecap="round"/></svg>
      <span>claude-duet</span><em>araştırma</em>
    </a>
    <nav class="tnav" aria-label="Kategoriler">
      {{- range .Feeds}}<a class="f-{{.ID}}{{if eq .ID $.Active}} on{{end}}" href="{{$.Root}}{{.ID}}/"><i></i>{{.Title}}</a>{{end}}
    </nav>
    {{- if .Detail}}
    <label class="search">
      <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><circle cx="7" cy="7" r="4.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="m10.5 10.5 3 3" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>
      <input id="q" type="search" placeholder="Dizinde ara" autocomplete="off" aria-label="Dizinde ara">
    </label>
    {{- end}}
    <a class="ib" href="{{.Root}}{{.RSS}}" title="{{.RSSTitle}} (RSS)" aria-label="RSS">
      <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M3 2.5a10.5 10.5 0 0 1 10.5 10.5M3 6.5A6.5 6.5 0 0 1 9.5 13" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/><circle cx="3.75" cy="12.25" r="1.25" fill="currentColor"/></svg>
    </a>
    <button class="ib" id="theme" type="button" title="Tema" aria-label="Açık / koyu tema">
      <svg class="i-sun" viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><circle cx="8" cy="8" r="3" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M8 1.5v1.5M8 13v1.5M1.5 8H3M13 8h1.5M3.4 3.4l1 1M11.6 11.6l1 1M3.4 12.6l1-1M11.6 4.4l1-1" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>
      <svg class="i-moon" viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M13.5 9.5A5.5 5.5 0 0 1 6.5 2.5a5.5 5.5 0 1 0 7 7z" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/></svg>
    </button>
  </div>
</header>

<main class="wrap">
{{- if .Detail}}
{{template "detail" .}}
{{- else}}
{{- if .Home}}
<section class="hero">
  <p class="eyebrow"><span class="pulse" aria-hidden="true"></span>Kaynaklı teknoloji dizini</p>
  <h1>Her şeyi araştır,<br><span>kaynağıyla birlikte.</span></h1>
  <p class="hero-p">Faydalı masaüstü uygulamaları, yeni repolar, sürüm ve güvenlik notları, AI gelişmeleri. Her kayıt kaynağa bağlı; doğrulanmamış iddialar bu dizinde yok.</p>
  <label class="bigsearch">
    <svg viewBox="0 0 16 16" width="18" height="18" aria-hidden="true"><circle cx="7" cy="7" r="4.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="m10.5 10.5 3 3" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>
    <input id="q" type="search" placeholder="Uygulama, repo, CVE, sürüm, etiket ara" autocomplete="off" aria-label="Dizinde ara">
    <kbd>/</kbd>
  </label>
  <dl class="kpis">
    <div><dt>Kayıt</dt><dd>{{.Total}}</dd></div>
    <div><dt>Kaynak bağlantısı</dt><dd>{{.Sources}}</dd></div>
    <div><dt>Kategori</dt><dd>{{len .Feeds}}</dd></div>
    <div><dt>Son kayıt</dt><dd class="sm">{{.Updated}}</dd></div>
  </dl>
</section>
<section class="cats" aria-label="Kategoriler">
  {{- range .Feeds}}
  <a class="cat-t f-{{.ID}}" href="{{.ID}}/">
    <span class="ct-top"><i></i><span class="ct-n">{{index $.Counts .ID}}</span></span>
    <b>{{.Title}}</b>
    <span class="ct-d">{{.Description}}</span>
    <span class="ct-a">İncele →</span>
  </a>
  {{- end}}
</section>
{{- else}}
<section class="hero sm{{with .Feed}} f-{{.ID}}{{end}}">
  <nav class="crumb" aria-label="Konum"><a href="{{.Root}}" class="back">Dizin</a>{{with .Feed}}{{if ne $.Heading .Title}}<span class="sep">/</span><a href="{{$.Root}}{{.ID}}/">{{.Title}}</a>{{end}}{{end}}</nav>
  <h1><i></i>{{.Heading}}</h1>
  {{- with .Sub}}<p class="hero-p">{{.}}</p>{{end}}
  <label class="bigsearch">
    <svg viewBox="0 0 16 16" width="18" height="18" aria-hidden="true"><circle cx="7" cy="7" r="4.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="m10.5 10.5 3 3" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>
    <input id="q" type="search" placeholder="Bu kategoride ara" autocomplete="off" aria-label="Bu kategoride ara">
    <kbd>/</kbd>
  </label>
</section>
{{- end}}

<div class="bar" id="bar">
  {{- if .Home}}
  <div class="segs" role="group" aria-label="Kategori filtresi">
    <button type="button" class="seg on" data-c="">Tümü<span>{{.Total}}</span></button>
    {{- range .Feeds}}<button type="button" class="seg f-{{.ID}}" data-c="{{.ID}}"><i></i>{{short .ID}}<span>{{index $.Counts .ID}}</span></button>{{end}}
  </div>
  {{- end}}
  {{- if or .Home (eq .Active "apps") (eq .Active "repos")}}
  <div class="plats" role="group" aria-label="Platform filtresi">
    <button type="button" class="pl" data-p="macos">macOS</button>
    <button type="button" class="pl" data-p="windows">Windows</button>
    <button type="button" class="pl" data-p="linux">Linux</button>
  </div>
  {{- end}}
  <div class="bar-r">
    <span class="cnt" id="cnt" aria-live="polite"></span>
    <label class="sort"><span class="vh">Sırala</span>
      <select id="sort" aria-label="Sırala">
        <option value="new">En yeni</option>
        <option value="old">En eski</option>
        <option value="az">A → Z</option>
      </select>
    </label>
  </div>
</div>

<div class="grid" id="tl">
  {{- range .Items}}{{template "card" (pv . $.Root)}}{{else}}
  <p class="empty">Henüz kayıt yok.</p>
  {{- end}}
</div>
<p class="empty" id="nohit" hidden>Filtrelere uyan kayıt yok. <button type="button" class="link" id="clear">Filtreleri temizle</button></p>
<div id="more" class="more" hidden><button type="button" class="morebtn" id="morebtn">Daha fazla göster</button></div>
<div class="end" id="end">
  {{- with .More}}<p>{{.}}</p>{{end}}
  {{- with .Years}}<p class="years">Arşiv: {{range .}}<a href="{{.}}/">{{.}}</a>{{end}}</p>{{end}}
</div>

{{- if and .Home .TopTags}}
<section class="tagsec">
  <h2>Konular</h2>
  <div class="tagcloud">{{range .TopTags}}<button type="button" class="tag" data-tag="{{.Tag}}">#{{.Tag}}<span>{{.N}}</span></button>{{end}}</div>
</section>
{{- end}}
{{- end}}
</main>

<footer class="foot">
  <div class="foot-in">
    <div class="fcol">
      <b>claude-duet</b>
      <p>Claude Duet rutinlerinin kaynaklı kayıtları. Her kayıt repoda düz bir JSON dosyası; site ve RSS bunlardan üretiliyor.{{if .Hidden}} Doğrulanmamış {{.Hidden}} kayıt arşivde tutuluyor, sitede ve RSS'te gösterilmiyor.{{end}}</p>
    </div>
    <div class="fcol">
      <b>Abone ol</b>
      <ul class="subs">
        <li><a href="{{.Root}}feed.xml">Tüm kayıtlar <code>feed.xml</code></a></li>
        {{- range .Feeds}}<li><a href="{{$.Root}}{{.ID}}/feed.xml">{{.Title}} <code>{{.ID}}</code></a></li>{{end}}
        <li><a href="{{.Root}}api/items.json">JSON <code>api/items.json</code></a></li>
      </ul>
    </div>
  </div>
  <p class="built">derleme {{.Built}}</p>
</footer>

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

  // relative times, computed in the reader's browser so they never go stale
  var now = new Date();
  function ago(d) {
    var s = (now - d) / 1000;
    if (s < 60) return "şimdi";
    if (s < 3600) return Math.floor(s / 60) + " dk önce";
    if (s < 86400) return Math.floor(s / 3600) + " sa önce";
    if (s < 7 * 86400) return Math.floor(s / 86400) + " gün önce";
    return null;
  }
  [].forEach.call(document.querySelectorAll("time[datetime]"), function (t) {
    var a = ago(new Date(t.getAttribute("datetime")));
    if (!a) return;
    if (t.hasAttribute("data-abs")) t.textContent += " · " + a;
    else t.textContent = a;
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
  var grid = document.getElementById("tl");
  var topBtn = document.getElementById("totop");
  window.addEventListener("scroll", function () { topBtn.hidden = scrollY < 900 }, { passive: true });
  topBtn.addEventListener("click", function () { window.scrollTo({ top: 0, behavior: "smooth" }) });
  document.addEventListener("keydown", function (e) {
    var tag = document.activeElement && document.activeElement.tagName;
    if (e.key === "/" && q && document.activeElement !== q && tag !== "INPUT" && tag !== "SELECT") { e.preventDefault(); q.focus(); }
  });

  // detail pages: search and tags go to the index
  if (!grid) {
    if (q) q.addEventListener("keydown", function (e) {
      if (e.key === "Enter" && q.value.trim()) location.href = base + "?q=" + encodeURIComponent(q.value.trim());
    });
    return;
  }

  var cards = [].slice.call(grid.querySelectorAll(".rc"));
  var PAGE = 24, shown = PAGE;
  var st = { q: "", c: "", p: "", sort: "new" };
  var cnt = document.getElementById("cnt"), nohit = document.getElementById("nohit");
  var more = document.getElementById("more"), end = document.getElementById("end");
  var sortSel = document.getElementById("sort");
  var segs = [].slice.call(document.querySelectorAll(".seg"));
  var pls = [].slice.call(document.querySelectorAll(".pl"));
  cards.forEach(function (c) {
    c._t = (c.textContent + " " + c.dataset.tags).toLocaleLowerCase("tr");
    c._title = c.querySelector(".rc-t").textContent.trim();
    c._d = c.dataset.date;
  });

  function matches(c) {
    if (st.c && c.dataset.feed !== st.c) return false;
    if (st.p && (" " + c.dataset.plats + " ").indexOf(" " + st.p + " ") < 0) return false;
    if (!st.q) return true;
    var words = st.q.toLocaleLowerCase("tr").replace(/#/g, "").split(/\s+/).filter(Boolean);
    return words.every(function (w) { return c._t.indexOf(w) >= 0 });
  }
  function order(list) {
    var s = st.sort;
    return list.slice().sort(function (a, b) {
      if (s === "az") return a._title.localeCompare(b._title, "tr");
      if (s === "old") return a._d < b._d ? -1 : a._d > b._d ? 1 : 0;
      return a._d > b._d ? -1 : a._d < b._d ? 1 : 0;
    });
  }
  function sync() {
    var p = new URLSearchParams();
    if (st.q) p.set("q", st.q);
    if (st.c) p.set("c", st.c);
    if (st.p) p.set("p", st.p);
    if (st.sort !== "new") p.set("s", st.sort);
    var s = p.toString();
    history.replaceState(null, "", location.pathname + (s ? "?" + s : "") + location.hash);
  }
  function apply(keep) {
    if (!keep) shown = PAGE;
    var hit = order(cards.filter(matches));
    var miss = cards.filter(function (c) { return hit.indexOf(c) < 0 });
    hit.concat(miss).forEach(function (c) { grid.appendChild(c) });
    hit.forEach(function (c, i) { c.hidden = i >= shown });
    miss.forEach(function (c) { c.hidden = true });
    var filtered = st.q || st.c || st.p;
    cnt.textContent = hit.length + (filtered ? " / " + cards.length : "") + " kayıt";
    nohit.hidden = hit.length > 0;
    more.hidden = hit.length <= shown;
    end.hidden = hit.length > shown || !!filtered;
    segs.forEach(function (b) { b.classList.toggle("on", b.dataset.c === st.c) });
    pls.forEach(function (b) { b.classList.toggle("on", b.dataset.p === st.p); b.setAttribute("aria-pressed", b.dataset.p === st.p) });
    sync();
  }

  if (q) {
    q.addEventListener("input", function () { st.q = q.value.trim(); apply() });
    q.addEventListener("keydown", function (e) { if (e.key === "Escape") { q.value = ""; st.q = ""; apply(); q.blur(); } });
  }
  segs.forEach(function (b) { b.addEventListener("click", function () { st.c = b.dataset.c; apply() }) });
  pls.forEach(function (b) { b.addEventListener("click", function () { st.p = st.p === b.dataset.p ? "" : b.dataset.p; apply() }) });
  sortSel.addEventListener("change", function () { st.sort = sortSel.value; apply() });
  document.getElementById("morebtn").addEventListener("click", function () { shown += PAGE; apply(true) });
  document.getElementById("clear").addEventListener("click", function () {
    st = { q: "", c: "", p: "", sort: st.sort }; if (q) q.value = ""; apply();
  });
  if ("IntersectionObserver" in window) {
    new IntersectionObserver(function (es) {
      if (es[0].isIntersecting && !more.hidden) { shown += PAGE; apply(true) }
    }, { rootMargin: "500px 0px" }).observe(more);
  }

  document.addEventListener("click", function (e) {
    var t = e.target.closest && e.target.closest("button.tag");
    if (t) { st.q = "#" + t.dataset.tag; if (q) q.value = st.q; apply(); document.getElementById("bar").scrollIntoView({ behavior: "smooth" }); return; }
    var c = e.target.closest && e.target.closest(".rc");
    if (c && !e.target.closest("a,button") && !getSelection().toString()) {
      if (e.metaKey || e.ctrlKey) window.open(c.dataset.href, "_blank");
      else location.href = c.dataset.href;
    }
  });

  var qs = new URLSearchParams(location.search);
  st.q = (qs.get("q") || "").trim(); if (q) q.value = st.q;
  st.c = qs.get("c") || ""; st.p = qs.get("p") || "";
  st.sort = ["new", "old", "az"].indexOf(qs.get("s")) >= 0 ? qs.get("s") : "new";
  sortSel.value = st.sort;
  apply();

  if (location.hash.length > 1) {
    var el = document.getElementById(decodeURIComponent(location.hash.slice(1)));
    if (el && el.classList.contains("rc")) {
      el.hidden = false; el.classList.add("hit");
      el.scrollIntoView({ block: "center" });
    }
  }
})();
</script>
</body>
</html>
`

const styleCSS = `:root {
  --bg: #0a0a0c;
  --bg-2: #101014;
  --card: #111115;
  --card-2: #15151a;
  --hover: #17171c;
  --line: #1f1f26;
  --line-2: #2b2b33;
  --text: #ededf0;
  --text-2: #a8a8b3;
  --muted: #72727d;
  --accent: #e0805f;
  --f-apps: #f5b544;
  --f-repos: #34d399;
  --f-lang-updates: #60a5fa;
  --f-ai-news: #a78bfa;
  --sev-low: #60a5fa;
  --sev-medium: #f59e0b;
  --sev-high: #f87171;
  --sev-critical: #ef4444;
  --glass: rgba(10, 10, 12, .8);
  --grid-dot: rgba(255, 255, 255, .055);
  --sans: "Inter", ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
  --mono: "JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  --gut: 20px;
  color-scheme: dark;
}
:root[data-theme="light"] {
  --bg: #fbfbfa;
  --bg-2: #f3f3f1;
  --card: #ffffff;
  --card-2: #fafaf9;
  --hover: #f6f6f4;
  --line: #e7e7e3;
  --line-2: #d9d9d4;
  --text: #121214;
  --text-2: #4a4a52;
  --muted: #7d7d86;
  --accent: #c4613d;
  --f-apps: #b7791f;
  --f-repos: #059669;
  --f-lang-updates: #2563eb;
  --f-ai-news: #7c3aed;
  --sev-low: #2563eb;
  --sev-medium: #b45309;
  --sev-high: #dc2626;
  --sev-critical: #b91c1c;
  --glass: rgba(251, 251, 250, .85);
  --grid-dot: rgba(0, 0, 0, .06);
  color-scheme: light;
}

*, *::before, *::after { box-sizing: border-box; }
html { -webkit-text-size-adjust: 100%; scroll-padding-top: 130px; }
body {
  margin: 0; min-height: 100vh; overflow-x: clip; background: var(--bg); color: var(--text);
  font: 15px/1.55 var(--sans); font-feature-settings: "cv11", "ss01";
  -webkit-font-smoothing: antialiased; -moz-osx-font-smoothing: grayscale;
}
a { color: inherit; text-decoration: none; }
button, select { font: inherit; color: inherit; }
:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; border-radius: 6px; }
[hidden] { display: none !important; }
.vh { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }

.f-apps { --fc: var(--f-apps); }
.f-repos { --fc: var(--f-repos); }
.f-lang-updates { --fc: var(--f-lang-updates); }
.f-ai-news { --fc: var(--f-ai-news); }

/* top bar */
.top {
  position: sticky; top: 0; z-index: 30; background: var(--glass);
  backdrop-filter: saturate(180%) blur(14px); -webkit-backdrop-filter: saturate(180%) blur(14px);
  border-bottom: 1px solid var(--line);
}
.top-in { max-width: 1180px; margin: 0 auto; height: 56px; padding: 0 20px; display: flex; align-items: center; gap: 8px; }
.brand { display: flex; align-items: center; gap: 8px; white-space: nowrap; flex: none; font: 600 15px/1 var(--mono); letter-spacing: -.02em; margin-right: 18px; }
.brand em { font: 500 11px/1 var(--mono); font-style: normal; color: var(--muted); padding: 4px 7px; border: 1px solid var(--line-2); border-radius: 6px; letter-spacing: .02em; }
.tnav { display: flex; gap: 2px; margin-right: auto; overflow-x: auto; scrollbar-width: none; }
.tnav a { display: inline-flex; align-items: center; gap: 7px; height: 32px; padding: 0 11px; border-radius: 8px; font-size: 13.5px; font-weight: 500; color: var(--text-2); white-space: nowrap; transition: background .15s, color .15s; }
.tnav a i { width: 7px; height: 7px; border-radius: 2px; background: var(--fc); }
.tnav a:hover { background: var(--hover); color: var(--text); }
.tnav a.on { background: var(--bg-2); color: var(--text); box-shadow: inset 0 0 0 1px var(--line-2); }
.search {
  display: flex; align-items: center; gap: 8px; height: 34px; width: 220px; padding: 0 12px;
  background: var(--bg-2); border: 1px solid var(--line); border-radius: 9px; color: var(--muted);
}
.search:focus-within { border-color: var(--line-2); }
.search input { flex: 1; min-width: 0; border: 0; outline: 0; background: transparent; color: var(--text); font: inherit; font-size: 13.5px; }
.ib {
  width: 34px; height: 34px; display: grid; place-items: center; border-radius: 9px; flex: none;
  border: 0; background: transparent; color: var(--text-2); cursor: pointer; transition: background .15s, color .15s;
}
.ib:hover { background: var(--hover); color: var(--text); }
:root[data-theme="light"] .i-sun, :root:not([data-theme="light"]) .i-moon { display: none; }

.wrap { max-width: 1180px; margin: 0 auto; padding: 0 var(--gut); }

/* hero */
.hero { position: relative; padding: 56px 0 30px; }
.hero::before {
  content: ""; position: absolute; inset: 0 calc(-1 * var(--gut)); pointer-events: none;
  background-image: radial-gradient(var(--grid-dot) 1px, transparent 1px); background-size: 22px 22px;
  -webkit-mask-image: linear-gradient(to bottom, #000 40%, transparent);
  mask-image: linear-gradient(to bottom, #000 40%, transparent);
}
.hero::after { content: ""; position: absolute; inset: 0 calc(-1 * var(--gut)); pointer-events: none; background: radial-gradient(55% 60% at 15% 0%, color-mix(in srgb, var(--accent) 9%, transparent), transparent 70%); }
.hero > * { position: relative; z-index: 1; }
.eyebrow { display: inline-flex; align-items: center; gap: 8px; margin: 0 0 18px; padding: 5px 11px 5px 9px; border: 1px solid var(--line-2); border-radius: 999px; font: 500 12px/1 var(--mono); color: var(--text-2); background: var(--bg-2); }
.pulse { width: 7px; height: 7px; border-radius: 50%; background: var(--f-repos); box-shadow: 0 0 0 0 color-mix(in srgb, var(--f-repos) 60%, transparent); animation: pulse 2.4s infinite; }
@keyframes pulse { 70% { box-shadow: 0 0 0 7px transparent; } 100% { box-shadow: 0 0 0 0 transparent; } }
.hero h1 { margin: 0; font-size: clamp(34px, 5.2vw, 56px); line-height: 1.04; font-weight: 700; letter-spacing: -.035em; text-wrap: balance; }
.hero h1 span { color: var(--muted); }
.hero-p { margin: 16px 0 0; max-width: 640px; color: var(--text-2); font-size: 17px; line-height: 1.6; }
.bigsearch {
  display: flex; align-items: center; gap: 12px; height: 56px; max-width: 720px; margin-top: 28px; padding: 0 14px 0 18px;
  background: var(--card); border: 1px solid var(--line-2); border-radius: 14px; color: var(--muted);
  box-shadow: 0 1px 0 var(--line), 0 12px 32px -18px rgba(0, 0, 0, .5); transition: border-color .15s, box-shadow .15s;
}
.bigsearch:focus-within { border-color: color-mix(in srgb, var(--accent) 60%, var(--line-2)); box-shadow: 0 0 0 4px color-mix(in srgb, var(--accent) 14%, transparent); }
.bigsearch input { flex: 1; min-width: 0; border: 0; outline: 0; background: transparent; color: var(--text); font: inherit; font-size: 16.5px; }
.bigsearch input::-webkit-search-cancel-button { display: none; }
.bigsearch kbd { font: 12px/1 var(--mono); padding: 4px 7px; border: 1px solid var(--line-2); border-radius: 6px; color: var(--muted); }
.kpis { display: flex; flex-wrap: wrap; gap: 10px 36px; margin: 26px 0 0; }
.kpis div { min-width: 0; }
.kpis dt { font: 500 11px/1 var(--mono); letter-spacing: .07em; text-transform: uppercase; color: var(--muted); }
.kpis dd { margin: 7px 0 0; font: 600 24px/1 var(--mono); letter-spacing: -.02em; }
.kpis dd.sm { font: 500 14px/24px var(--sans); color: var(--text-2); }

.hero.sm { padding: 30px 0 22px; }
.hero.sm h1 { display: flex; align-items: center; gap: 12px; font-size: clamp(28px, 4vw, 40px); }
.hero.sm h1 i { width: 12px; height: 12px; border-radius: 3px; background: var(--fc, var(--accent)); flex: none; }
.hero.sm .bigsearch { height: 50px; margin-top: 20px; }
.hero .crumb { margin: 0 0 14px; padding: 0; border: 0; }

/* category tiles */
.cats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; margin: 8px 0 34px; }
.cat-t {
  position: relative; display: flex; flex-direction: column; gap: 6px; padding: 16px 16px 14px; min-height: 150px;
  border: 1px solid var(--line); border-radius: 16px; background: var(--card); overflow: hidden;
  transition: border-color .15s, transform .15s, background .15s;
}
.cat-t::after { content: ""; position: absolute; left: 0; right: 0; top: 0; height: 2px; background: var(--fc); opacity: .85; }
.cat-t:hover { border-color: var(--line-2); background: var(--card-2); transform: translateY(-1px); }
.ct-top { display: flex; align-items: center; justify-content: space-between; }
.ct-top i { width: 10px; height: 10px; border-radius: 3px; background: var(--fc); }
.ct-n { font: 600 22px/1 var(--mono); color: var(--fc); }
.cat-t b { margin-top: 6px; font-size: 16px; letter-spacing: -.01em; }
.ct-d { color: var(--muted); font-size: 13.5px; line-height: 1.45; }
.ct-a { margin-top: auto; padding-top: 8px; font: 500 12px/1 var(--mono); color: var(--text-2); }
.cat-t:hover .ct-a { color: var(--fc); }

/* filter bar */
.bar {
  position: sticky; top: 56px; z-index: 20; display: flex; flex-wrap: wrap; align-items: center; gap: 10px;
  margin: 0 calc(-1 * var(--gut)); padding: 10px var(--gut); background: var(--glass); border-bottom: 1px solid var(--line);
  backdrop-filter: saturate(180%) blur(14px); -webkit-backdrop-filter: saturate(180%) blur(14px);
}
.segs, .plats { display: flex; gap: 4px; padding: 3px; border: 1px solid var(--line); border-radius: 11px; background: var(--bg-2); overflow-x: auto; scrollbar-width: none; max-width: 100%; }
.seg, .pl {
  flex: none; display: inline-flex; align-items: center; gap: 7px; height: 30px; padding: 0 11px; border: 0; border-radius: 8px;
  background: transparent; font-size: 13.5px; font-weight: 500; color: var(--text-2); cursor: pointer; transition: background .15s, color .15s;
}
.seg i { width: 7px; height: 7px; border-radius: 2px; background: var(--fc); }
.seg span { font: 500 11.5px/1 var(--mono); color: var(--muted); }
.seg:hover, .pl:hover { color: var(--text); }
.seg.on, .pl.on { background: var(--card); color: var(--text); box-shadow: 0 1px 2px rgba(0, 0, 0, .25), inset 0 0 0 1px var(--line-2); }
.bar-r { display: flex; align-items: center; gap: 12px; margin-left: auto; }
.cnt { font: 500 12.5px/1 var(--mono); color: var(--muted); white-space: nowrap; }
.sort select {
  height: 34px; padding: 0 30px 0 12px; border: 1px solid var(--line); border-radius: 9px; background: var(--bg-2); color: var(--text-2);
  font-size: 13.5px; cursor: pointer; -webkit-appearance: none; appearance: none;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 16 16'%3E%3Cpath d='m4.5 6.5 3.5 3.5 3.5-3.5' fill='none' stroke='%2372727d' stroke-width='1.5' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E");
  background-repeat: no-repeat; background-position: right 9px center; background-size: 14px;
}

/* record cards */
.grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; padding: 18px 0 8px; }
.rc {
  position: relative; display: flex; flex-direction: column; min-width: 0; padding: 16px 16px 13px;
  border: 1px solid var(--line); border-radius: 16px; background: var(--card); cursor: pointer;
  transition: border-color .15s, background .15s, transform .15s; animation: in .3s ease both;
}
.rc::before { content: ""; position: absolute; left: 16px; top: -1px; width: 28px; height: 2px; border-radius: 0 0 2px 2px; background: var(--fc); }
.rc:hover { border-color: var(--line-2); background: var(--card-2); }
.rc.hit { border-color: var(--accent); }
@keyframes in { from { opacity: 0; transform: translateY(4px); } }
.rc-h { display: flex; align-items: center; gap: 8px; min-width: 0; font-size: 12.5px; color: var(--muted); }
.cat { flex: none; display: inline-flex; align-items: center; gap: 6px; font: 500 11px/1 var(--mono); letter-spacing: .04em; text-transform: uppercase; color: var(--fc); }
.cat i { width: 6px; height: 6px; border-radius: 2px; background: var(--fc); }
.who { display: inline-flex; align-items: center; gap: 6px; min-width: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; color: var(--text-2); font-weight: 500; }
.who img { width: 16px; height: 16px; border-radius: 4px; flex: none; background: var(--bg-2); }
.when { margin-left: auto; flex: none; font: 400 12px/1 var(--mono); }
.rc-t { margin: 12px 0 0; font-size: 16.5px; line-height: 1.32; font-weight: 600; letter-spacing: -.015em; }
.rc-t a:hover { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
.rc-s {
  margin: 7px 0 0; color: var(--text-2); font-size: 14px; line-height: 1.55;
  display: -webkit-box; -webkit-line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden;
}
.rc-c { display: flex; flex-wrap: wrap; gap: 5px; margin-top: 12px; }
.ch {
  display: inline-flex; align-items: center; height: 22px; padding: 0 8px; border-radius: 6px;
  font-size: 12px; font-weight: 500; color: var(--text-2); background: var(--bg-2); border: 1px solid var(--line);
  white-space: nowrap; max-width: 100%; overflow: hidden; text-overflow: ellipsis;
}
.ch.mono { font: 500 11.5px/1 var(--mono); }
.ch.plat { color: var(--text); }
.ch.sev-low, .ch.lv-low { color: var(--sev-low); border-color: color-mix(in srgb, var(--sev-low) 35%, transparent); }
.ch.sev-medium, .ch.lv-medium { color: var(--sev-medium); border-color: color-mix(in srgb, var(--sev-medium) 35%, transparent); }
.ch.sev-high, .ch.lv-high { color: var(--sev-high); border-color: color-mix(in srgb, var(--sev-high) 40%, transparent); }
.ch.sev-critical { color: #fff; background: var(--sev-critical); border-color: var(--sev-critical); }
.ch.lv-none { color: var(--muted); }
.rc-f { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 10px; margin-top: auto; padding-top: 13px; font-size: 12px; color: var(--muted); }
.rc-c + .rc-f { padding-top: 12px; }
.nsrc { display: inline-flex; align-items: center; gap: 5px; font: 500 11.5px/1.6 var(--mono); color: var(--text-2); }
.tag { border: 0; background: transparent; padding: 0; cursor: pointer; color: var(--muted); font: 400 12px/1.6 var(--mono); }
.tag:hover { color: var(--accent); }
.host { margin-left: auto; font: 400 11.5px/1.6 var(--mono); color: var(--muted); }
.host:hover { color: var(--accent); }

.empty { padding: 48px 0; text-align: center; color: var(--muted); margin: 0; }
.link { border: 0; background: none; padding: 0; color: var(--accent); cursor: pointer; text-decoration: underline; text-underline-offset: 3px; }
.more { display: flex; justify-content: center; padding: 18px 0 8px; }
.morebtn { height: 38px; padding: 0 18px; border: 1px solid var(--line-2); border-radius: 10px; background: var(--card); color: var(--text-2); cursor: pointer; font-size: 14px; font-weight: 500; }
.morebtn:hover { color: var(--text); border-color: var(--muted); }
.end { padding: 18px 0 8px; text-align: center; color: var(--muted); font-size: 13px; }
.end p { margin: 4px 0; }
.years a { margin-left: 8px; color: var(--text-2); text-decoration: underline; text-underline-offset: 3px; }

.tagsec { margin: 30px 0 10px; padding-top: 24px; border-top: 1px solid var(--line); }
.tagsec h2, .pbox h3 { margin: 0 0 12px; font: 500 11.5px/1 var(--mono); letter-spacing: .07em; text-transform: uppercase; color: var(--muted); }
.tagcloud { display: flex; flex-wrap: wrap; gap: 6px; }
.tagcloud .tag { padding: 4px 10px; border: 1px solid var(--line-2); border-radius: 999px; font-size: 12.5px; color: var(--text-2); background: var(--card); }
.tagcloud .tag:hover { border-color: var(--accent); }
.tagcloud .tag span { margin-left: 6px; color: var(--muted); }

/* footer */
.foot { margin-top: 48px; border-top: 1px solid var(--line); background: var(--bg-2); }
.foot-in { max-width: 1180px; margin: 0 auto; padding: 28px 20px 8px; display: grid; grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr); gap: 32px; }
.fcol b { display: block; margin-bottom: 8px; font-size: 14px; }
.fcol p { margin: 0; color: var(--muted); font-size: 13.5px; max-width: 520px; }
.subs { list-style: none; margin: 0; padding: 0; }
.subs a { display: flex; justify-content: space-between; gap: 8px; padding: 5px 0; font-size: 13.5px; color: var(--text-2); }
.subs a:hover { color: var(--text); }
.subs code { font: 11.5px/1.6 var(--mono); color: var(--muted); }
.built { max-width: 1180px; margin: 0 auto; padding: 8px 20px 28px; font: 11.5px/1 var(--mono); color: var(--muted); }

/* detail page */
.crumb { display: flex; align-items: center; gap: 8px; padding: 18px 0 0; font-size: 13.5px; color: var(--muted); }
.crumb a { display: inline-flex; align-items: center; gap: 6px; color: var(--text-2); }
.crumb a:hover { color: var(--text); }
.crumb .back { font-weight: 600; color: var(--text); }
.crumb .cf i { width: 7px; height: 7px; border-radius: 2px; background: var(--fc); }
.dossier { display: grid; grid-template-columns: minmax(0, 1fr) 330px; gap: 40px; align-items: start; padding-top: 18px; }
.detail { min-width: 0; }
.d-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 14px; font-size: 13px; color: var(--muted); }
.dt { margin: 14px 0 0; font-size: clamp(26px, 3.4vw, 36px); line-height: 1.15; font-weight: 700; letter-spacing: -.03em; text-wrap: balance; }
.lead { margin: 14px 0 0; color: var(--text-2); font-size: 17px; line-height: 1.65; }
.lead p { margin: 0 0 8px; }
.lead p:last-child { margin-bottom: 0; }
.dpanel { position: sticky; top: 76px; display: flex; flex-direction: column; gap: 14px; }
.pbox { border: 1px solid var(--line); border-radius: 16px; padding: 16px; background: var(--card); }
.kv { margin: 0; }
.kv div { display: grid; grid-template-columns: 96px minmax(0, 1fr); gap: 10px; padding: 8px 0; border-top: 1px solid var(--line); }
.kv div:first-child { border-top: 0; padding-top: 0; }
.kv dt { font: 500 11px/1.6 var(--mono); letter-spacing: .05em; text-transform: uppercase; color: var(--muted); }
.kv dd { margin: 0; font-size: 13.5px; font-weight: 500; overflow-wrap: anywhere; }
.kv dd.mono { font: 500 12.5px/1.5 var(--mono); }
.kv a { text-decoration: underline; text-decoration-color: var(--line-2); text-underline-offset: 3px; }
.kv a:hover { color: var(--accent); }
.lang { display: inline-flex; align-items: center; gap: 6px; }
.lang i { width: 9px; height: 9px; border-radius: 50%; }
.lv { display: inline-block; font-size: 12.5px; padding: 2px 8px; border-radius: 999px; background: var(--bg-2); border: 1px solid var(--line-2); }
.lv-none { color: var(--muted); }
.lv-low { color: var(--sev-low); border-color: color-mix(in srgb, var(--sev-low) 40%, transparent); }
.lv-medium { color: var(--sev-medium); border-color: color-mix(in srgb, var(--sev-medium) 40%, transparent); }
.lv-high { color: var(--sev-high); border-color: color-mix(in srgb, var(--sev-high) 45%, transparent); }
.sec h2 .lv { margin-left: 6px; text-transform: none; letter-spacing: 0; font-family: var(--sans); vertical-align: 1px; }
.card {
  display: block; margin-top: 20px; border: 1px solid var(--line-2); border-radius: 14px; overflow: hidden;
  background: var(--bg-2); aspect-ratio: 2 / 1; transition: border-color .15s;
}
.card:hover { border-color: var(--muted); }
.card img { display: block; width: 100%; height: 100%; object-fit: cover; }
:root:not([data-theme="light"]) .card img { filter: brightness(.85); }
.sec { margin-top: 30px; }
.sec h2 { margin: 0 0 12px; font: 500 11.5px/1 var(--mono); letter-spacing: .07em; text-transform: uppercase; color: var(--muted); display: flex; align-items: center; gap: 10px; }
.sec h2::after { content: ""; flex: 1; height: 1px; background: var(--line); }
.sec p, .md li { color: var(--text); font-size: 15.5px; line-height: 1.7; }
.sec p { margin: 0 0 10px; }
.pts { margin: 0; padding: 0; list-style: none; }
.pts li { position: relative; padding: 0 0 9px 20px; font-size: 15.5px; line-height: 1.6; }
.pts li::before { content: ""; position: absolute; left: 3px; top: .62em; width: 6px; height: 6px; border-radius: 2px; background: var(--fc); }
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
.cb-h { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 5px 6px 5px 14px; border-bottom: 1px solid var(--line); font: 500 12px/1.4 var(--mono); color: var(--muted); }
.detail pre { margin: 0 0 12px; padding: 12px 14px; overflow-x: auto; font: 13px/1.6 var(--mono); color: var(--text); background: var(--bg-2); border: 1px solid var(--line); border-radius: 12px; }
.cb pre { margin: 0; border: 0; border-radius: 0; }
.detail pre code { font: inherit; padding: 0; border: 0; background: none; white-space: pre; }
.copy { flex: none; height: 26px; padding: 0 10px; border-radius: 7px; cursor: pointer; border: 1px solid var(--line-2); background: var(--bg); color: var(--text-2); font: 500 11.5px/1 var(--mono); }
.copy:hover { color: var(--text); border-color: var(--muted); }
.copy.ok { color: var(--f-repos); border-color: var(--f-repos); }
.srcs { list-style: none; margin: 0; padding: 0; }
.srcs li + li { border-top: 1px solid var(--line); }
.srcs a { display: flex; align-items: center; gap: 10px; padding: 9px 0; font-size: 13.5px; }
.srcs a:hover .st { color: var(--accent); }
.srcs img { width: 16px; height: 16px; border-radius: 3px; flex: none; }
.srcs .st { flex: 1; min-width: 0; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.srcs .sh { font: 11.5px/1 var(--mono); color: var(--muted); flex: none; max-width: 45%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.dtags { display: flex; flex-wrap: wrap; gap: 4px 12px; padding: 0 4px; }
.dtags .tag { font-size: 12.5px; }
.pn { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; padding: 34px 0 10px; margin-top: 34px; border-top: 1px solid var(--line); }
.pn-a { display: block; padding: 13px 15px; border: 1px solid var(--line); border-radius: 14px; min-width: 0; background: var(--card); transition: border-color .15s; }
.pn-a:hover { border-color: var(--line-2); }
.pn-a span { display: block; font: 500 11.5px/1 var(--mono); color: var(--muted); margin-bottom: 6px; }
.pn-a b { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; font-size: 14px; font-weight: 600; line-height: 1.4; }
.pn-a.nx { text-align: right; grid-column: 2; }

.totop {
  position: fixed; right: 20px; bottom: 20px; z-index: 40; width: 44px; height: 44px; border-radius: 50%;
  display: grid; place-items: center; cursor: pointer; border: 1px solid var(--line-2);
  background: var(--glass); backdrop-filter: blur(12px); -webkit-backdrop-filter: blur(12px); color: var(--text);
  box-shadow: 0 6px 24px rgba(0, 0, 0, .25);
}

@media (max-width: 1080px) {
  .grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .cats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .tnav { display: none; }
  .brand { margin-right: auto; }
  .dossier { grid-template-columns: minmax(0, 1fr) 290px; gap: 28px; }
}
@media (max-width: 820px) {
  .dossier { grid-template-columns: minmax(0, 1fr); }
  .dpanel { position: static; }
  .foot-in { grid-template-columns: minmax(0, 1fr); gap: 20px; }
}
@media (max-width: 640px) {
  :root { --gut: 14px; }
  .top-in { padding: 0 14px; }
  .bar { padding: 8px var(--gut); gap: 8px; }
  .bar-r { width: 100%; justify-content: space-between; }
  .grid { grid-template-columns: minmax(0, 1fr); gap: 10px; padding-top: 12px; }
  .cats { gap: 8px; margin-bottom: 24px; }
  .cat-t { min-height: 0; padding: 13px; }
  .ct-d { display: none; }
  .hero { padding: 34px 0 22px; }
  .hero-p { font-size: 15.5px; }
  .bigsearch { height: 50px; margin-top: 20px; }
  .bigsearch kbd { display: none; }
  .kpis { gap: 12px 24px; }
  .kpis dd { font-size: 20px; }
  .brand em { display: none; }
  .search { width: auto; flex: 1; }
  .host { display: none; }
  .lead { font-size: 15.5px; }
}
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { animation: none !important; transition: none !important; scroll-behavior: auto !important; }
}
`
