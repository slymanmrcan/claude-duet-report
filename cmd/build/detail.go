package main

// Optional detail fields of an item and the per-item detail page at /i/<id>/.
// Every field here is optional: an item with only the basic fields still gets a
// detail page with its summary and sources.

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

// Cmd is one shell command shown with a copy button, e.g. an install line.
type Cmd struct {
	Label string `json:"label,omitempty"`
	Cmd   string `json:"cmd"`
}

// NewsInfo is the structured part of an AI news item.
type NewsInfo struct {
	Points      []string `json:"points,omitempty"`       // 4-5 bullet summary
	Why         string   `json:"why,omitempty"`          // why it matters
	Impact      string   `json:"impact,omitempty"`       // effect on the reader's Go/.NET/Next.js work
	ImpactLevel string   `json:"impact_level,omitempty"` // none | low | medium | high
}

// RepoInfo is the structured part of a repository item.
type RepoInfo struct {
	Name          string   `json:"name,omitempty"` // owner/repo
	Language      string   `json:"language,omitempty"`
	Stars         *int     `json:"stars,omitempty"`
	License       string   `json:"license,omitempty"`
	LatestRelease string   `json:"latest_release,omitempty"`
	ReleaseDate   string   `json:"release_date,omitempty"` // YYYY-MM-DD
	Highlights    []string `json:"highlights,omitempty"`
	Install       []Cmd    `json:"install,omitempty"`
	Compare       string   `json:"compare,omitempty"`   // how it differs from similar tools
	Platforms     []string `json:"platforms,omitempty"` // macos | windows | linux (desktop apps)
}

// Advisory is the structured part of a language / framework update item.
type Advisory struct {
	Product          string   `json:"product,omitempty"`  // Go, .NET, Next.js
	Version          string   `json:"version,omitempty"`  // the release this item is about
	Kind             string   `json:"kind,omitempty"`     // security | release | preview | eol
	Severity         string   `json:"severity,omitempty"` // low | medium | high | critical
	AffectedVersions string   `json:"affected_versions,omitempty"`
	FixedIn          []string `json:"fixed_in,omitempty"`
	CVE              []string `json:"cve,omitempty"`
	Highlights       []string `json:"highlights,omitempty"`
	Upgrade          []Cmd    `json:"upgrade,omitempty"`
}

var (
	cveRe  = regexp.MustCompile(`^(CVE-\d{4}-\d{4,}|GHSA(-[0-9a-z]{4}){3})$`)
	ymdRe  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	slugRe = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)

	impactLevels = map[string]string{"none": "Etkisi yok", "low": "Düşük etki", "medium": "Orta etki", "high": "Yüksek etki"}
	severities   = map[string]string{"low": "Düşük", "medium": "Orta", "high": "Yüksek", "critical": "Kritik"}
	kinds        = map[string]string{"security": "Güvenlik", "release": "Sürüm", "preview": "Önizleme", "eol": "Destek sonu"}
	platNames    = map[string]string{"macos": "macOS", "windows": "Windows", "linux": "Linux"}
	platOrder    = []string{"macos", "windows", "linux"}
)

