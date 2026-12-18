package publish

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"sod/internal/scan"
)

type fakeClient struct {
	mu     sync.Mutex
	puts   map[string]string
	failOn string
}

func (f *fakeClient) List(string) ([]Object, error) { return nil, nil }

func (f *fakeClient) Put(key string, r io.Reader, size int64, contentType string) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	if key == f.failOn {
		return errors.New("boom")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.puts == nil {
		f.puts = map[string]string{}
	}
	f.puts[key] = string(data)
	return nil
}

func (f *fakeClient) Delete(string) error { return nil }

func newTempFiles(t *testing.T, bodies map[string]string) []scan.File {
	t.Helper()
	root := t.TempDir()
	var files []scan.File
	for rel, body := range bodies {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
		files = append(files, scan.File{RelPath: rel, AbsPath: p, Size: int64(len(body))})
	}
	return files
}

func TestUpload(t *testing.T) {
	files := newTempFiles(t, map[string]string{
		"index.html":       "<html>",
		"assets/app.js":    "console.log(1)",
		"assets/style.css": "body{}",
	})
	c := &fakeClient{}
	bytes, err := Upload(c, files, 3)
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if want := int64(len("<html>") + len("console.log(1)") + len("body{}")); bytes != want {
		t.Errorf("bytes = %d, want %d", bytes, want)
	}
	if len(c.puts) != 3 {
		t.Errorf("uploaded %d objects, want 3", len(c.puts))
	}
	if c.puts["index.html"] != "<html>" {
		t.Errorf("index.html content = %q", c.puts["index.html"])
	}
}

func TestUploadStopsOnError(t *testing.T) {
	files := newTempFiles(t, map[string]string{
		"a.txt": "a",
		"b.txt": "b",
	})
	c := &fakeClient{failOn: "a.txt"}
	if _, err := Upload(c, SortForUpload(files), 1); err == nil {
		t.Fatal("Upload returned nil error despite a failing PUT")
	}
}
