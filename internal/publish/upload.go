package publish

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"sod/internal/scan"
)

// DefaultConcurrency is the number of parallel PUTs.
const DefaultConcurrency = 8

// SortForUpload puts non-HTML files first and HTML last, deepest HTML first,
// so the root index.html is the final object written. That keeps the window
// where new HTML could reference missing assets down to a few objects.
func SortForUpload(files []scan.File) []scan.File {
	out := append([]scan.File(nil), files...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.IsHTML != b.IsHTML {
			return !a.IsHTML
		}
		if da, db := strings.Count(a.RelPath, "/"), strings.Count(b.RelPath, "/"); da != db {
			return da > db
		}
		return a.RelPath < b.RelPath
	})
	return out
}

// Upload writes files concurrently and returns the number of bytes sent.
// It stops handing out new work after the first failure.
func Upload(c Client, files []scan.File, concurrency int) (int64, error) {
	if concurrency <= 0 {
		concurrency = DefaultConcurrency
	}
	jobs := make(chan scan.File)
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
		uploaded int64
	)
	failed := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return firstErr != nil
	}

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range jobs {
				if failed() {
					continue
				}
				if err := putFile(c, f); err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = fmt.Errorf("upload %s: %w", f.RelPath, err)
					}
					mu.Unlock()
					continue
				}
				mu.Lock()
				uploaded += f.Size
				mu.Unlock()
			}
		}()
	}
	for _, f := range files {
		if failed() {
			break
		}
		jobs <- f
	}
	close(jobs)
	wg.Wait()
	return uploaded, firstErr
}

func putFile(c Client, f scan.File) error {
	fh, err := os.Open(f.AbsPath)
	if err != nil {
		return err
	}
	defer fh.Close()
	return c.Put(f.RelPath, fh, f.Size, f.ContentType)
}
