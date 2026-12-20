package main

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// postView holds the display summary and optional GitHub metadata.
type postView struct {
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
	v := postView{Summary: it.Summary}
	if it.Feed == "repos" || it.Feed == "apps" {
		if u, err := url.Parse(first); err == nil && hostOf(first) == "github.com" {
			if m := ghRepoRe.FindStringSubmatch(u.Path); m != nil {
				v.Preview = "https://opengraph.githubassets.com/1/" + m[1] + "/" + m[2]
			}
		}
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

// Keep technical metadata searchable even when it is only shown on the detail page.
func searchFacts(it *Item, v postView) string {
	parts := []string{v.Lang, v.Stars}
	if r := it.Repo; r != nil {
		parts = append(parts, r.Name, r.License, r.LatestRelease, platLabel(r.Platforms))
	}
	if a := it.Advisory; a != nil {
		parts = append(parts, a.Product, a.Version, kinds[a.Kind])
		parts = append(parts, a.CVE...)
	}
	if n := it.News; n != nil {
		parts = append(parts, impactLevels[n.ImpactLevel])
	}
	return strings.Join(parts, " ")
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
