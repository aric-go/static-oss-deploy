package publish

import (
	"sort"
	"strings"

	"sod/internal/scan"
)

// Plan is the diff between local files and the remote site.
type Plan struct {
	Added     []scan.File
	Changed   []scan.File
	Unchanged []scan.File
	Extra     []Object
}

// UploadFiles returns added + changed files in upload order.
func (p Plan) UploadFiles() []scan.File {
	files := make([]scan.File, 0, len(p.Added)+len(p.Changed))
	files = append(files, p.Added...)
	files = append(files, p.Changed...)
	return SortForUpload(files)
}

// Bytes sums the size of files that will be uploaded.
func (p Plan) Bytes() int64 {
	var total int64
	for _, f := range p.Added {
		total += f.Size
	}
	for _, f := range p.Changed {
		total += f.Size
	}
	return total
}

// BuildPlan compares local files with remote objects (keys relative to prefix).
func BuildPlan(files []scan.File, remote []Object) Plan {
	remoteByKey := make(map[string]Object, len(remote))
	for _, o := range remote {
		remoteByKey[o.Key] = o
	}

	var plan Plan
	local := make(map[string]struct{}, len(files))
	for _, f := range files {
		local[f.RelPath] = struct{}{}
		o, ok := remoteByKey[f.RelPath]
		switch {
		case !ok:
			plan.Added = append(plan.Added, f)
		case SameContent(f, o):
			plan.Unchanged = append(plan.Unchanged, f)
		default:
			plan.Changed = append(plan.Changed, f)
		}
	}
	for _, o := range remote {
		if _, ok := local[o.Key]; !ok {
			plan.Extra = append(plan.Extra, o)
		}
	}
	sort.Slice(plan.Extra, func(i, j int) bool { return plan.Extra[i].Key < plan.Extra[j].Key })
	return plan
}

// SameContent reports whether the remote object already holds the local bytes.
// ETag equals MD5 only for single-part uploads; anything else falls back to size.
func SameContent(f scan.File, o Object) bool {
	etag := strings.ToLower(strings.Trim(o.ETag, `"`))
	if len(etag) == 32 && isHex(etag) {
		return etag == f.MD5
	}
	return o.Size == f.Size
}

func isHex(s string) bool {
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}
