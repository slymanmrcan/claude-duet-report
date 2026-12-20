package main

import "testing"

func TestDetailBoilerplate(t *testing.T) {
	const stars = "Yıldız sayısı doğrulanamadı."
	const noImpact = "Go, .NET ve Next.js işine doğrudan etkisi yok."
	const caution = "Portlar internete açılıyor."
	const code = "~~~\n" + stars + "\n~~~"
	for _, tc := range []struct {
		feed, details, wantDetails           string
		impact, level, wantImpact, wantBadge string
	}{
		{feed: "repos", details: stars},
		{feed: "repos", details: stars + " " + caution, wantDetails: caution},
		{feed: "repos", details: caution + " " + stars, wantDetails: caution},
		{feed: "repos", details: code, wantDetails: code},
		{feed: "apps", details: stars, wantDetails: stars},
		{feed: "ai-news", impact: noImpact, level: "none"},
		{feed: "ai-news", impact: noImpact + " " + caution, level: "none", wantImpact: caution},
		{feed: "ai-news", impact: caution, level: "high", wantImpact: caution, wantBadge: "Yüksek etki"},
	} {
		it := &Item{Feed: tc.feed, Details: tc.details, Links: []Link{{URL: "https://example.org"}}}
		if tc.feed == "ai-news" {
			it.News = &NewsInfo{Impact: tc.impact, ImpactLevel: tc.level}
		}
		d, err := new(builder).detailOf(it, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantBody, err := renderMD(tc.wantDetails)
		if err != nil {
			t.Fatal(err)
		}
		if d.Body != wantBody || d.ImpactText != tc.wantImpact || d.Impact != tc.wantBadge {
			t.Errorf("%+v: got body %q, impact %q, badge %q", tc, d.Body, d.ImpactText, d.Impact)
		}
		if it.Details != tc.details || (it.News != nil && it.News.Impact != tc.impact) {
			t.Error("detail view modified source item")
		}
	}
}
