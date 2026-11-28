package shell

import (
	"errors"
	"fmt"
	"io"

	"github.com/chzyer/readline"
)

func HandleError(err error) bool {
	switch {
	case errors.Is(err, readline.ErrInterrupt):
		fmt.Println("\033[33m[warn]\033[0m | input interrupted")
		return false

	case errors.Is(err, io.EOF):
		fmt.Println("\033[32m[info]\033[0m | goodbye!")
		return true

	default:
		fmt.Printf("\033[31m[error]\033[0m %v\n", err)
		return true
	}
}
