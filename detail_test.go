package main

import (
	"bytes"
	"errors"
	"io"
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
	reader, writer := io.Pipe()
	reader.Close()
	defer writer.Close()
	if err := writeRunDetail(writer, "1", ""); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("lost output error", err)
	}
	var out bytes.Buffer
	if err := writeRunDetail(&out, "1", ""); err != nil {
		t.Fatal(err)
	}
	if out.String() != `{"databaseId":9007199254740993,"jobs":[{"databaseId":1},{"databaseId":2}]}`+"\n" {
		t.Fatal(out.String())
	}
	out.Reset()
	if err := writeRunDetail(&out, "5", ""); err != nil || out.String() != `{"databaseId":9007199254740993,"jobs":[]}`+"\n" {
		t.Fatal(out.String(), err)
	}
	for _, id := range []string{"2", "3", "4", "6", "7"} {
		out.Reset()
		if err := writeRunDetail(&out, id, ""); err == nil || out.Len() != 0 {
			t.Fatal("partial result", out.String(), err)
		}
	}
}
