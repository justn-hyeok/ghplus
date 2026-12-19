package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkProfileLogin(b *testing.B) {
	for _, n := range []int{1, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.Setenv("XDG_CONFIG_HOME", b.TempDir())
			dir, err := profileDir()
			if err != nil {
				b.Fatal(err)
			}
			if err := os.MkdirAll(dir, 0700); err != nil {
				b.Fatal(err)
			}
			for i := 0; i < n; i++ {
				if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("p%04d", i)), []byte("alice\n"), 0600); err != nil {
					b.Fatal(err)
				}
			}
			target := fmt.Sprintf("p%04d", n/2)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if login, err := profileLogin(target); err != nil || login != "alice" {
					b.Fatal(login, err)
				}
			}
		})
	}
}
