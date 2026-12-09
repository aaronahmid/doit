package cmd

import (
	"doit/todo"
	"fmt"

	"github.com/spf13/cobra"
)

var clearAll bool

var clearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Remove finished items (or every item with --all)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		items, err := todo.ReadItems(dataFile)
		if err != nil {
			return err
		}

		kept := []todo.Item{}
		if !clearAll {
			for _, i := range items {
				if !i.Done {
					kept = append(kept, i)
				}
			}
		}

		if err := todo.SaveItems(dataFile, kept); err != nil {
			return err
		}
		fmt.Printf("Removed %d item(s)\n", len(items)-len(kept))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(clearCmd)
	clearCmd.Flags().BoolVar(&clearAll, "all", false, "remove every item, not only finished ones")
}
