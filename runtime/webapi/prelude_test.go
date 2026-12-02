package webapi

import (
	"strings"
	"testing"
)

// TestPreludeHasNoEngineFallbacks: the prelude is bound in every request VM,
// so the Goja-era fallbacks for Intl (FormatJS), RegExp (regexp-tree) and
// callable Proxies in instanceof must not come back into it.
func TestPreludeHasNoEngineFallbacks(t *testing.T) {
	for _, marker := range []string{"@formatjs/", "regexp-tree", "function installProxyHasInstance(", "host.collator(", "host.stringProperty("} {
		if strings.Contains(preludeSource, marker) {
			t.Errorf("prelude contains %q", marker)
		}
	}
}
