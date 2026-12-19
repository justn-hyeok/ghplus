package agent

import (
	"bytes"
	"embed"
	"errors"
	"os"
	"path/filepath"
)

//go:embed SKILL.md
var skills embed.FS

func Install(target string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return "", errors.New("agent install requires an absolute home directory")
	}
	dir := filepath.Join(home, "."+target, "skills", "ghplus")
	path := filepath.Join(dir, "SKILL.md")
	err = os.CopyFS(dir, skills)
	if errors.Is(err, os.ErrExist) {
		skill, _ := skills.ReadFile("SKILL.md")
		info, e := os.Lstat(path)
		if e == nil && info.Mode().IsRegular() && info.Size() == int64(len(skill)) {
			if existing, e := os.ReadFile(path); e == nil && bytes.Equal(existing, skill) {
				return path, nil
			}
		}
		return "", errors.New("existing skill differs; review it before installing")
	}
	return path, err
}
