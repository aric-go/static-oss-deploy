package publish

import (
	"fmt"
	"strings"
)

// PruneCandidates returns the objects that --prune would delete. The delete
// set is always "remote minus local": there is no way to name a path by hand.
// When leftovers outnumber local files the prefix or dist is almost certainly
// wrong, so the call refuses unless force is set.
func PruneCandidates(plan Plan, localCount int, force bool) ([]Object, error) {
	var out []Object
	for _, o := range plan.Extra {
		if strings.HasSuffix(o.Key, "/") {
			continue
		}
		out = append(out, o)
	}
	if !force && len(out) > localCount {
		return nil, fmt.Errorf("refusing to delete %d objects: more leftovers than local files (%d); verify oss prefix and dist, or pass --force", len(out), localCount)
	}
	return out, nil
}

// Prune deletes the given objects one by one.
func Prune(c Client, objects []Object) error {
	for _, o := range objects {
		if err := c.Delete(o.Key); err != nil {
			return fmt.Errorf("delete %s: %w", o.Key, err)
		}
	}
	return nil
}
