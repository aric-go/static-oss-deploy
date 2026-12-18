// Package scan walks a local dist directory and describes every file that
// should be published.
package scan

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// File is one local file ready to be uploaded.
type File struct {
	RelPath     string // slash separated, relative to the dist root
	AbsPath     string
	Size        int64
	MD5         string
	ContentType string
	KnownType   bool // false when the extension is not in the MIME table
	IsHTML      bool
}

// Result is the outcome of scanning a dist directory.
type Result struct {
	Files    []File
	Symlinks []string // skipped, reported to the user
}

// Matcher reports whether a relative path is excluded.
type Matcher func(rel string) bool

// NewMatcher compiles exclude globs; "**" crosses directories, "*" does not.
func NewMatcher(patterns []string) (Matcher, error) {
	var regs []*regexp.Regexp
	for _, p := range patterns {
		if strings.TrimSpace(p) == "" {
			continue
		}
		re, err := globToRegexp(p)
		if err != nil {
			return nil, err
		}
		regs = append(regs, re)
	}
	return func(rel string) bool {
		for _, re := range regs {
			if re.MatchString(rel) {
				return true
			}
		}
		return false
	}, nil
}

func globToRegexp(pattern string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; c {
		case '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				i++
				if i+1 < len(pattern) && pattern[i+1] == '/' {
					i++
					b.WriteString("(?:.*/)?")
				} else {
					b.WriteString(".*")
				}
				continue
			}
			b.WriteString("[^/]*")
		case '?':
			b.WriteString("[^/]")
		case '\\':
			if i+1 < len(pattern) {
				i++
				b.WriteString(regexp.QuoteMeta(string(pattern[i])))
			}
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil, fmt.Errorf("invalid exclude pattern %q: %w", pattern, err)
	}
	return re, nil
}

// Dir walks root and returns the files that are not excluded.
func Dir(root string, exclude Matcher) (Result, error) {
	var res Result
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			res.Symlinks = append(res.Symlinks, rel)
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if exclude != nil && exclude(rel) {
			return nil
		}

		abs := filepath.Join(root, filepath.FromSlash(rel))
		sum, size, err := fileMD5(abs)
		if err != nil {
			return err
		}
		ct, known := ContentType(rel)
		res.Files = append(res.Files, File{
			RelPath:     rel,
			AbsPath:     abs,
			Size:        size,
			MD5:         sum,
			ContentType: ct,
			KnownType:   known,
			IsHTML:      isHTML(rel),
		})
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return res, nil
}

func fileMD5(p string) (string, int64, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := md5.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func isHTML(rel string) bool {
	switch strings.ToLower(path.Ext(rel)) {
	case ".html", ".htm":
		return true
	}
	return false
}

var mimeTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".htm":   "text/html; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".mjs":   "text/javascript; charset=utf-8",
	".json":  "application/json; charset=utf-8",
	".map":   "application/json; charset=utf-8",
	".svg":   "image/svg+xml; charset=utf-8",
	".xml":   "application/xml; charset=utf-8",
	".txt":   "text/plain; charset=utf-8",
	".md":    "text/plain; charset=utf-8",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".gif":   "image/gif",
	".webp":  "image/webp",
	".avif":  "image/avif",
	".ico":   "image/x-icon",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".ttf":   "font/ttf",
	".otf":   "font/otf",
	".eot":   "application/vnd.ms-fontobject",
	".pdf":   "application/pdf",
	".wasm":  "application/wasm",
	".mp4":   "video/mp4",
	".webm":  "video/webm",
	".mp3":   "audio/mpeg",
	".zip":   "application/zip",
}

// ContentType maps an extension to a Content-Type; known is false when the
// extension is missing from the table.
func ContentType(rel string) (ct string, known bool) {
	if v, ok := mimeTypes[strings.ToLower(path.Ext(rel))]; ok {
		return v, true
	}
	return "application/octet-stream", false
}
