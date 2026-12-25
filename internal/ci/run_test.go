package ci

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ghplus/internal/gh"
)

func TestWait(t *testing.T) {
	old := pollInterval
	pollInterval = time.Millisecond
	defer func() { pollInterval = old }()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("POLLS", filepath.Join(dir, "polls"))
	// Reject anything but the single run query so a return to gh run watch fails here.
	fake := `#!/bin/sh
test "$1" = api || exit 2
echo >> "$POLLS"
case "$2" in
 */runs/1) n=0; while read -r _; do n=$((n+1)); done < "$POLLS"
  if test $n -lt 3; then echo '{"status":"in_progress"}'; else echo '{"status":"completed"}'; fi ;;
 */runs/2) echo '{"status":"queued"}' ;;
 */runs/3) /bin/sleep 6; exit 1 ;;
 */runs/4) echo '{"status":null}' ;;
 *) exit 1 ;;
esac`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id      string
		timeout time.Duration
		want    error
	}{
		{"1", 0, nil},
		{"2", 300 * time.Millisecond, ErrTimeout}, // Still queued at the deadline.
		{"3", 300 * time.Millisecond, ErrTimeout}, // A child of gh hangs.
		{"4", 0, gh.ErrData},
		{"5", time.Minute, gh.ErrQuery},
	} {
		start := time.Now()
		if err := wait("", tc.id, tc.timeout); !errors.Is(err, tc.want) {
			t.Errorf("run %s: got %v, want %v", tc.id, err, tc.want)
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Errorf("run %s: returned after %v", tc.id, elapsed)
		}
	}
}
