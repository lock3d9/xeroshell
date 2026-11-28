package shell

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"xeroshell/internal/commands"
)

func ScanCommands() []string {
	found := make(map[string]bool)
	var commandss []string

	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, file := range files {
			if file.IsDir() {
				continue
			}

			name := file.Name()

			if runtime.GOOS == "windows" {
				ext := strings.ToLower(filepath.Ext(name))

				if ext != ".exe" && ext != ".com" {
					continue
				}

				name = strings.TrimSuffix(name, filepath.Ext(name))
			} else {
				info, err := file.Info()

				if err != nil || info.Mode().Perm()&0111 == 0 {
					continue
				}
			}

			if found[name] {
				continue
			}

			if _, err := exec.LookPath(name); err != nil {
				continue
			}

			found[name] = true
			commandss = append(commandss, name)
			for _, name := range commands.GetBuiltins() {
				found[name] = true
				commandss = append(commandss, name)
			}
		}
	}

	sort.Strings(commandss)
	return commandss
}
