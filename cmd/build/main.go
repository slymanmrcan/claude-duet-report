// Command build reads every item under data/ and writes the static site,
// RSS feeds and JSON exports into an output folder (default _site).
//
//	go run ./cmd/build                 # build into _site
//	go run ./cmd/build -check          # only validate data/
//	go run ./cmd/build -site-url https://user.github.io/claude-duet
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	_ "time/tzdata"
)

const (
	latestOnHome = 300
	latestOnFeed = 100
	itemsInRSS   = 50
)

type Feed struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Link struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type Item struct {
	ID      string   `json:"id"`
	Feed    string   `json:"feed"`
	Date    string   `json:"date"`
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Links   []Link   `json:"links"`
	Tags    []string `json:"tags,omitempty"`
	Rank    int      `json:"rank,omitempty"` // optional: order among items with the same date (1 = first)

	// optional detail fields, see detail.go
	Details  string    `json:"details,omitempty"` // Markdown
	News     *NewsInfo `json:"news,omitempty"`
	Repo     *RepoInfo `json:"repo,omitempty"`
	Advisory *Advisory `json:"advisory,omitempty"`

	t       time.Time
	hasTime bool
}

var (
	ist    *time.Location
	idRe   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-[a-z0-9][a-z0-9-]*$`)
	yearRe = regexp.MustCompile(`^\d{4}$`)
	monRe  = regexp.MustCompile(`^(0[1-9]|1[0-2])$`)
)

func main() {
	dataDir := flag.String("data", "data", "data folder")
	outDir := flag.String("out", "_site", "output folder")
	siteURL := flag.String("site-url", os.Getenv("SITE_URL"), "public base URL, used in RSS")
	check := flag.Bool("check", false, "only validate data, write nothing")
	flag.Parse()

	var err error
	if ist, err = time.LoadLocation("Europe/Istanbul"); err != nil {
		fail(err)
	}
	feeds, err := loadFeeds(filepath.Join(*dataDir, "feeds.json"))
	if err != nil {
		fail(err)
	}
	items, errs := loadItems(*dataDir, feeds)
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, "HATA:", e)
		}
		os.Exit(1)
	}
	visible, rumors := splitRumors(items)
	fmt.Printf("%d kayıt geçerli, %d doğrulanmamış (dedikodu) kayıt sitede gösterilmiyor\n", len(items), len(rumors))
	if *check {
		return
	}
	b := builder{out: *outDir, site: strings.TrimRight(*siteURL, "/"), feeds: feeds, items: visible, hidden: len(rumors)}
	if err := b.build(); err != nil {
		fail(err)
	}
	fmt.Printf("site yazıldı: %s\n", *outDir)
}

// splitRumors separates unverified items from the rest. They stay in data/ and
// in git history but are left out of the site, the RSS feeds and the JSON API:
// the site only shows sourced, checkable information.
func splitRumors(items []*Item) (visible, rumors []*Item) {
	for _, it := range items {
		if isRumor(it) {
			rumors = append(rumors, it)
		} else {
			visible = append(visible, it)
		}
	}
	return visible, rumors
}

func isRumor(it *Item) bool {
	for _, t := range it.Tags {
		if t == "dedikodu" || t == "rumor" {
			return true
		}
	}
	return strings.HasPrefix(strings.ToLower(it.Title), "dedikodu")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "HATA:", err)
	os.Exit(1)
}

// ---------- loading & validation ----------

func loadFeeds(path string) ([]Feed, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var feeds []Feed
	if err := json.Unmarshal(raw, &feeds); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(feeds) == 0 {
		return nil, fmt.Errorf("%s: en az bir feed olmalı", path)
	}
	return feeds, nil
}

func loadItems(dataDir string, feeds []Feed) ([]*Item, []error) {
	var items []*Item
	var errs []error
	seen := map[string]string{} // ids are unique across feeds: the detail page lives at /i/<id>/
	for _, f := range feeds {
		root := filepath.Join(dataDir, f.ID)
		if _, err := os.Stat(root); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || filepath.Ext(path) != ".json" {
				return nil
			}
			it, err := loadItem(root, path, f.ID)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", path, err))
				return nil
			}
			key := it.ID
			if prev, ok := seen[key]; ok {
				errs = append(errs, fmt.Errorf("%s: id %q zaten %s içinde var", path, it.ID, prev))
				return nil
			}
			seen[key] = path
			items = append(items, it)
			return nil
		})
		if err != nil {
			errs = append(errs, err)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if !a.t.Equal(b.t) {
			return a.t.After(b.t)
		}
		if ra, rb := rankKey(a), rankKey(b); ra != rb {
			return ra < rb
		}
		return a.ID < b.ID
	})
	return items, errs
}

func rankKey(it *Item) int {
	if it.Rank <= 0 {
		return 1 << 30
	}
	return it.Rank
}

func loadItem(feedRoot, path, feedID string) (*Item, error) {
	rel, _ := filepath.Rel(feedRoot, path)
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) != 3 || !yearRe.MatchString(parts[0]) || !monRe.MatchString(parts[1]) {
		return nil, fmt.Errorf("yol data/%s/YYYY/MM/<id>.json şeklinde olmalı", feedID)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var it Item
	if err := json.Unmarshal(raw, &it); err != nil {
		return nil, fmt.Errorf("geçersiz JSON: %w", err)
	}
	stem := strings.TrimSuffix(parts[2], ".json")
	if it.ID == "" {
		it.ID = stem
	}
	if it.ID != stem {
		return nil, fmt.Errorf("id %q dosya adıyla (%q) aynı olmalı", it.ID, stem)
	}
	if !idRe.MatchString(it.ID) {
		return nil, fmt.Errorf("id %q YYYY-MM-DD-kucuk-harf-slug şeklinde olmalı", it.ID)
	}
	if it.Feed == "" {
		it.Feed = feedID
	}
	if it.Feed != feedID {
		return nil, fmt.Errorf("feed %q ama dosya %s klasöründe", it.Feed, feedID)
	}
	it.Title = strings.TrimSpace(it.Title)
	it.Summary = strings.TrimSpace(it.Summary)
	if it.Title == "" {
		return nil, errors.New("title boş")
	}
	if it.Summary == "" {
		return nil, errors.New("summary boş")
	}
	t, hasTime, err := parseDate(it.Date)
	if err != nil {
		return nil, err
	}
	it.t, it.hasTime = t, hasTime
	if got := t.Format("2006-01-02"); !strings.HasPrefix(it.ID, got) {
		return nil, fmt.Errorf("id %s ile başlamalı (date alanının İstanbul tarihi)", got)
	}
	if t.Format("2006") != parts[0] || t.Format("01") != parts[1] {
		return nil, fmt.Errorf("dosya %s/%s klasöründe olmalı", t.Format("2006"), t.Format("01"))
	}
	if len(it.Links) == 0 {
		return nil, errors.New("en az bir link olmalı")
	}
	for i := range it.Links {
		u, err := url.Parse(strings.TrimSpace(it.Links[i].URL))
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return nil, fmt.Errorf("link %d geçersiz: %q", i+1, it.Links[i].URL)
		}
		it.Links[i].URL = u.String()
		if strings.TrimSpace(it.Links[i].Title) == "" {
			it.Links[i].Title = strings.TrimPrefix(u.Host, "www.")
		}
	}
	tags := it.Tags[:0]
	for _, tg := range it.Tags {
		if tg = strings.ToLower(strings.TrimSpace(tg)); tg != "" {
			tags = append(tags, tg)
		}
	}
	it.Tags = tags
	if err := checkExtras(&it); err != nil {
		return nil, err
	}
	return &it, nil
}

func parseDate(s string) (time.Time, bool, error) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.In(ist), true, nil
	}
	if t, err := time.ParseInLocation("2006-01-02T15:04", s, ist); err == nil {
		return t, true, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", s, ist); err == nil {
		return t, false, nil
	}
	return time.Time{}, false, fmt.Errorf("date %q okunamadı (2026-12-13T19:23:00+03:00 ya da 2026-12-13 olmalı)", s)
}

// ---------- building ----------

type builder struct {
	out    string
	site   string
	feeds  []Feed
	items  []*Item
	hidden int // unverified items left out of the build
}

type dayGroup struct {
	Key   string
	Label string
	Items []*Item
}

// postCtx is what the "post" template gets: the item and the page's path to the site root.
type postCtx struct {
	It   *Item
	Root string
}

type tagCount struct {
	Tag string
	N   int
}

type page struct {
	Desc     string
	OGURL    string
	OGImage  string
	Detail   *detailView
	CSSv     string
	Counts   map[string]int
	Total    int
	TopTags  []tagCount
	Title    string
	Heading  string
	Sub      string
	Root     string
	Active   string
	RSS      string
	RSSTitle string
	Feeds    []Feed
	Items    []*Item
	Home     bool
	Feed     *Feed
	Sources  int
	Updated  string
	Hidden   int
	Years    []string
	More     string
	Built    string
}

func (b *builder) build() error {
	if err := os.RemoveAll(b.out); err != nil {
		return err
	}
	tpl, err := template.New("page").Funcs(template.FuncMap{
		"view":  viewOf,
		"short": shortFeed,
		"iso":   func(it *Item) string { return it.t.Format(time.RFC3339) },
		"full": func(it *Item) string {
			if !it.hasTime {
				return dayLabel(it.t)
			}
			return dayLabel(it.t) + " " + it.t.Format("15:04")
		},
		"clock": func(it *Item) string {
			d := fmt.Sprintf("%d %s", it.t.Day(), trMonths[it.t.Month()-1][:3])
			if !it.hasTime {
				return d
			}
			return d + " " + it.t.Format("15:04")
		},
		"domain": func(it *Item) string { return hostOf(it.Links[0].URL) },
		"host":   hostOf,
		"pv":     func(it *Item, root string) postCtx { return postCtx{It: it, Root: root} },
		"istr":   func(it *Item) string { return "i/" + it.ID + "/" },
		"lines":  func(s string) []string { return strings.Split(s, "\n") },
		"chips":  chipsOf,
		"plats":  platsOf,
		"nsrc":   func(it *Item) int { return len(it.Links) },
		"ymd":    func(it *Item) string { return it.t.Format("2006-01-02") },
		"ftitle": b.feedTitle,
		"fdesc":  b.feedDesc,
		"has":    func(m map[string]bool, k string) bool { return m[k] },
	}).Parse(pageTpl)
	if err != nil {
		return err
	}
	built := time.Now().In(ist).Format("02.01.2006 15:04")
	cssVersion := fmt.Sprintf("%x", sha256.Sum256([]byte(styleCSS)))[:10]
	counts := map[string]int{}
	for _, it := range b.items {
		counts[it.Feed]++
	}
	topTags := topTagsOf(b.items, 24)
	sources := 0
	for _, it := range b.items {
		sources += len(it.Links)
	}
	updated := ""
	if len(b.items) > 0 {
		updated = dayLabel(b.items[0].t)
	}
	render := func(rel string, p page) error {
		p.Feeds, p.Built, p.Counts, p.Total, p.TopTags = b.feeds, built, counts, len(b.items), topTags
		p.CSSv, p.Sources, p.Updated, p.Hidden = cssVersion, sources, updated, b.hidden
		if p.Desc == "" {
			p.Desc = "claude-duet araştırma dizini: faydalı uygulamalar, repolar, sürüm ve güvenlik notları, AI gelişmeleri. Her kayıt kaynaklı."
		}
		var buf bytes.Buffer
		if err := tpl.Execute(&buf, p); err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		return b.write(rel, buf.Bytes())
	}

	if err := b.write("style.css", []byte(styleCSS)); err != nil {
		return err
	}
	if err := b.write(".nojekyll", nil); err != nil {
		return err
	}

	// home: one chronological stream across all feeds
	home := page{
		Title: "Araştırma dizini", RSS: "feed.xml", RSSTitle: "claude-duet: tüm kayıtlar", Home: true,
		Items: head(b.items, latestOnHome),
	}
	if len(b.items) > latestOnHome {
		home.More = fmt.Sprintf("Son %d kayıt gösteriliyor, eskiler akış sayfalarının yıllık arşivinde.", latestOnHome)
	}
	if err := render("index.html", home); err != nil {
		return err
	}
	if err := b.rss("feed.xml", "claude-duet: tüm kayıtlar", "Uygulamalar, repolar, sürüm ve güvenlik notları, AI gelişmeleri. Her kayıt kaynaklı.", "", b.items); err != nil {
		return err
	}
	if err := b.json("api/items.json", b.items); err != nil {
		return err
	}

	// one detail page per item; newer / older links stay inside the item's feed
	byFeed := map[string][]*Item{}
	for _, it := range b.items {
		byFeed[it.Feed] = append(byFeed[it.Feed], it)
	}
	for _, list := range byFeed {
		for i, it := range list {
			var newer, older *Item
			if i > 0 {
				newer = list[i-1]
			}
			if i+1 < len(list) {
				older = list[i+1]
			}
			d, err := b.detailOf(it, newer, older)
			if err != nil {
				return fmt.Errorf("%s: %w", it.ID, err)
			}
			p := page{
				Title: it.Title, Root: "../../", Active: it.Feed, Detail: d,
				RSS: it.Feed + "/feed.xml", RSSTitle: "claude-duet: " + b.feedTitle(it.Feed),
				Desc: d.V.Summary, OGImage: d.V.Preview,
			}
			if b.site != "" {
				p.OGURL = b.site + "/i/" + it.ID + "/"
			}
			if err := render("i/"+it.ID+"/index.html", p); err != nil {
				return err
			}
		}
	}

	for _, f := range b.feeds {
		var fi []*Item
		byYear := map[string][]*Item{}
		for _, it := range b.items {
			if it.Feed == f.ID {
				fi = append(fi, it)
				y := it.t.Format("2006")
				byYear[y] = append(byYear[y], it)
			}
		}
		years := make([]string, 0, len(byYear))
		for y := range byYear {
			years = append(years, y)
		}
		sort.Sort(sort.Reverse(sort.StringSlice(years)))

		more := ""
		if len(fi) > latestOnFeed {
			more = fmt.Sprintf("Son %d kayıt gösteriliyor, eskiler yıllık arşivde.", latestOnFeed)
		}
		f := f
		if err := render(f.ID+"/index.html", page{
			Title: f.Title, Heading: f.Title, Sub: f.Description, Feed: &f, Desc: f.Description,
			Root: "../", Active: f.ID, RSS: f.ID + "/feed.xml", RSSTitle: "claude-duet: " + f.Title,
			Items: head(fi, latestOnFeed), Years: years, More: more,
		}); err != nil {
			return err
		}
		for _, y := range years {
			if err := render(f.ID+"/"+y+"/index.html", page{
				Title: f.Title + " " + y, Heading: f.Title + " · " + y, Sub: fmt.Sprintf("%d kayıt", len(byYear[y])), Feed: &f,
				Root: "../../", Active: f.ID, RSS: f.ID + "/feed.xml", RSSTitle: "claude-duet: " + f.Title,
				Items: byYear[y],
			}); err != nil {
				return err
			}
		}
		if err := b.rss(f.ID+"/feed.xml", "claude-duet: "+f.Title, f.Description, f.ID+"/", fi); err != nil {
			return err
		}
		if err := b.json("api/"+f.ID+".json", fi); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) feedTitle(id string) string {
	for _, f := range b.feeds {
		if f.ID == id {
			return f.Title
		}
	}
	return id
}

func (b *builder) feedDesc(id string) string {
	for _, f := range b.feeds {
		if f.ID == id {
			return f.Description
		}
	}
	return ""
}

func (b *builder) write(rel string, data []byte) error {
	p := filepath.Join(b.out, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

func (b *builder) json(rel string, items []*Item) error {
	type out struct {
		*Item
		Date string `json:"date"`
		Page string `json:"page"`
	}
	list := make([]out, len(items))
	for i, it := range items {
		list[i] = out{Item: it, Date: it.t.Format(time.RFC3339), Page: b.site + "/i/" + it.ID + "/"}
	}
	data, err := json.MarshalIndent(map[string]any{"count": len(list), "items": list}, "", "  ")
	if err != nil {
		return err
	}
	return b.write(rel, data)
}

func head(items []*Item, n int) []*Item {
	if len(items) > n {
		return items[:n]
	}
	return items
}

var (
	trMonths = [...]string{"Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"}
	trDays   = [...]string{"Pazar", "Pazartesi", "Salı", "Çarşamba", "Perşembe", "Cuma", "Cumartesi"}
)

func dayLabel(t time.Time) string {
	return fmt.Sprintf("%d %s %d · %s", t.Day(), trMonths[t.Month()-1], t.Year(), trDays[t.Weekday()])
}

func groupByDay(items []*Item) []dayGroup {
	var groups []dayGroup
	for _, it := range items {
		k := it.t.Format("2006-01-02")
		if len(groups) == 0 || groups[len(groups)-1].Key != k {
			groups = append(groups, dayGroup{Key: k, Label: dayLabel(it.t)})
		}
		g := &groups[len(groups)-1]
		g.Items = append(g.Items, it)
	}
	return groups
}

// ---------- RSS 2.0 ----------

type rssDoc struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Atom    string     `xml:"xmlns:atom,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language"`
	LastBuild   string    `xml:"lastBuildDate,omitempty"`
	Self        *atomLink `xml:"atom:link,omitempty"`
	Items       []rssItem `xml:"item"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssItem struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	Description string   `xml:"description"`
	PubDate     string   `xml:"pubDate"`
	GUID        rssGUID  `xml:"guid"`
	Categories  []string `xml:"category"`
}

