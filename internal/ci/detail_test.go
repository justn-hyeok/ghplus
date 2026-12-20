package ci

import (
	"encoding/json"

	"os"
	"path/filepath"
	"testing"
)

func TestRunDetail(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	fake := `#!/bin/sh
case "$2:$3" in
 view:6) echo 'not JSON'; exit 0 ;;
 view:7) echo '{"databaseId":null}'; exit 0 ;;
esac
case "$2" in
 */4/jobs*) echo '[{"databaseId":1}]'; echo '[{"databaseId":}]' ;;
 */5/jobs*) echo '[]' ;;
 */3/jobs*) exit 0 ;;
 */2/jobs*) echo '[{"databaseId":1}]'; exit 1 ;;
 */jobs*) test "$3" = --paginate || exit 2
  echo '[{"databaseId":1}]'
  echo '[ ]'
  echo '[{"databaseId":2}]' ;;
 *) echo '{"databaseId":9007199254740993}' ;;
esac`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"1": `{"databaseId":9007199254740993,"jobs":[{"databaseId":1},{"databaseId":2}]}`,
		"5": `{"databaseId":9007199254740993,"jobs":[]}`,
	} {
		v, err := Run("", id, Options{})
		out, e := json.Marshal(v)
		if err != nil || e != nil || string(out) != want {
			t.Fatal(id, string(out), err, e)
		}
	}
	for _, id := range []string{"2", "3", "4", "6", "7"} {
		if v, err := Run("", id, Options{}); err == nil || v != nil {
			t.Fatal("partial result", v, err)
		}
	}
}
