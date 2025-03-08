/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"doit/todo"
	"fmt"
	"log"

	"github.com/spf13/cobra"
)


func addRun(cmd *cobra.Command, args []string){

	items, err := todo.ReadItems("/home/krumitz/projects/clis/github.com/aaronahmid/doit/todo_entries.json")

	if err != nil {
		log.Printf("%v", err)
	}

	for _, arg := range args {
		items = append(items, todo.Item{Text:arg})
	}

	err = todo.SaveItems("todo_entries.json", items)

	if err != nil {
		fmt.Errorf("%v", err)
	}
}

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "adds a new task/entry to the list",
	Long: `adds a new task/entry to the list`,
	Run: addRun,
}

func init() {
	rootCmd.AddCommand(addCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// addCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// addCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
