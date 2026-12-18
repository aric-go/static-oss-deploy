package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestContentType(t *testing.T) {
	tests := []struct {
		rel   string
		want  string
		known bool
	}{
		{"index.html", "text/html; charset=utf-8", true},
		{"a/b.htm", "text/html; charset=utf-8", true},
		{"assets/app.css", "text/css; charset=utf-8", true},
		{"assets/app-8f2c.js", "text/javascript; charset=utf-8", true},
		{"assets/app.mjs", "text/javascript; charset=utf-8", true},
		{"search.json", "application/json; charset=utf-8", true},
		{"assets/app.js.map", "application/json; charset=utf-8", true},
		{"logo.svg", "image/svg+xml; charset=utf-8", true},
		{"sitemap.xml", "application/xml; charset=utf-8", true},
		{"robots.txt", "text/plain; charset=utf-8", true},
		{"readme.md", "text/plain; charset=utf-8", true},
		{"img/a.png", "image/png", true},
		{"img/a.JPG", "image/jpeg", true},
		{"img/a.webp", "image/webp", true},
		{"fonts/a.woff2", "font/woff2", true},
		{"fonts/a.ttf", "font/ttf", true},
		{"a.pdf", "application/pdf", true},
		{"a.wasm", "application/wasm", true},
		{"a.zip", "application/zip", true},
		{"LICENSE", "application/octet-stream", false},
		{"a.unknownext", "application/octet-stream", false},
	}
	for _, tt := range tests {
		ct, known := ContentType(tt.rel)
		if ct != tt.want || known != tt.known {
			t.Errorf("ContentType(%q) = (%q, %v), want (%q, %v)", tt.rel, ct, known, tt.want, tt.known)
		}
	}
}

func TestNewMatcher(t *testing.T) {
	m, err := NewMatcher([]string{"**/*.map", "**/.DS_Store"})
	if err != nil {
		t.Fatalf("NewMatcher: %v", err)
	}
	tests := []struct {
		rel  string
		want bool
	}{
		{"app.js.map", true},
		{"assets/app.js.map", true},
		{"a/b/c/app.js.map", true},
		{".DS_Store", true},
		{"a/.DS_Store", true},
		{"app.js", false},
		{"map/app.json", false},
		{"a/.nojekyll", false},
	}
	for _, tt := range tests {
		if got := m(tt.rel); got != tt.want {
			t.Errorf("matcher(%q) = %v, want %v", tt.rel, got, tt.want)
		}
	}
}

func TestDir(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"index.html":           "<html></html>",
		"assets/app.js":        "console.log(1)",
		"assets/app.js.map":    "{}",
		"guide/index.html":     "<html></html>",
		".DS_Store":            "junk",
		".nojekyll":            "",
		"assets/fonts/a.woff2": "font",
	}
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	// symlinks are skipped, not followed
	if err := os.Symlink(filepath.Join(root, "index.html"), filepath.Join(root, "link.html")); err != nil {
		t.Logf("symlink not supported: %v", err)
	}

	m, err := NewMatcher([]string{"**/*.map", "**/.DS_Store"})
	if err != nil {
		t.Fatalf("NewMatcher: %v", err)
	}
	res, err := Dir(root, m)
	if err != nil {
		t.Fatalf("Dir: %v", err)
	}

	got := map[string]File{}
	for _, f := range res.Files {
		got[f.RelPath] = f
	}
	for _, want := range []string{"index.html", "assets/app.js", "guide/index.html", ".nojekyll", "assets/fonts/a.woff2"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing file %q in scan result %v", want, keys(got))
		}
	}
	for _, unwanted := range []string{"assets/app.js.map", ".DS_Store", "link.html"} {
		if _, ok := got[unwanted]; ok {
			t.Errorf("unexpected file %q in scan result", unwanted)
		}
	}
	if f := got["index.html"]; !f.IsHTML {
		t.Error("index.html should be flagged as HTML")
	}
	if f := got["assets/app.js"]; f.IsHTML {
		t.Error("app.js should not be flagged as HTML")
	}
	if f := got["index.html"]; f.MD5 != "5b1f5d1b0f5c5c6c5b1f5d1b0f5c5c6c" && len(f.MD5) != 32 {
		t.Errorf("MD5 = %q, want 32 hex chars", f.MD5)
	}
	if f := got[".nojekyll"]; f.KnownType {
		t.Error(".nojekyll should be an unknown type")
	}
}

func keys(m map[string]File) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestCheckAbsoluteRefs(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"relative", `<script src="./assets/a.js"></script><link href="assets/a.css">`, 0},
		{"absolute", `<script src="/assets/a.js"></script>`, 1},
		{"mixed", `<img src="/a.png"><a href="./b.html">b</a><a href="/c/">c</a>`, 2},
		{"protocol relative", `<script src="//cdn.example.com/a.js"></script>`, 0},
		{"single quotes", `<link href='/a.css'>`, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "index.html"), []byte(tt.body), 0o644); err != nil {
				t.Fatalf("write: %v", err)
			}
			got, err := CheckAbsoluteRefs(root)
			if err != nil {
				t.Fatalf("CheckAbsoluteRefs: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}

	t.Run("no index", func(t *testing.T) {
		got, err := CheckAbsoluteRefs(t.TempDir())
		if err != nil || got != 0 {
			t.Fatalf("got (%d, %v), want (0, nil)", got, err)
		}
	})
}
