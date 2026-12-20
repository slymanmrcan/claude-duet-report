package main

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// postView holds what a timeline post shows beyond the raw item: who it comes
// from, an avatar, and for repositories the language, stars and a preview card.
type postView struct {
	Source    string
	SourceURL string
	Avatar    string
	Initial   string
	Summary   string
	Preview   string
	Lang      string
	LangColor string
	Stars     string
}

var shortNames = map[string]string{
	"apps":         "Uygulama",
	"repos":        "Repo",
	"lang-updates": "Sürüm",
	"ai-news":      "AI",
}

func shortFeed(id string) string {
	if s, ok := shortNames[id]; ok {
		return s
	}
	return id
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

// "Go, ~57 yıldız." at the end of a repo summary
var repoTailRe = regexp.MustCompile(`(?:^|[.!?]\s+)([A-Za-z][A-Za-z0-9#+\-]{0,15}),\s*~?\s*([\d.,]+\s*[kKbB]?)\s*yıldız\.?\s*$`)

var ghRepoRe = regexp.MustCompile(`^/([A-Za-z0-9-]+)/([A-Za-z0-9._-]+)/?$`)

var langColors = map[string]string{
	"go": "#00ADD8", "rust": "#dea584", "python": "#3572A5", "typescript": "#3178c6",
	"javascript": "#f1e05a", "c": "#555555", "c++": "#f34b7d", "c#": "#178600", "zig": "#ec915c",
	"java": "#b07219", "kotlin": "#A97BFF", "swift": "#F05138", "ruby": "#701516", "php": "#4F5D95",
	"elixir": "#6e4a7e", "haskell": "#5e5086", "lua": "#000080", "dart": "#00B4AB", "shell": "#89e051",
	"scala": "#c22d40", "ocaml": "#3be133", "nim": "#ffc200", "html": "#e34c26", "css": "#663399",
}

var langNames = map[string]string{
	"go": "Go", "rust": "Rust", "python": "Python", "typescript": "TypeScript", "javascript": "JavaScript",
	"c": "C", "c++": "C++", "c#": "C#", "zig": "Zig", "java": "Java", "kotlin": "Kotlin", "swift": "Swift",
	"ruby": "Ruby", "php": "PHP", "elixir": "Elixir", "haskell": "Haskell", "lua": "Lua", "dart": "Dart",
	"shell": "Shell", "scala": "Scala", "ocaml": "OCaml", "nim": "Nim",
}

func viewOf(it *Item) postView {
	first := it.Links[0].URL
	host := hostOf(first)
	v := postView{
		Source:    host,
		SourceURL: first,
		Avatar:    "https://icons.duckduckgo.com/ip3/" + host + ".ico",
		Summary:   it.Summary,
	}
	if u, err := url.Parse(first); err == nil && host == "github.com" {
		if m := ghRepoRe.FindStringSubmatch(u.Path); m != nil {
			owner, repo := m[1], m[2]
			v.Source = owner
			v.SourceURL = "https://github.com/" + owner
			v.Avatar = "https://github.com/" + owner + ".png?size=80"
			if it.Feed == "repos" || it.Feed == "apps" {
				v.Preview = "https://opengraph.githubassets.com/1/" + owner + "/" + repo
			}
		}
	}
	if it.Feed == "repos" || it.Feed == "apps" {
		if m := repoTailRe.FindStringSubmatchIndex(it.Summary); m != nil {
			lang := strings.TrimSpace(it.Summary[m[2]:m[3]])
			v.Stars = strings.ReplaceAll(strings.TrimSpace(it.Summary[m[4]:m[5]]), " ", "")
			v.Lang = lang
			v.Summary = strings.TrimSpace(it.Summary[:m[2]])
		}
		if r := it.Repo; r != nil {
			if r.Language != "" {
				v.Lang = r.Language
			}
			if r.Stars != nil {
				v.Stars = fmtStars(*r.Stars)
			}
		}
		if v.Lang == "" {
			for _, t := range it.Tags {
				if n, ok := langNames[t]; ok {
					v.Lang = n
					break
				}
			}
		}
		if v.Lang != "" {
			v.LangColor = langColors[strings.ToLower(v.Lang)]
			if v.LangColor == "" {
				v.LangColor = "#8b8b95"
			}
		}
	}
	for _, r := range v.Source {
		v.Initial = strings.ToUpper(string(r))
		break
	}
	return v
}

func topTagsOf(items []*Item, n int) []tagCount {
	counts := map[string]int{}
	for _, it := range items {
		for _, t := range it.Tags {
			counts[t]++
		}
	}
	out := make([]tagCount, 0, len(counts))
	for t, c := range counts {
		out = append(out, tagCount{t, c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].N != out[j].N {
			return out[i].N > out[j].N
		}
		return out[i].Tag < out[j].Tag
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// chip is one short fact shown on a card: a version, a severity, a licence.
type chip struct {
	T   string
	Cls string
}

// chipsOf picks the few facts that let a reader judge an item without opening it.
func chipsOf(it *Item) []chip {
	var out []chip
	if a := it.Advisory; a != nil {
		if a.Severity != "" {
			out = append(out, chip{T: severities[a.Severity], Cls: "sev-" + a.Severity})
		}
		if a.Kind != "" {
			out = append(out, chip{T: kinds[a.Kind]})
		}
		if v := strings.TrimSpace(a.Product + " " + a.Version); v != "" {
			out = append(out, chip{T: v, Cls: "mono"})
		}
		if len(a.CVE) > 0 {
			out = append(out, chip{T: a.CVE[0], Cls: "mono"})
		}
	}
	if it.Feed == "repos" || it.Feed == "apps" {
		v := viewOf(it)
		if r := it.Repo; r != nil {
			for _, p := range r.Platforms {
				out = append(out, chip{T: platNames[p], Cls: "plat"})
			}
		}
		if v.Lang != "" {
			out = append(out, chip{T: v.Lang, Cls: "lang"})
		}
		if r := it.Repo; r != nil {
			if r.License != "" {
				out = append(out, chip{T: r.License})
			}
			if r.LatestRelease != "" {
				out = append(out, chip{T: r.LatestRelease, Cls: "mono"})
			}
		}
		if v.Stars != "" {
			out = append(out, chip{T: "★ " + v.Stars, Cls: "mono"})
		}
	}
	if n := it.News; n != nil && n.ImpactLevel != "" {
		out = append(out, chip{T: impactLevels[n.ImpactLevel], Cls: "lv-" + n.ImpactLevel})
	}
	if len(out) > 5 {
		out = out[:5]
	}
	return out
}

// platsOf is the space-separated platform list used by the platform filter.
func platsOf(it *Item) string {
	if it.Repo == nil {
		return ""
	}
	return strings.Join(it.Repo.Platforms, " ")
}

func platLabel(ps []string) string {
	var out []string
	for _, p := range platOrder {
		for _, q := range ps {
			if p == q {
				out = append(out, platNames[p])
			}
		}
	}
	return strings.Join(out, ", ")
}
