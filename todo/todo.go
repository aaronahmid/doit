package todo

import (
	"fmt"
	"os"
	"encoding/json"
)

func SaveItems(filename string, items []Item) error {
	b, err := json.Marshal(items)

	if err != nil {
		return err
	}

	err = os.WriteFile(filename, b, 0644)

	if err != nil {
		return err
	}

	fmt.Println(string(b))

	return nil
}

func ReadItems(filename string) ([]Item, error) {
	b, err := os.ReadFile(filename)

	var items []Item

	if err := json.Unmarshal(b, &items); err != nil {
		return []Item{}, err
	}
	return items, err
}

type Item struct {
	Text string
}