package publish

import "testing"

func TestOSSClientKey(t *testing.T) {
	c := &OSSClient{prefix: "apps/gh_pages/my-docs/"}
	if got := c.key("index.html"); got != "apps/gh_pages/my-docs/index.html" {
		t.Errorf("key = %q", got)
	}
	if got := c.key("a/b.css"); got != "apps/gh_pages/my-docs/a/b.css" {
		t.Errorf("key = %q", got)
	}
}
