package cmd

import (
	"doit/todo"
	"fmt"

	"github.com/spf13/cobra"
)

var priority int

func addRun(cmd *cobra.Command, args []string) error {
	items, err := todo.ReadItems(dataFile)
	if err != nil {
		return err
	}

	for _, arg := range args {
		item := todo.Item{Text: arg}
		item.SetPriority(priority)
		items = append(items, item)
	}

	if err := todo.SaveItems(dataFile, items); err != nil {
		return err
	}
	fmt.Printf("Added %d item(s)\n", len(args))
	return nil
}

var addCmd = &cobra.Command{
	Use:   "add <text>...",
	Short: "Add one or more items to the list",
	Long: `Add one or more items to the list. Each argument becomes one item:

  doit add "buy milk" "call mum" -p 1`,
	Args: cobra.MinimumNArgs(1),
	RunE: addRun,
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().IntVarP(&priority, "priority", "p", 2, "priority: 1 (high), 2 (normal) or 3 (low)")
}
