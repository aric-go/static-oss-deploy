package scan

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
)

// maxBaseCheckBytes bounds how much of index.html is inspected.
const maxBaseCheckBytes = 512 << 10

// Go's regexp has no lookahead, so the slash run is captured and inspected:
// a run of one slash is root absolute, "//" is protocol relative.
var absoluteRef = regexp.MustCompile(`(?i)(?:src|href)\s*=\s*["'](/+)`)

// CheckAbsoluteRefs counts root-absolute references (src="/x", href="/x") in
// the root index.html. A site served under a sub-path needs a matching base,
// otherwise those assets 404. A missing index.html is not an error.
func CheckAbsoluteRefs(root string) (int, error) {
	f, err := os.Open(filepath.Join(root, "index.html"))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxBaseCheckBytes))
	if err != nil {
		return 0, err
	}
	count := 0
	for _, m := range absoluteRef.FindAllSubmatchIndex(data, -1) {
		if m[3]-m[2] == 1 {
			count++
		}
	}
	return count, nil
}