type rssGUID struct {
	Value     string `xml:",chardata"`
	PermaLink string `xml:"isPermaLink,attr"`
}

func (b *builder) rss(rel, title, desc, pagePath string, items []*Item) error {
	ch := rssChannel{Title: title, Description: desc, Language: "tr", Link: b.site + "/" + pagePath}
	if b.site == "" {
		ch.Link = "/" + pagePath
	} else {
		ch.Self = &atomLink{Href: b.site + "/" + rel, Rel: "self", Type: "application/rss+xml"}
	}
	if len(items) > 0 {
		ch.LastBuild = items[0].t.Format(time.RFC1123Z)
	}
	for _, it := range head(items, itemsInRSS) {
		var d strings.Builder
		for _, para := range strings.Split(it.Summary, "\n") {
			if para = strings.TrimSpace(para); para != "" {
				d.WriteString("<p>" + template.HTMLEscapeString(para) + "</p>")
			}
		}
		d.WriteString("<p>")
		for i, l := range it.Links {
			if i > 0 {
				d.WriteString(" · ")
			}
			fmt.Fprintf(&d, `<a href="%s">%s</a>`, template.HTMLEscapeString(l.URL), template.HTMLEscapeString(l.Title))
		}
		d.WriteString("</p>")
		link := it.Links[0].URL
		if b.site != "" {
			link = b.site + "/i/" + it.ID + "/"
			fmt.Fprintf(&d, `<p><a href="%s">Detay sayfası</a></p>`, template.HTMLEscapeString(link))
		}
		ch.Items = append(ch.Items, rssItem{
			Title:       it.Title,
			Link:        link,
			Description: d.String(),
			PubDate:     it.t.Format(time.RFC1123Z),
			GUID:        rssGUID{Value: "claude-duet:" + it.Feed + ":" + it.ID, PermaLink: "false"},
			Categories:  append([]string{b.feedTitle(it.Feed)}, it.Tags...),
		})
	}
	data, err := xml.MarshalIndent(rssDoc{Version: "2.0", Atom: "http://www.w3.org/2005/Atom", Channel: ch}, "", "  ")
	if err != nil {
		return err
	}
	return b.write(rel, append([]byte(xml.Header), data...))
}
