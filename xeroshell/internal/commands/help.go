package commands

import (
	"fmt"
	"sort"
)

func Help_Command() {
	names := GetBuiltins()
	sort.Strings(names)

	fmt.Println("available commands")
	fmt.Println("--------------------------------")

	for _, name := range names {
		fmt.Printf("	%s\n", name)
	}
	fmt.Println("	exit")
}
