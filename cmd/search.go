package cmd

import (
	"doit/todo"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:     "search <term>",
	Aliases: []string{"find"},
	Short:   "Find items whose text contains a term (case ignored)",
	Args:    cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		items, err := todo.ReadItems(dataFile)
		if err != nil {
			return err
		}
		term := strings.ToLower(strings.Join(args, " "))

		todo.Sort(items)
		found := 0
		for _, i := range items {
			if strings.Contains(strings.ToLower(i.Text), term) {
				fmt.Println(i.Label(), i.PrettyDone(), i.PrettyP(), i.Text)
				found++
			}
		}
		if found == 0 {
			fmt.Println("No matching items.")
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
