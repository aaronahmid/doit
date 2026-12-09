package cmd

import (
	"doit/todo"
	"fmt"

	"github.com/spf13/cobra"
)

func setDone(args []string, done bool) error {
	items, err := todo.ReadItems(dataFile)
	if err != nil {
		return err
	}
	nums, err := parseItemNumbers(args)
	if err != nil {
		return err
	}

	for _, n := range nums {
		idx, err := todo.Index(items, n)
		if err != nil {
			return err
		}
		items[idx].Done = done
	}

	if err := todo.SaveItems(dataFile, items); err != nil {
		return err
	}

	state := "done"
	if !done {
		state = "not done"
	}
	for _, n := range nums {
		fmt.Printf("%d. %q marked %s\n", n, items[n-1].Text, state)
	}
	return nil
}

var doneCmd = &cobra.Command{
	Use:     "done <number>...",
	Aliases: []string{"do", "complete"},
	Short:   "Mark items as done",
	Args:    cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setDone(args, true)
	},
}

var undoneCmd = &cobra.Command{
	Use:   "undone <number>...",
	Short: "Mark items as not done",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setDone(args, false)
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
	rootCmd.AddCommand(undoneCmd)
}
