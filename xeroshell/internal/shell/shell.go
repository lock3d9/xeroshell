package shell

import (
	"fmt"
	"os"
	"xeroshell/internal/commands"
	"xeroshell/internal/parser"
)

func Run() {
	rl, err := NewInput()
	if err != nil {
		fmt.Println(err)
		return
	}

	defer rl.Close()
	for {

		path, _ := os.Getwd()
		rl.SetPrompt(path + " λ ")
		text, err := rl.Readline()
		if err != nil {
			if HandleError(err) {
				break
			}

			continue
		}
		commands.AddHistory(text)
		command, args := parser.Parse(text)
		commands.Execute(command, args)
	}
}
