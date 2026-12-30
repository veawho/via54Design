package prompt

import "testing"

func TestNegativeBankIncludesSOTA2026Platforms(t *testing.T) {
	for _, plat := range []string{"flux2", "wan22", "qwen_image", "ltx2"} {
		terms, ok := NegativeBank[plat]
		if !ok || len(terms) == 0 {
			t.Fatalf("NegativeBank missing non-empty entry for %q", plat)
		}
	}
}
