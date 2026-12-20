package main

const pageTpl = `{{define "card" -}}
{{- $r := .Root -}}{{- with .It -}}
{{- $v := view . -}}
<article class="rc f-{{.Feed}}" id="{{.ID}}" data-feed="{{.Feed}}" data-href="{{$r}}{{istr .}}" data-tags="{{range .Tags}}{{.}} {{end}}" data-plats="{{plats .}}" data-date="{{iso .}}" data-facts="{{facts . $v}}">
  <div class="rc-h">
    <a class="cat" href="{{$r}}{{.Feed}}/">
      <span class="tile"><svg aria-hidden="true"><use href="#icon-{{.Feed}}"/></svg></span>
      {{short .Feed}}
    </a>
    {{- with .Advisory}}{{with .Severity}}<span class="severity sev-{{.}}">{{severity .}}</span>{{end}}{{end}}
    <time class="when" datetime="{{iso .}}" title="{{full .}}">{{clock .}}</time>
  </div>
  <h2 class="rc-t"><a href="{{$r}}{{istr .}}">{{.Title}}</a></h2>
  <p class="rc-s">{{$v.Summary}}</p>
  <div class="rc-f">
    {{- range $i, $t := .Tags}}{{if lt $i 2}}<button type="button" class="tag" data-tag="{{$t}}">#{{$t}}</button>{{end}}{{end}}
    <a class="host" href="{{(index .Links 0).URL}}" rel="noopener" target="_blank" title="{{(index .Links 0).Title}}"><span>{{domain .}}</span><svg aria-hidden="true"><use href="#icon-external"/></svg></a>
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
  <a href="{{$r}}" class="back"><svg viewBox="0 0 16 16" width="15" height="15" aria-hidden="true"><path d="M13 8H3M7.5 3.5 3 8l4.5 4.5" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>Akış</a>
  <span class="sep">/</span><a href="{{$r}}{{.Feed}}/" class="cf f-{{.Feed}}"><i></i>{{$d.FeedTitle}}</a>
</nav>
<div class="dossier f-{{.Feed}}">
<article class="detail" id="{{.ID}}">
  <div class="d-meta"><time datetime="{{iso .}}">{{full .}}</time></div>
  <h1 class="dt">{{.Title}}</h1>
  <div class="lead">{{range lines $v.Summary}}{{with .}}<p>{{.}}</p>{{end}}{{end}}</div>

  {{- if $v.Preview}}
  <a class="card" href="{{(index .Links 0).URL}}" rel="noopener" target="_blank" aria-label="{{.Title}} kaynağı">
    <img src="{{$v.Preview}}" alt="" decoding="async" width="1200" height="600" onerror="this.parentNode.remove()">
  </a>
  {{- end}}

  {{- with .News}}
  {{- with .Points}}<section class="sec"><h2>Özet</h2><ul class="pts">{{range .}}<li>{{.}}</li>{{end}}</ul></section>{{end}}
  {{- with .Why}}<section class="sec"><h2>Neden önemli?</h2>{{range lines .}}{{with .}}<p>{{.}}</p>{{end}}{{end}}</section>{{end}}
  {{- if or $d.ImpactText $d.Impact}}<section class="sec"><h2>Etkisi{{with $d.Impact}} <span class="lv {{$d.ImpactCls}}">{{.}}</span>{{end}}</h2>{{range lines $d.ImpactText}}{{with .}}<p>{{.}}</p>{{end}}{{end}}</section>{{end}}
  {{- end}}

  {{- with .Repo}}
  {{- with .Highlights}}<section class="sec"><h2>Öne çıkanlar</h2><ul class="pts">{{range .}}<li>{{.}}</li>{{end}}</ul></section>{{end}}
  {{- with .Install}}<section class="sec"><h2>Kurulum</h2>{{template "cmds" .}}</section>{{end}}
  {{- with .Compare}}<section class="sec"><h2>Benzerlerinden farkı</h2>{{range lines .}}{{with .}}<p>{{.}}</p>{{end}}{{end}}</section>{{end}}
  {{- end}}

  {{- with .Advisory}}
  {{- with .Highlights}}<section class="sec"><h2>Değişiklikler</h2><ul class="pts">{{range .}}<li>{{.}}</li>{{end}}</ul></section>{{end}}
  {{- with .Upgrade}}<section class="sec"><h2>Yükseltme</h2>{{template "cmds" .}}</section>{{end}}
  {{- end}}

  {{- with $d.Body}}<section class="sec md"><h2>Notlar</h2>{{.}}</section>{{end}}
</article>

<aside class="dpanel">
  {{- if or $v.Lang $v.Stars $d.Facts}}
  <section class="pbox">
    <h3>Teknik bilgiler</h3>
    <dl class="kv">
      {{- if $v.Lang}}<div><dt>Dil</dt><dd><span class="lang"><i style="background:{{$v.LangColor}}"></i>{{$v.Lang}}</span></dd></div>{{end}}
      {{- if $v.Stars}}<div><dt>Yıldız</dt><dd class="mono">{{$v.Stars}}</dd></div>{{end}}
      {{- range $d.Facts}}<div><dt>{{.K}}</dt><dd{{if .Mono}} class="mono"{{end}}>{{if .URL}}<a href="{{.URL}}" rel="noopener" target="_blank">{{.V}}</a>{{else}}{{.V}}{{end}}</dd></div>{{end}}
    </dl>
  </section>
  {{- end}}
  <section class="pbox">
    <h3>Kaynaklar</h3>
    <ul class="srcs">
      {{- range .Links}}
      <li><a href="{{.URL}}" rel="noopener" target="_blank">
        <span>{{.Title}}{{if ne .Title (host .URL)}}<small>{{host .URL}}</small>{{end}}</span>
        <svg aria-hidden="true"><use href="#icon-external"/></svg>
      </a></li>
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
<title>{{.Title}} · Claude Duet</title>
<meta name="description" content="{{.Desc}}">
<meta property="og:site_name" content="Claude Duet">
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
<meta name="theme-color" content="#101113">
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Cpath fill='%23ff895e' d='M2 10 16 2l14 8-14 8zM2 17l4-2.3L16 20.4l10-5.7 4 2.3-14 8zM2 24l4-2.3L16 27.4l10-5.7 4 2.3-14 8z'/%3E%3C/svg%3E">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:opsz,wght@14..32,400;14..32,500;14..32,600;14..32,700&family=JetBrains+Mono:wght@400;500&display=swap">
<link rel="stylesheet" href="{{.Root}}style.css?v={{.CSSv}}">
<link rel="alternate" type="application/rss+xml" title="{{.RSSTitle}}" href="{{.Root}}{{.RSS}}">
<script>try{var t=localStorage.getItem("theme");if(t)document.documentElement.dataset.theme=t}catch(e){}</script>
</head>
<body data-root="{{.Root}}">
<svg class="symbols" width="0" height="0" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
  <symbol id="icon-all" viewBox="0 0 24 24"><rect x="3" y="4" width="18" height="16" rx="3"/><path d="M3 12h5l2 3h4l2-3h5"/></symbol>
  <symbol id="icon-apps" viewBox="0 0 24 24"><rect x="3" y="3" width="7" height="7" rx="1.6"/><rect x="14" y="3" width="7" height="7" rx="1.6"/><rect x="3" y="14" width="7" height="7" rx="1.6"/><rect x="14" y="14" width="7" height="7" rx="1.6"/></symbol>
  <symbol id="icon-repos" viewBox="0 0 24 24"><circle cx="6" cy="5" r="2.5"/><circle cx="6" cy="19" r="2.5"/><circle cx="18" cy="6" r="2.5"/><path d="M6 7.5v9M18 8.5v.5c0 6-12 2-12 7.5"/></symbol>
  <symbol id="icon-lang-updates" viewBox="0 0 24 24"><path d="m3 4.5 0 7a2 2 0 0 0 .6 1.4l7.8 7.8a2 2 0 0 0 2.8 0l6.5-6.5a2 2 0 0 0 0-2.8l-7.8-7.8a2 2 0 0 0-1.4-.6h-7A1.5 1.5 0 0 0 3 4.5Z"/><circle cx="8.25" cy="8.25" r="1.3"/></symbol>
  <symbol id="icon-ai-news" viewBox="0 0 24 24"><path d="M10 4c1.3 6.5 2.5 7.7 9 9-6.5 1.3-7.7 2.5-9 9-1.3-6.5-2.5-7.7-9-9 6.5-1.3 7.7-2.5 9-9ZM19 2v6m-3-3h6"/></symbol>
  <symbol id="icon-external" viewBox="0 0 24 24"><path d="M6 18 18 6M7 6h11v11"/></symbol>
  <symbol id="icon-list" viewBox="0 0 24 24"><path d="M8 5h13M8 12h13M8 19h13M3 5h.5M3 12h.5M3 19h.5"/></symbol>
</svg>
<header class="top">
  <div class="top-in">
    <a class="brand" href="{{or .Root "./"}}">
      <svg viewBox="0 0 32 32" width="31" height="31" aria-hidden="true">
        <path fill="currentColor" d="M2 9 16 1l14 8-14 8z"/>
        <path fill="currentColor" opacity=".8" d="m2 16 4-2.3 10 5.7 10-5.7 4 2.3-14 8z"/>
        <path fill="currentColor" opacity=".55" d="m2 23 4-2.3 10 5.7 10-5.7 4 2.3-14 8z"/>
      </svg>
      Claude Duet
    </a>
    <label class="search">
      <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10.5" cy="10.5" r="7"/><path d="m16 16 5 5"/></svg>
      <input id="q" type="search" placeholder="{{if or .Home .Detail}}Kayıtlarda ara{{else}}Bu kategoride ara{{end}}" autocomplete="off" aria-label="{{if or .Home .Detail}}Kayıtlarda ara{{else}}Bu kategoride ara{{end}}">
      <kbd>/</kbd>
    </label>
    <a class="ib rss" href="{{.Root}}{{.RSS}}" title="{{.RSSTitle}} (RSS)" aria-label="RSS">
      <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M3 2.5a10.5 10.5 0 0 1 10.5 10.5M3 6.5A6.5 6.5 0 0 1 9.5 13" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/><circle cx="3.75" cy="12.25" r="1.25" fill="currentColor"/></svg>
      RSS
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
<div class="layout">
<aside class="sidebar">
  <nav class="segs" aria-label="Kategoriler">
    <h2>Kategoriler</h2>
    <a class="seg{{if .Home}} on{{end}}" data-c="" href="{{or .Root "./"}}"><svg aria-hidden="true"><use href="#icon-all"/></svg>Tümü{{if .Home}}<span class="count">{{len .Items}}</span>{{end}}</a>
    {{- range .Feeds}}
    <a class="seg f-{{.ID}}{{if eq .ID $.Active}} on{{end}}" data-c="{{.ID}}" href="{{$.Root}}{{.ID}}/" aria-label="{{.Title}}"{{if eq .ID $.Active}} aria-current="page"{{end}}>
      <svg aria-hidden="true"><use href="#icon-{{.ID}}"/></svg><span class="long">{{.Title}}</span><span class="short">{{short .ID}}</span>{{if $.Home}}<span class="count">{{index $.Counts .ID}}</span>{{end}}
    </a>
    {{- end}}
  </nav>
  {{- with .TopTags}}
  <section class="tagsec">
    <h2>Popüler etiketler</h2>
    <div class="tagcloud">
      {{- range $i, $tag := .}}{{if lt $i 10}}<button type="button" class="tag" data-tag="{{.Tag}}">#{{.Tag}}</button>{{end}}{{end}}
    </div>
    {{- if gt (len .) 10}}
    <details>
      <summary>Diğer etiketler</summary>
      <div class="tagcloud">{{range slice . 10}}<button type="button" class="tag" data-tag="{{.Tag}}">#{{.Tag}}</button>{{end}}</div>
    </details>
    {{- end}}
  </section>
  {{- end}}
</aside>

<section class="results" data-home="{{.Home}}">
  <div class="bar" id="bar">
    <div class="heading">
      <h1>{{if .Home}}Akış{{else}}{{.Heading}}{{end}}</h1>
      <span id="cnt" aria-live="polite">{{len .Items}} kayıt</span>
    </div>
    <div class="tools">
      {{- if or .Home (eq .Active "apps") (eq .Active "repos")}}
      <label class="choice">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 7h4m4 0h10M3 17h10m4 0h4"/><circle cx="9" cy="7" r="2"/><circle cx="15" cy="17" r="2"/></svg>
        <select id="platform" aria-label="Platform">
          <option value="">Platform</option>
          <option value="macos">macOS</option>
          <option value="windows">Windows</option>
          <option value="linux">Linux</option>
        </select>
      </label>
      {{- end}}
      <label class="choice">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h12M4 12h8M4 18h4M18 10v10m-3-3 3 3 3-3"/></svg>
        <select id="sort" aria-label="Sırala">
          <option value="new">En yeni</option>
          <option value="old">En eski</option>
          <option value="az">A → Z</option>
        </select>
      </label>
      <div class="views" role="group" aria-label="Görünüm">
        <button class="ib" type="button" data-view="list" aria-label="Liste görünümü" title="Liste görünümü" aria-pressed="true"><svg aria-hidden="true"><use href="#icon-list"/></svg></button>
        <button class="ib" type="button" data-view="grid" aria-label="Kart görünümü" title="Kart görünümü" aria-pressed="false"><svg aria-hidden="true"><use href="#icon-apps"/></svg></button>
      </div>
    </div>
  </div>
<div class="grid list" id="tl">
  {{- range .Items}}{{template "card" (pv . $.Root)}}{{else}}
  <p class="empty">Henüz kayıt yok.</p>
  {{- end}}
</div>
<p class="empty" id="nohit" hidden>Kayıt bulunamadı. <button type="button" class="link" id="clear">Filtreleri temizle</button></p>
<div id="more" class="more" hidden><button type="button" class="morebtn" id="morebtn">Daha fazla göster</button></div>
<div class="end" id="end">
  {{- with .More}}<p>{{.}}</p>{{end}}
  {{- with .Years}}<p class="years">Arşiv {{range .}}<a href="{{.}}/">{{.}}</a>{{end}}</p>{{end}}
</div>

</section>
</div>
{{- end}}
</main>

<footer class="foot">
  <a href="{{.Root}}feed.xml">RSS</a>
  {{- range .Feeds}}<a href="{{$.Root}}{{.ID}}/feed.xml" aria-label="{{.Title}} RSS">{{.Title}}</a>{{end}}
  <a href="{{.Root}}api/items.json">JSON</a>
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
  [].forEach.call(document.querySelectorAll("time.when"), function (t) {
    var a = ago(new Date(t.getAttribute("datetime")));
    if (a) t.textContent = a;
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
  var segs = document.querySelector(".results").dataset.home === "true" ? [].slice.call(document.querySelectorAll(".seg")) : [];
  var platform = document.getElementById("platform");
  var views = document.querySelectorAll("[data-view]");
  function setView(view) {
    grid.classList.toggle("list", view === "list");
    views.forEach(function (b) { b.setAttribute("aria-pressed", b.dataset.view === view) });
  }
  views.forEach(function (b) {
    b.addEventListener("click", function () { setView(b.dataset.view); sync() });
  });
  function lower(text) { return text.toLocaleLowerCase("tr").replace(/ı/g, "i") }
  cards.forEach(function (c) {
    c._t = lower(c.textContent + " " + c.dataset.tags + " " + c.dataset.facts);
    c._title = c.querySelector(".rc-t").textContent.trim();
    c._d = c.dataset.date;
  });

  function matches(c) {
    if (st.c && c.dataset.feed !== st.c) return false;
    if (st.p && (" " + c.dataset.plats + " ").indexOf(" " + st.p + " ") < 0) return false;
    if (!st.q) return true;
    return lower(st.q).split(/\s+/).every(function (w) {
      if (w[0] === "#" && w.length > 1) return lower(c.dataset.tags).split(" ").includes(w.slice(1));
      return c._t.includes(w);
    });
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
    if (!grid.classList.contains("list")) p.set("view", "grid");
    var s = p.toString();
    history.replaceState(null, "", location.pathname + (s ? "?" + s : "") + location.hash);
  }
  function apply(keep) {
    if (!keep) shown = PAGE;
    if (platform) {
      platform.parentElement.hidden = !!st.c && st.c !== "apps" && st.c !== "repos";
      if (platform.parentElement.hidden) st.p = "";
      platform.value = st.p;
      platform.classList.toggle("on", !!st.p);
    }
    var hit = order(cards.filter(matches));
    var miss = cards.filter(function (c) { return hit.indexOf(c) < 0 });
    hit.concat(miss).forEach(function (c) { grid.appendChild(c) });
    hit.forEach(function (c, i) { c.hidden = i >= shown });
    miss.forEach(function (c) { c.hidden = true });
    var filtered = st.q || st.c || st.p;
    cnt.textContent = hit.length + " kayıt";
    nohit.hidden = hit.length > 0 || !cards.length;
    more.hidden = hit.length <= shown;
    end.hidden = hit.length > shown || !!filtered;
    segs.forEach(function (b) {
      b.classList.toggle("on", b.dataset.c === st.c);
      if (b.dataset.c === st.c) b.setAttribute("aria-current", "true");
      else b.removeAttribute("aria-current");
    });
    document.querySelectorAll(".tagcloud .tag").forEach(function (b) {
      b.setAttribute("aria-pressed", st.q === "#" + b.dataset.tag);
    });
    sync();
  }

  function refresh() {
    apply();
    window.scrollTo(0, 0);
  }
  q.addEventListener("input", function () { st.q = q.value.trim(); refresh() });
  q.addEventListener("keydown", function (e) { if (e.key === "Escape") { q.value = ""; st.q = ""; refresh(); q.blur(); } });
  segs.forEach(function (b) {
    b.addEventListener("click", function (e) {
      if (e.metaKey || e.ctrlKey || e.altKey || e.shiftKey) return;
      e.preventDefault();
      st.c = b.dataset.c;
      refresh();
    });
  });
  if (platform) platform.addEventListener("change", function () { st.p = platform.value; apply() });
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
    if (t) {
      var tag = "#" + t.dataset.tag;
      q.value = st.q = st.q === tag ? "" : tag;
      refresh();
      return;
    }
    var c = e.target.closest && e.target.closest(".rc");
    if (c && !e.target.closest("a,button") && !getSelection().toString()) {
      if (e.metaKey || e.ctrlKey) window.open(c.dataset.href, "_blank");
      else location.href = c.dataset.href;
    }
  });

  var qs = new URLSearchParams(location.search);
  if (qs.get("view") === "grid") setView("grid");
  st.q = (qs.get("q") || "").trim(); if (q) q.value = st.q;
  if (segs.some(function (b) { return b.dataset.c === qs.get("c") })) st.c = qs.get("c");
  if (platform && ["macos", "windows", "linux"].includes(qs.get("p"))) st.p = qs.get("p");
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
  --bg: #101113;
  --bg-2: #1b1c20;
  --card: #18191d;
  --hover: #212227;
  --line: #292a30;
  --line-2: #36373e;
  --text: #f4f4f5;
  --text-2: #b0b1bb;
  --muted: #9596a2;
  --accent: #ff926c;
  --f-apps: #ffb15e;
  --f-repos: #54d6a5;
  --f-lang-updates: #79b3ff;
  --f-ai-news: #bc9cff;
  --sev-low: #74b4ff;
  --sev-medium: #f7b854;
  --sev-high: #ff8b84;
  --sev-critical: #ff756c;
  --sans: "Inter", ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
  --mono: "JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  --gut: 32px;
  --sidebar: 224px;
  --gap: 48px;
  --top: 74px;
  color-scheme: dark;
}
:root[data-theme="light"] {
  --bg: #f8f8f9;
  --bg-2: #f1f2f4;
  --card: #fff;
  --hover: #ededf0;
  --line: #e2e2e7;
  --line-2: #d5d5dc;
  --text: #18191d;
  --text-2: #51525c;
  --muted: #696a75;
  --accent: #b5431e;
  --f-apps: #ac570d;
  --f-repos: #087454;
  --f-lang-updates: #235eb9;
  --f-ai-news: #733ace;
  --sev-low: #2563eb;
  --sev-medium: #a55507;
  --sev-high: #c82727;
  --sev-critical: #b91c1c;
  color-scheme: light;
}
*, *::before, *::after { box-sizing: border-box; }
html { -webkit-text-size-adjust: 100%; scroll-padding-top: calc(var(--top) + 16px); }
body {
  margin: 0; min-height: 100vh; background: var(--bg); color: var(--text);
  font: 15px/1.55 var(--sans); -webkit-font-smoothing: antialiased; -moz-osx-font-smoothing: grayscale;
}
a { color: inherit; text-decoration: none; }
button, select { font: inherit; color: inherit; cursor: pointer; }
:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; border-radius: 6px; }
[hidden] { display: none !important; }
.symbols { position: absolute; width: 0; height: 0; }
svg { flex: none; }
svg:where(:not([width])) { width: 18px; height: 18px; fill: none; stroke: currentColor; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; }
.f-apps { --fc: var(--f-apps); }
.f-repos { --fc: var(--f-repos); }
.f-lang-updates { --fc: var(--f-lang-updates); }
.f-ai-news { --fc: var(--f-ai-news); }

/* Header */
.top-in, .wrap, .foot { width: min(1220px, 100% - 2 * var(--gut)); margin-inline: auto; }
.top { background: var(--bg); position: sticky; top: 0; z-index: 10; border-bottom: 1px solid var(--line); }
.top-in { display: flex; gap: 12px; align-items: center; min-height: var(--top); }
.brand {
  display: flex; align-items: center; gap: 10px; flex: none; font-size: 21px; font-weight: 700; letter-spacing: -.045em;
  width: calc(var(--sidebar) + var(--gap) - 12px); white-space: nowrap;
}
.brand svg { color: #ff8556; }
.search {
  flex: 1; max-width: 480px; display: flex; align-items: center; gap: 10px; height: 40px; padding: 0 11px 0 14px;
  color: var(--muted); background: var(--card); border: 1px solid var(--line-2); border-radius: 10px;
}
.search:focus-within { border-color: var(--accent); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 12%, transparent); }
.search input { flex: 1; min-width: 0; padding: 0; border: 0; outline: 0; background: transparent; color: var(--text); font: 14px/1.5 var(--sans); }
.search input::placeholder { color: var(--muted); opacity: 1; }
.search kbd { font: 12px/20px var(--mono); width: 21px; text-align: center; border-radius: 5px; border: 1px solid var(--line-2); }
.ib { display: inline-flex; align-items: center; justify-content: center; gap: 7px; color: var(--text-2); background: transparent; border: 0; border-radius: 8px; width: 36px; height: 36px; padding: 0; }
.ib:hover, .seg:hover { background: var(--hover); color: var(--text); }
.rss { margin-left: auto; width: auto; padding: 0 10px; font-size: 13px; font-weight: 500; }
#theme { border: 1px solid var(--line-2); color: var(--text); }
#theme svg { width: 18px; height: 18px; }
:root[data-theme="light"] .i-sun, :root:not([data-theme="light"]) .i-moon { display: none; }

/* Navigation */
.layout { display: grid; grid-template-columns: var(--sidebar) minmax(0, 1fr); gap: var(--gap); align-items: start; margin-top: 34px; }
.sidebar { position: sticky; top: calc(var(--top) + 24px); max-height: calc(100dvh - var(--top) - 32px); overflow-y: auto; scrollbar-width: thin; }
.sidebar h2, .pbox h3 { margin: 0 0 13px; font-size: 11.5px; font-weight: 600; line-height: 1.4; letter-spacing: .09em; text-transform: uppercase; color: var(--muted); }
.segs h2 { margin: 9px 12px 16px; }
.seg { display: flex; align-items: center; gap: 11px; min-height: 43px; padding: 0 12px; margin-bottom: 3px; font-size: 14px; font-weight: 500; color: var(--text-2); border-radius: 9px; }
.short { display: none; }
.count { margin-left: auto; font-size: 12px; font-variant-numeric: tabular-nums; font-weight: 400; color: var(--muted); }
.seg.on, .tag[aria-pressed="true"] { color: var(--accent); background: color-mix(in srgb, var(--accent) 11%, transparent); }
.seg.on span { color: inherit; }
.tagsec { margin: 24px 0 0; padding: 25px 10px 12px 12px; border-top: 1px solid var(--line); }
.tagcloud { display: flex; flex-wrap: wrap; gap: 7px 6px; }
.tag { padding: 0; border: 0; color: var(--muted); background: none; font: 400 12.5px/1.6 var(--sans); overflow-wrap: anywhere; }
.tag:hover, summary:hover, .foot a:hover, .host:hover { color: var(--accent); }
.tagcloud .tag { padding: 4px 9px; border-radius: 7px; color: var(--text-2); background: var(--bg-2); font-size: 13px; }
.tagcloud .tag:hover { background: var(--hover); color: var(--text); }
.tagsec summary { cursor: pointer; color: var(--muted); font-size: 12.5px; margin: 14px 0 10px; }
.tagsec summary::marker { font-size: 10px; }

/* Feed controls */
.bar, .heading, .tools, .views { display: flex; align-items: center; }
.bar { flex-wrap: wrap; justify-content: space-between; gap: 14px; margin-bottom: 22px; }
.heading { gap: 13px; align-items: baseline; }
.heading h1 { margin: 0; font-weight: 650; letter-spacing: -.04em; font-size: 28px; line-height: 1.3; }
#cnt { font-size: 13px; color: var(--muted); white-space: nowrap; }
.tools { gap: 10px; }
.choice { display: flex; align-items: center; position: relative; }
.choice svg { position: absolute; left: 11px; width: 16px; height: 16px; color: var(--text-2); pointer-events: none; }
.choice::after { content: ""; position: absolute; right: 13px; top: 14px; width: 6px; height: 6px; border-right: 1.5px solid var(--muted); border-bottom: 1.5px solid var(--muted); transform: rotate(45deg); pointer-events: none; }
.choice select {
  height: 36px; padding: 0 28px 0 34px; color: var(--text-2); border: 1px solid var(--line-2); background: transparent;
  border-radius: 9px; font-size: 13px; font-weight: 500; appearance: none; -webkit-appearance: none;
}
.choice select:hover { background: var(--hover); color: var(--text); }
.choice select.on { border-color: var(--accent); color: var(--accent); }
.views { gap: 2px; border: 1px solid var(--line-2); border-radius: 9px; padding: 3px; }
.views .ib { height: 28px; width: 31px; border-radius: 5px; color: var(--muted); }
.views .ib[aria-pressed="true"] { color: var(--text); background: var(--line-2); }
.views svg { width: 16px; height: 16px; }

/* Records */
.grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
.rc {
  min-width: 0; display: flex; flex-direction: column; padding: 20px 22px 17px; border: 1px solid var(--line);
  background: var(--card); border-radius: 15px; cursor: pointer; transition: border-color .15s, background .15s;
}
.rc:hover { border-color: color-mix(in srgb, var(--muted) 40%, var(--line)); }
.rc.hit { border-color: var(--accent); }
.rc-h, .cat, .rc-f, .host { display: flex; align-items: center; gap: 10px; }
.cat { color: var(--fc); font-size: 13px; font-weight: 600; }
.cat:hover { text-decoration: underline; text-underline-offset: 3px; }
.tile { display: grid; place-items: center; width: 34px; height: 34px; border-radius: 10px; background: color-mix(in srgb, currentColor 12%, transparent); }
.tile svg { width: 19px; height: 19px; }
.when { margin-left: auto; font-size: 12.5px; color: var(--muted); font-variant-numeric: tabular-nums; }
.severity { font-size: 12px; font-weight: 600; }
.sev-low { color: var(--sev-low); }
.sev-medium { color: var(--sev-medium); }
.sev-high { color: var(--sev-high); }
.sev-critical { color: var(--sev-critical); }
.rc-t { margin: 15px 0 0; font-size: 18px; line-height: 1.38; letter-spacing: -.023em; font-weight: 600; overflow-wrap: anywhere; }
.rc-s {
  margin: 8px 0 0; font-size: 14px; color: var(--text-2); line-height: 1.58; overflow-wrap: anywhere;
  display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
}
.rc-f { margin-top: auto; padding-top: 19px; }
.rc-f .tag, .host span { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.host { font-size: 12.5px; color: var(--text-2); gap: 4px; margin-left: auto; min-width: 0; }
.host svg { width: 14px; height: 14px; }
.grid.list { grid-template-columns: minmax(0, 1fr); gap: 0; border-top: 1px solid var(--line); }
.list .rc { position: relative; background: transparent; padding: 19px 8px 19px 66px; border: 0; border-bottom: 1px solid var(--line); border-radius: 0; }
.list .rc:hover, .list .rc.hit { background: var(--card); }
.list .tile { position: absolute; top: 22px; left: 6px; width: 42px; height: 42px; border-radius: 12px; }
.list .tile svg { width: 22px; height: 22px; }
.list .rc-t { margin-top: 5px; font-size: 18px; }
.list .rc-s { display: none; }
.list .rc-f { margin: 0; gap: 14px; padding-top: 6px; }
.list .host { margin-left: 0; order: -1; }
.list .host:not(:only-child)::after { content: ""; height: 11px; margin-left: 10px; border-right: 1px solid var(--line-2); }

.empty { grid-column: 1 / -1; padding: 48px 0; text-align: center; color: var(--muted); margin: 0; }
.link { border: 0; background: none; padding: 0; color: var(--accent); cursor: pointer; text-decoration: underline; text-underline-offset: 3px; }
.more { display: flex; justify-content: center; padding: 18px 0 8px; }
.morebtn { height: 38px; padding: 0 18px; border: 1px solid var(--line-2); border-radius: 10px; background: var(--card); color: var(--text-2); cursor: pointer; font-size: 14px; font-weight: 500; }
.morebtn:hover { color: var(--text); border-color: var(--muted); }
.end { padding: 18px 0 8px; text-align: center; color: var(--muted); font-size: 13px; }
.end p { margin: 4px 0; }
.years a { margin-left: 8px; color: var(--text-2); text-decoration: underline; text-underline-offset: 3px; }

.foot { display: flex; flex-wrap: wrap; align-items: center; gap: 10px 21px; margin-top: 48px; padding-block: 23px; font-size: 13px; color: var(--muted); border-top: 1px solid var(--line); }
.foot a:first-child, .foot a:last-child { color: var(--text-2); font-weight: 600; }
.foot a:last-child { margin-left: auto; }

/* detail page */
.crumb { display: flex; align-items: center; gap: 8px; padding: 18px 0 0; font-size: 13.5px; color: var(--muted); }
.crumb a { display: inline-flex; align-items: center; gap: 6px; color: var(--text-2); }
.crumb a:hover { color: var(--text); }
.crumb .back { font-weight: 600; color: var(--text); }
.crumb .cf i { width: 7px; height: 7px; border-radius: 2px; background: var(--fc); }
.dossier { display: grid; grid-template-columns: minmax(0, 1fr) 330px; gap: 40px; align-items: start; padding-top: 18px; }
.detail, .dpanel, .pn-a { min-width: 0; overflow-wrap: anywhere; }
.d-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 14px; font-size: 13px; color: var(--muted); }
.dt { margin: 14px 0 0; font-size: clamp(26px, 3.4vw, 36px); line-height: 1.15; font-weight: 700; letter-spacing: -.03em; text-wrap: balance; }
.lead { margin: 14px 0 0; color: var(--text-2); font-size: 17px; line-height: 1.65; }
.lead p { margin: 0 0 8px; }
.lead p:last-child { margin-bottom: 0; }
.dpanel { position: sticky; top: calc(var(--top) + 22px); display: flex; flex-direction: column; gap: 14px; }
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
.srcs a { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 9px 0; font-size: 13.5px; font-weight: 500; }
.srcs a:hover { color: var(--accent); }
.srcs small { display: block; margin-top: 2px; font-size: 12px; font-weight: 400; color: var(--muted); }
.srcs svg { width: 16px; height: 16px; }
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
  background: var(--card); color: var(--text);
  box-shadow: 0 6px 24px rgba(0, 0, 0, .25);
}

@media (max-width: 1130px) {
  :root { --sidebar: 205px; --gap: 26px; --gut: 24px; }
  .seg { padding-inline: 8px; gap: 8px; font-size: 13.5px; }
  .rc { padding: 17px; }
  .rc-f { gap: 7px; }
  .rc-t { font-size: 17px; }
  .dossier { grid-template-columns: minmax(0, 1fr) 290px; gap: 28px; }
}
@media (max-width: 960px) {
  :root { --top: 64px; }
  .layout { display: flex; flex-direction: column; gap: 20px; margin-top: 18px; }
  .brand { width: auto; margin-right: 16px; }
  .sidebar { display: contents; }
  .results, .segs, .tagsec { width: 100%; min-width: 0; }
  .segs { display: flex; gap: 5px; overflow-x: auto; scrollbar-width: none; }
  .segs h2, .seg .count { display: none; }
  .seg { flex: none; margin: 0; min-height: 38px; padding-inline: 12px; }
  .tagsec { order: 1; padding-inline: 0; margin-top: 0; }
  .bar { margin-bottom: 16px; }
  .heading h1 { font-size: 24px; }
}
@media (max-width: 820px) {
  .dossier { grid-template-columns: minmax(0, 1fr); }
  .dpanel { position: static; }
}
@media (max-width: 700px) {
  :root { --top: 108px; --gut: 16px; }
  .top-in { flex-wrap: wrap; gap: 6px; padding: 9px 0 11px; }
  .brand { font-size: 19px; gap: 8px; margin: 0; }
  .brand svg { width: 27px; height: 27px; }
  .search { flex-basis: 100%; max-width: none; order: 1; }
  .search input { font-size: 16px; }
  .search kbd { display: none; }
  .layout { margin-top: 10px; gap: 13px; }
  .segs { gap: 2px; }
  .seg { flex: 1 0 auto; justify-content: center; font-size: 13px; gap: 6px; padding: 0 5px; min-height: 38px; }
  .seg svg, .seg .long { display: none; }
  .seg .short { display: inline; }
  .bar { gap: 10px; margin-bottom: 14px; }
  .grid { grid-template-columns: minmax(0, 1fr); gap: 12px; }
  .rc-t { margin-top: 12px; }
  .rc-f { padding-top: 14px; }
  .list .rc { padding: 16px 0 16px 48px; }
  .list .rc-t { font-size: 16px; }
  .list .tile { top: 18px; left: 0; width: 35px; height: 35px; border-radius: 10px; }
  .list .tile svg { width: 19px; height: 19px; }
  .list .rc-f .tag, .list .host:not(:only-child)::after { display: none; }
  .lead { font-size: 15.5px; }
  .pn { gap: 8px; }
  .pn-a { padding: 12px; }
  .foot { gap: 10px 16px; }
}
@media (max-width: 560px) {
  .heading { width: 100%; gap: 9px; }
  .heading h1 { font-size: 21px; }
  .results[data-home="true"] .heading h1 { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  .results[data-home="true"] .heading { flex: none; width: auto; }
  .tools { gap: 6px; }
  .choice svg { display: none; }
  .choice select { padding-left: 9px; padding-right: 23px; font-size: 12.5px; }
  .choice::after { right: 10px; }
  #cnt { font-size: 12px; }
  .views .ib { width: 28px; }
  .rc-f .tag, .host { font-size: 12px; }
}
@media (max-width: 370px) {
  :root { --gut: 12px; }
  .bar, .tools { gap: 4px; }
  .choice select { padding-inline: 7px 20px; font-size: 12px; }
  .choice::after { right: 8px; }
  .rc { padding: 14px; }
  .rc-h { gap: 6px; }
  .rc-f .tag:nth-child(2) { display: none; }
}
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { animation: none !important; transition: none !important; scroll-behavior: auto !important; }
}
`
