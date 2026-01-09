// Package prompt provides interactive prompts for ticket selection.
package prompt

import (
	"fmt"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/ticket-helpers/tkh/internal/tk"
)

// SelectTicket displays a single-select picklist of tickets and returns the selected ID.
// If excludeID is provided, that ticket is excluded from the list.
func SelectTicket(tickets []tk.Ticket, label string, excludeID string) (string, error) {
	if len(tickets) == 0 {
		return "", fmt.Errorf("no tickets available")
	}

	// Filter out excluded ID
	var filtered []tk.Ticket
	for _, t := range tickets {
		if t.ID != excludeID {
			filtered = append(filtered, t)
		}
	}

	if len(filtered) == 0 {
		return "", fmt.Errorf("no tickets available after filtering")
	}

	// Build display items
	items := make([]string, len(filtered))
	for i, t := range filtered {
		items[i] = fmt.Sprintf("%s - %s", t.ID, t.Title)
	}

	prompt := promptui.Select{
		Label: label,
		Items: items,
		Size:  15,
		Searcher: func(input string, index int) bool {
			item := strings.ToLower(items[index])
			input = strings.ToLower(input)
			return strings.Contains(item, input)
		},
	}

	idx, _, err := prompt.Run()
	if err != nil {
		return "", err
	}

	return filtered[idx].ID, nil
}

// SelectMultipleTickets displays a multi-select picklist and returns selected IDs.
// Uses a toggle selection interface.
func SelectMultipleTickets(tickets []tk.Ticket, label string, excludeID string) ([]string, error) {
	if len(tickets) == 0 {
		return nil, fmt.Errorf("no tickets available")
	}

	// Filter out excluded ID
	var filtered []tk.Ticket
	for _, t := range tickets {
		if t.ID != excludeID {
			filtered = append(filtered, t)
		}
	}

	if len(filtered) == 0 {
		return nil, fmt.Errorf("no tickets available after filtering")
	}

	// Track selected items
	selected := make(map[int]bool)

	for {
		// Build display items with selection markers
		items := make([]string, len(filtered)+1)
		for i, t := range filtered {
			marker := "[ ]"
			if selected[i] {
				marker = "[x]"
			}
			items[i] = fmt.Sprintf("%s %s - %s", marker, t.ID, t.Title)
		}
		items[len(filtered)] = ">>> Done - confirm selection <<<"

		prompt := promptui.Select{
			Label: label,
			Items: items,
			Size:  15,
			Searcher: func(input string, index int) bool {
				if index == len(filtered) {
					return strings.Contains("done confirm", strings.ToLower(input))
				}
				item := strings.ToLower(items[index])
				input = strings.ToLower(input)
				return strings.Contains(item, input)
			},
		}

		idx, _, err := prompt.Run()
		if err != nil {
			return nil, err
		}

		// Done selected
		if idx == len(filtered) {
			break
		}

		// Toggle selection
		selected[idx] = !selected[idx]
	}

	// Collect selected IDs
	var result []string
	for i, t := range filtered {
		if selected[i] {
			result = append(result, t.ID)
		}
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no tickets selected")
	}

	return result, nil
}

// SelectFromStrings displays a single-select picklist from string options.
func SelectFromStrings(items []string, label string) (string, error) {
	if len(items) == 0 {
		return "", fmt.Errorf("no options available")
	}

	prompt := promptui.Select{
		Label: label,
		Items: items,
		Size:  10,
	}

	_, result, err := prompt.Run()
	return result, err
}

// PromptString prompts for text input.
func PromptString(label string, defaultVal string) (string, error) {
	prompt := promptui.Prompt{
		Label:   label,
		Default: defaultVal,
	}
	return prompt.Run()
}

// PromptStringOptional prompts for optional text input (can be empty).
func PromptStringOptional(label string) (string, error) {
	prompt := promptui.Prompt{
		Label: label,
	}
	return prompt.Run()
}
