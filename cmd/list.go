package cmd

import (
	"doit/todo"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var (
	listDone bool
	listAll  bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List todo items",
	Long: `List todo items. By default only items that are not done are shown.

  doit list          # items still to do
  doit list --done   # finished items
  doit list --all    # everything`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		items, err := todo.ReadItems(dataFile)
		if err != nil {
			return err
		}

		todo.Sort(items)

		w := tabwriter.NewWriter(os.Stdout, 3, 0, 1, ' ', 0)
		shown := 0
		for _, i := range items {
			if listAll || i.Done == listDone {
				fmt.Fprintln(w, i.Label()+"\t"+i.PrettyDone()+"\t"+i.PrettyP()+"\t"+i.Text)
				shown++
			}
		}
		w.Flush()

		if shown == 0 {
			fmt.Println("Nothing to show.")
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().BoolVar(&listDone, "done", false, "show only items that are done")
	listCmd.Flags().BoolVar(&listAll, "all", false, "show all items")
}
