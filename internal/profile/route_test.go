package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRouteStorageErrors(t *testing.T) {
	check := func(err error) {
		t.Helper()
		if err == nil {
			t.Fatal("expected route storage failure")
		}
	}
	t.Setenv("XDG_CONFIG_HOME", "relative")
	check(SetRoute("org", "work"))
	_, err := Routes()
	check(err)
	_, _, err = routedBinding()
	check(err)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err = Add("work", "alice"); err != nil {
		t.Fatal(err)
	}
	dir, _ := routeDir()
	if err = os.Symlink(filepath.Base(dir), dir); err != nil {
		t.Fatal(err)
	}
	check(SetRoute("org", "work"))
	_, _, err = routedBinding()
	check(err)
}
