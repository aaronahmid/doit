package cmd

import (
	"doit/todo"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var editPriority int

var editCmd = &cobra.Command{
	Use:     "edit <number> [new text]",
	Aliases: []string{"update"},
	Short:   "Change an item's text or priority",
	Long: `Change an item's text, its priority, or both:

  doit edit 2 "buy oat milk"
  doit edit 2 -p 1`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		n, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("%q is not a valid item number", args[0])
		}
		newText := strings.TrimSpace(strings.Join(args[1:], " "))
		priSet := cmd.Flags().Changed("priority")
		if newText == "" && !priSet {
			return fmt.Errorf("give new text, a new priority with -p, or both")
		}

		items, err := todo.ReadItems(dataFile)
		if err != nil {
			return err
		}
		idx, err := todo.Index(items, n)
		if err != nil {
			return err
		}

		if newText != "" {
			items[idx].Text = newText
		}
		if priSet {
			items[idx].SetPriority(editPriority)
		}

		if err := todo.SaveItems(dataFile, items); err != nil {
			return err
		}
		fmt.Printf("%d. %q updated\n", n, items[idx].Text)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(editCmd)
	editCmd.Flags().IntVarP(&editPriority, "priority", "p", 2, "new priority: 1 (high), 2 (normal) or 3 (low)")
}
