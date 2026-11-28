package commands

import (
	"fmt"
	"os"
)

var Builtins map[string]func([]string)

func init() {
	Builtins = map[string]func([]string){
		"cd": Cd,

		"pwd": func(s []string) {
			Pwd()
		},

		"history": func(s []string) {
			History()
		},

		"hello": func(s []string) {
			fmt.Println("hello")
		},

		"help": func(s []string) {
			Help_Command()
		},

		"exit": func(s []string) {
			os.Exit(0)
		},

		"clear": func(s []string) {
			Clear()
		},

		"ls": func(s []string) {
			LsFunc()
		},
	}
}

func Execute(command string, args []string) {
	// switch command {
	// case "help":
	// 	fmt.Println("Available commands")
	// case "hello":
	// 	fmt.Println("Hello!")
	// case "pwd":
	// 	Pwd()
	// case "history":
	// 	History()
	// case "cd":
	// 	Cd(args)
	// case "exit":
	// 	fmt.Println("bye bye!")
	// 	os.Exit(0)
	// default:
	// 	External(command, args)
	// }
	//
	handler, exists := Builtins[command]
	if exists {
		handler(args)
	} else {
		External(command, args)
	}
}

func GetBuiltins() []string {
	var names []string
	for name := range Builtins {
		names = append(names, name)
	}
	return names
}
