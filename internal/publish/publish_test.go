package publish

import (
	"strings"
	"testing"

	"sod/internal/scan"
)

func file(rel, md5 string, size int64) scan.File {
	return scan.File{
		RelPath: rel,
		MD5:     md5,
		Size:    size,
		IsHTML:  strings.HasSuffix(rel, ".html"),
	}
}

func TestSameContent(t *testing.T) {
	const sum = "5d41402abc4b2a76b9719d911017c592"
	tests := []struct {
		name string
		etag string
		size int64
		want bool
	}{
		{"md5 match quoted", `"` + sum + `"`, 5, true},
		{"md5 match bare", sum, 5, true},
		{"md5 differ", `"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"`, 5, false},
		{"multipart etag same size", `"aaaaaaaaaaaaaaaaaaaaaaaaaaa-3"`, 5, true},
		{"multipart etag other size", `"aaaaaaaaaaaaaaaaaaaaaaaaaaa-3"`, 6, false},
		{"empty etag same size", "", 5, true},
	}
	f := file("a.txt", sum, 5)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SameContent(f, Object{Key: "a.txt", Size: tt.size, ETag: tt.etag})
			if got != tt.want {
				t.Errorf("SameContent(etag=%q,size=%d) = %v, want %v", tt.etag, tt.size, got, tt.want)
			}
		})
	}
}

func TestBuildPlan(t *testing.T) {
	const sum = "5d41402abc4b2a76b9719d911017c592"
	files := []scan.File{
		file("index.html", sum, 10),       // changed: etag differs
		file("assets/app.js", sum, 20),    // unchanged
		file("guide/index.html", sum, 30), // added
	}
	remote := []Object{
		{Key: "index.html", Size: 10, ETag: `"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"`},
		{Key: "assets/app.js", Size: 20, ETag: `"` + sum + `"`},
		{Key: "old/page.html", Size: 5, ETag: `"x"`},
		{Key: "dir/", Size: 0},
	}
	plan := BuildPlan(files, remote)

	if len(plan.Added) != 1 || plan.Added[0].RelPath != "guide/index.html" {
		t.Errorf("Added = %v", plan.Added)
	}
	if len(plan.Changed) != 1 || plan.Changed[0].RelPath != "index.html" {
		t.Errorf("Changed = %v", plan.Changed)
	}
	if len(plan.Unchanged) != 1 || plan.Unchanged[0].RelPath != "assets/app.js" {
		t.Errorf("Unchanged = %v", plan.Unchanged)
	}
	if len(plan.Extra) != 2 {
		t.Errorf("Extra = %v, want 2 entries", plan.Extra)
	}
	if plan.Bytes() != 40 {
		t.Errorf("Bytes = %d, want 40", plan.Bytes())
	}
}

func TestSortForUpload(t *testing.T) {
	files := []scan.File{
		{RelPath: "index.html", IsHTML: true},
		{RelPath: "guide/index.html", IsHTML: true},
		{RelPath: "guide/deep/index.html", IsHTML: true},
		{RelPath: "assets/app.js"},
		{RelPath: "assets/style.css"},
		{RelPath: "logo.svg"},
	}
	got := SortForUpload(files)
	var order []string
	for _, f := range got {
		order = append(order, f.RelPath)
	}
	want := []string{
		"assets/app.js", "assets/style.css", "logo.svg",
		"guide/deep/index.html", "guide/index.html", "index.html",
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order = %v, want %v", order, want)
		}
	}
}

func TestPruneCandidates(t *testing.T) {
	plan := Plan{Extra: []Object{
		{Key: "old/a.html"}, {Key: "old/b.html"}, {Key: "dir/"},
	}}
	t.Run("within budget", func(t *testing.T) {
		got, err := PruneCandidates(plan, 2, false)
		if err != nil {
			t.Fatalf("PruneCandidates: %v", err)
		}
		if len(got) != 2 {
			t.Errorf("candidates = %v, want 2 (directory marker dropped)", got)
		}
	})
	t.Run("over budget", func(t *testing.T) {
		if _, err := PruneCandidates(plan, 1, false); err == nil {
			t.Fatal("expected refusal when leftovers exceed local files")
		}
	})
	t.Run("force", func(t *testing.T) {
		got, err := PruneCandidates(plan, 1, true)
		if err != nil || len(got) != 2 {
			t.Fatalf("got (%v, %v), want 2 candidates and no error", got, err)
		}
	})
}
