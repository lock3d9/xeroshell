package commands

import (
	"fmt"
	"os"
)

func Pwd() {
	path, err := os.Getwd()
	if err != nil {
		fmt.Println("fuck, err! \n", err)
		return
	}
	fmt.Println("Path: ", path)
}

func Cd(args []string) {
	if len(args) == 0 {
		fmt.Println("usage: cd <path>")
		return
	}
	err := os.Chdir(args[0])
	if err != nil {
		fmt.Println("fuck, err! \n", err)
	}
}
