package shell

import "github.com/chzyer/readline"

func NewInput() (*readline.Instance, error) {
	var items []readline.PrefixCompleterInterface
	seen := make(map[string]bool)

	for _, name := range ScanCommands() {
		if seen[name] {
			continue
		}

		seen[name] = true
		items = append(items, readline.PcItem(name))
	}

	return readline.NewEx(&readline.Config{
		Prompt:       "λ ",
		HistoryLimit: 1000,
		AutoComplete: readline.NewPrefixCompleter(items...),
	})
}
