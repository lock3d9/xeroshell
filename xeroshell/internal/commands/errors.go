package commands

import (
	"errors"
	"fmt"
	"os/exec"
)

func HandleError(command string, err error) {
	if errors.Is(err, exec.ErrNotFound) {
		fmt.Printf("\033[31m[error]\033[0m unknown command: %s\n", command)
		return
	}

	fmt.Printf("\033[31m[error]\033[0m %v\n", err)
}
