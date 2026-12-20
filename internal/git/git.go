package git

import (
	"os"
	"os/exec"
	"runtime"
)

func Command(args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Path = gitExecutable(runtime.GOOS, cmd.Path, "/var/db/xcode_select_link/usr/bin/git")
	return cmd
}

func gitExecutable(goos, path, developerGit string) string {
	// Skip Apple's launcher only when the default toolchain is selected.
	if goos == "darwin" && path == "/usr/bin/git" && os.Getenv("DEVELOPER_DIR") == "" && os.Getenv("TOOLCHAINS") == "" {
		if selected, err := exec.LookPath(developerGit); err == nil {
			return selected
		}
	}
	return path
}