func cleanList(in []string) []string {
	out := in[:0]
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func cleanCmds(in []Cmd, field string) ([]Cmd, error) {
	out := in[:0]
	for i, c := range in {
		c.Label, c.Cmd = strings.TrimSpace(c.Label), strings.TrimRight(strings.TrimSpace(c.Cmd), "\n")
		if c.Cmd == "" {
			return nil, fmt.Errorf("%s[%d].cmd boş", field, i)
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// checkExtras validates and normalises the optional detail fields.
func checkExtras(it *Item) error {
	it.Details = strings.TrimSpace(it.Details)
	var err error
	if n := it.News; n != nil {
		n.Points, n.Why, n.Impact = cleanList(n.Points), strings.TrimSpace(n.Why), strings.TrimSpace(n.Impact)
		n.ImpactLevel = strings.ToLower(strings.TrimSpace(n.ImpactLevel))
		if _, ok := impactLevels[n.ImpactLevel]; n.ImpactLevel != "" && !ok {
			return fmt.Errorf("news.impact_level %q olamaz (none, low, medium, high)", n.ImpactLevel)
		}
	}
	if r := it.Repo; r != nil {
		r.Name, r.Language, r.License = strings.TrimSpace(r.Name), strings.TrimSpace(r.Language), strings.TrimSpace(r.License)
		r.LatestRelease, r.ReleaseDate, r.Compare = strings.TrimSpace(r.LatestRelease), strings.TrimSpace(r.ReleaseDate), strings.TrimSpace(r.Compare)
		r.Highlights = cleanList(r.Highlights)
		if r.Name != "" && !slugRe.MatchString(r.Name) {
			return fmt.Errorf("repo.name %q owner/repo şeklinde olmalı", r.Name)
		}
		if r.Stars != nil && *r.Stars < 0 {
			return errors.New("repo.stars negatif olamaz")
		}
		if r.ReleaseDate != "" && !ymdRe.MatchString(r.ReleaseDate) {
			return fmt.Errorf("repo.release_date %q YYYY-MM-DD olmalı", r.ReleaseDate)
		}
		if r.Install, err = cleanCmds(r.Install, "repo.install"); err != nil {
			return err
		}
		ps := cleanList(r.Platforms)
		for i, p := range ps {
			ps[i] = strings.ToLower(p)
			if _, ok := platNames[ps[i]]; !ok {
				return fmt.Errorf("repo.platforms %q olamaz (macos, windows, linux)", p)
			}
		}
		r.Platforms = ps
	}
	if a := it.Advisory; a != nil {
		a.Product, a.Version, a.AffectedVersions = strings.TrimSpace(a.Product), strings.TrimSpace(a.Version), strings.TrimSpace(a.AffectedVersions)
		a.Kind, a.Severity = strings.ToLower(strings.TrimSpace(a.Kind)), strings.ToLower(strings.TrimSpace(a.Severity))
		a.FixedIn, a.Highlights = cleanList(a.FixedIn), cleanList(a.Highlights)
		if _, ok := kinds[a.Kind]; a.Kind != "" && !ok {
			return fmt.Errorf("advisory.kind %q olamaz (security, release, preview, eol)", a.Kind)
		}
		if _, ok := severities[a.Severity]; a.Severity != "" && !ok {
			return fmt.Errorf("advisory.severity %q olamaz (low, medium, high, critical)", a.Severity)
		}
		cves := cleanList(a.CVE)
		for i, c := range cves {
			cves[i] = strings.ToUpper(c)
			if strings.HasPrefix(cves[i], "GHSA") {
				cves[i] = "GHSA" + strings.ToLower(cves[i][4:])
			}
			if !cveRe.MatchString(cves[i]) {
				return fmt.Errorf("advisory.cve %q CVE-YYYY-NNNN ya da GHSA-xxxx-xxxx-xxxx olmalı", c)
			}
		}
		a.CVE = cves
		if a.Upgrade, err = cleanCmds(a.Upgrade, "advisory.upgrade"); err != nil {
			return err
		}
	}
	return nil
}

// ---------- markdown ----------

// Raw HTML in details is not rendered (goldmark drops it unless WithUnsafe),
// and goldmark also blanks javascript: and similar links.
var md = goldmark.New(goldmark.WithExtensions(extension.GFM))

func renderMD(src string) (template.HTML, error) {
	if src == "" {
		return "", nil
	}
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		return "", err
	}
	out := buf.String()
	// external links open in a new tab
	out = strings.ReplaceAll(out, `<a href="http`, `<a rel="noopener" target="_blank" href="http`)
	return template.HTML(out), nil
}

// ---------- detail page view ----------

type fact struct {
	K, V string
	URL  string
	Mono bool
}

type detailView struct {
	It         *Item
	V          postView
	FeedTitle  string
	Body       template.HTML
	Facts      []fact
	Newer      *Item
	Older      *Item
	Impact     string
	ImpactCls  string
	ImpactText string
}

func (b *builder) detailOf(it *Item, newer, older *Item) (*detailView, error) {
	details := it.Details
	if it.Feed == "repos" {
		const note = "Yıldız sayısı doğrulanamadı."
		details = strings.TrimPrefix(details, note)
		if !strings.ContainsAny(details, "\r\n") && strings.HasSuffix(details, ". "+note) {
			details = strings.TrimSuffix(details, " "+note)
		}
	}
	body, err := renderMD(details)
	if err != nil {
		return nil, err
	}
	d := &detailView{It: it, V: viewOf(it), FeedTitle: b.feedTitle(it.Feed), Body: body, Newer: newer, Older: older}
	if r := it.Repo; r != nil {
		if r.LatestRelease != "" {
			v := r.LatestRelease
			if r.ReleaseDate != "" {
				v += " · " + trDate(r.ReleaseDate)
			}
			d.Facts = append(d.Facts, fact{K: "Son sürüm", V: v, Mono: true})
		}
		if r.License != "" {
			d.Facts = append(d.Facts, fact{K: "Lisans", V: r.License})
		}
		if len(r.Platforms) > 0 {
			d.Facts = append(d.Facts, fact{K: "Platform", V: platLabel(r.Platforms)})
		}
	}
	if a := it.Advisory; a != nil {
		if a.Product != "" || a.Version != "" {
			d.Facts = append(d.Facts, fact{K: "Ürün", V: strings.TrimSpace(a.Product + " " + a.Version)})
		}
		if a.Kind != "" {
			d.Facts = append(d.Facts, fact{K: "Tür", V: kinds[a.Kind]})
		}
		if a.Severity != "" {
			d.Facts = append(d.Facts, fact{K: "Önem", V: severities[a.Severity]})
		}
		if a.AffectedVersions != "" {
			d.Facts = append(d.Facts, fact{K: "Etkilenen", V: a.AffectedVersions, Mono: true})
		}
		if len(a.FixedIn) > 0 {
			d.Facts = append(d.Facts, fact{K: "Düzeltildi", V: strings.Join(a.FixedIn, ", "), Mono: true})
		}
		for _, c := range a.CVE {
			u := "https://www.cve.org/CVERecord?id=" + c
			if strings.HasPrefix(c, "GHSA") {
				u = "https://github.com/advisories/" + c
			}
			d.Facts = append(d.Facts, fact{K: "Kayıt", V: c, URL: u, Mono: true})
		}
	}
	if n := it.News; n != nil {
		d.ImpactText = strings.TrimSpace(strings.TrimPrefix(n.Impact, "Go, .NET ve Next.js işine doğrudan etkisi yok."))
		if n.ImpactLevel != "" && n.ImpactLevel != "none" {
			d.Impact, d.ImpactCls = impactLevels[n.ImpactLevel], "lv-"+n.ImpactLevel
		}
	}
	return d, nil
}

func trDate(ymd string) string {
	p := strings.Split(ymd, "-")
	if len(p) != 3 {
		return ymd
	}
	m, _ := strconv.Atoi(p[1])
	day, _ := strconv.Atoi(p[2])
	if m < 1 || m > 12 {
		return ymd
	}
	return fmt.Sprintf("%d %s %s", day, trMonths[m-1], p[0])
}

func fmtStars(n int) string {
	if n < 1000 {
		return strconv.Itoa(n)
	}
	s := strconv.FormatFloat(float64(n)/1000, 'f', 1, 64)
	s = strings.TrimSuffix(s, ".0")
	return strings.Replace(s, ".", ",", 1) + "k"
}
