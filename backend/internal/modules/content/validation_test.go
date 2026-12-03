package content

import (
	"strings"
	"testing"
)

func TestValidateArticle(t *testing.T) {
	valid := ArticleInput{Title: "Panduan Hidroponik", Slug: "panduan-hidroponik", Content: "<p>Konten</p>"}
	if err := ValidateArticle(valid); err != nil {
		t.Fatalf("valid article rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*ArticleInput)
	}{
		{"empty title", func(v *ArticleInput) { v.Title = " " }},
		{"invalid slug", func(v *ArticleInput) { v.Slug = "Unsafe Slug" }},
		{"empty content", func(v *ArticleInput) { v.Content = "  " }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := valid
			test.mutate(&input)
			if ValidateArticle(input) == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestNormalizeFilters(t *testing.T) {
	filters := normalizeFilters(Filters{Page: -2, PageSize: 100, Sort: "created_at desc", Status: "invalid", Query: " lettuce "})
	if filters.Page != 1 || filters.PageSize != 50 || filters.Sort != "newest" || filters.Status != "" || filters.Query != "lettuce" {
		t.Fatalf("unexpected normalized filters: %#v", filters)
	}
}

func TestValidateTaxonomy(t *testing.T) {
	if err := ValidateCategory(CategoryInput{Name: "Sayuran", Slug: "sayuran"}); err != nil {
		t.Fatal(err)
	}
	if err := ValidateCategory(CategoryInput{Name: "Kategori", Slug: "Bad Slug"}); err == nil {
		t.Fatal("invalid category slug accepted")
	}
	if err := ValidateTag(TagInput{Name: "Daun", Slug: "daun"}); err != nil {
		t.Fatal(err)
	}
}

func TestSanitizeHTML(t *testing.T) {
	got, err := sanitizeHTML(`<p onclick="steal()">Kebun <strong>sehat</strong><script>alert(1)</script><a href="javascript:alert(2)">tautan</a><a href="https://example.test">aman</a></p>`)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"onclick", "<script", "javascript:", "alert(2)"} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("unsafe content %q remains in %q", forbidden, got)
		}
	}
	if !strings.Contains(got, "<strong>sehat</strong>") || !strings.Contains(got, `href="https://example.test"`) {
		t.Fatalf("safe formatting was not preserved: %q", got)
	}
}
