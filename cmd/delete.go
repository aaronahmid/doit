package cmd

import (
	"doit/todo"
	"fmt"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:     "delete <number>...",
	Aliases: []string{"rm", "remove"},
	Short:   "Delete items from the list",
	Args:    cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		items, err := todo.ReadItems(dataFile)
		if err != nil {
			return err
		}
		nums, err := parseItemNumbers(args)
		if err != nil {
			return err
		}

		for _, n := range nums {
			if _, err := todo.Index(items, n); err != nil {
				return err
			}
		}

		var removed []string
		for k := len(nums) - 1; k >= 0; k-- {
			idx := nums[k] - 1
			removed = append(removed, items[idx].Text)
			items = todo.Remove(items, idx)
		}

		if err := todo.SaveItems(dataFile, items); err != nil {
			return err
		}
		for _, text := range removed {
			fmt.Printf("Deleted %q\n", text)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
