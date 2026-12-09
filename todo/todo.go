package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Item struct {
	Text     string
	Priority int
	Done     bool
	position int
}

func SaveItems(filename string, items []Item) error {
	b, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, b, 0644)
}

func ReadItems(filename string) ([]Item, error) {
	b, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		return []Item{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return []Item{}, nil
	}

	var items []Item
	if err := json.Unmarshal(b, &items); err != nil {
		return nil, err
	}
	for i := range items {
		items[i].position = i + 1
	}
	return items, nil
}

func (i *Item) SetPriority(p int) {
	switch p {
	case 1, 2, 3:
		i.Priority = p
	default:
		i.Priority = 2
	}
}

func (i *Item) PrettyP() string {
	switch i.Priority {
	case 1:
		return "(1)"
	case 3:
		return "(3)"
	default:
		return "   "
	}
}

func (i *Item) PrettyDone() string {
	if i.Done {
		return "[x]"
	}
	return "[ ]"
}

func (i *Item) Label() string {
	return fmt.Sprintf("%d.", i.position)
}

func (i *Item) Position() int {
	return i.position
}

type ByPri []Item

func (s ByPri) Len() int      { return len(s) }
func (s ByPri) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s ByPri) Less(i, j int) bool {
	if s[i].Done != s[j].Done {
		return !s[i].Done
	}
	if s[i].Priority != s[j].Priority {
		return s[i].Priority < s[j].Priority
	}
	return s[i].position < s[j].position
}

func Sort(items []Item) {
	sort.Sort(ByPri(items))
}

func Index(items []Item, n int) (int, error) {
	if n < 1 || n > len(items) {
		return 0, fmt.Errorf("%d is not a valid item number (have %d items)", n, len(items))
	}
	return n - 1, nil
}

func Remove(items []Item, idx int) []Item {
	return append(items[:idx], items[idx+1:]...)
}
