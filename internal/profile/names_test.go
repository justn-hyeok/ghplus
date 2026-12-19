package profile

import (
	"regexp"
	"strings"
	"testing"
)

func FuzzNames(f *testing.F) {
	profile := regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	login := regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,99}$`)
	for _, s := range []string{"", "../home", "work.local", "a\tb", "a\n", "한글", "a\x00b", "a_b-c", strings.Repeat("a", 64), strings.Repeat("a", 65), strings.Repeat("b", 100), strings.Repeat("b", 101)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if ValidName(s) != profile.MatchString(s) || ValidLogin(s) != login.MatchString(s) {
			t.Fatalf("unexpected name validation: %q", s)
		}
	})
}
