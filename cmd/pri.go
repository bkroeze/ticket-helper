package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/ticket-helpers/tkh/internal/prompt"
)

var priCmd = &cobra.Command{
	Use:   "pri <id> [priority]",
	Short: "Change ticket priority",
	Long:  `Change ticket priority. Prompts for priority (0-4) if not provided.`,
	Args:  cobra.RangeArgs(1, 2),
	Run:   runPri,
}

func init() {
	rootCmd.AddCommand(priCmd)
}

func runPri(cmd *cobra.Command, args []string) {
	ticketID := args[0]

	var priority string
	if len(args) > 1 {
		priority = args[1]
	} else {
		// Prompt for priority
		priorities := []string{"0 (highest)", "1", "2 (default)", "3", "4 (lowest)"}
		selected, err := prompt.SelectFromStrings(priorities, "Select priority")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		// Extract just the number
		priority = string(selected[0])
	}

	// Validate priority
	p, err := strconv.Atoi(priority)
	if err != nil || p < 0 || p > 4 {
		fmt.Fprintf(os.Stderr, "Error: priority must be 0-4\n")
		os.Exit(1)
	}

	// Use tk edit to update priority - need to modify the ticket file
	// Actually, there's no direct tk command for this, so we'll use tk edit
	// with $EDITOR set to a script that modifies the priority line
	//
	// Simpler approach: read the file, modify, write back
	if err := updateTicketField(ticketID, "priority", priority); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Updated %s priority to %s\n", ticketID, priority)
}

// updateTicketField updates a field in the ticket's frontmatter.
func updateTicketField(ticketID, field, value string) error {
	// Find the ticket file using tk show to get the full ID
	cmd := exec.Command("tk", "show", ticketID)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ticket not found: %s", ticketID)
	}

	// Parse the ID from the output
	var fullID string
	for _, line := range splitLines(string(out)) {
		if len(line) > 4 && line[:4] == "id: " {
			fullID = line[4:]
			break
		}
	}
	if fullID == "" {
		return fmt.Errorf("could not find ticket ID in output")
	}

	// Read the ticket file
	ticketPath := fmt.Sprintf(".tickets/%s.md", fullID)
	content, err := os.ReadFile(ticketPath)
	if err != nil {
		return fmt.Errorf("could not read ticket file: %w", err)
	}

	// Update the field in frontmatter
	lines := splitLines(string(content))
	inFrontmatter := false
	found := false
	for i, line := range lines {
		if line == "---" {
			if !inFrontmatter {
				inFrontmatter = true
			} else {
				break
			}
			continue
		}
		if inFrontmatter && len(line) > len(field)+2 && line[:len(field)+2] == field+": " {
			lines[i] = fmt.Sprintf("%s: %s", field, value)
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("field '%s' not found in ticket frontmatter", field)
	}

	// Write back
	newContent := joinLines(lines)
	return os.WriteFile(ticketPath, []byte(newContent), 0644)
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func joinLines(lines []string) string {
	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}
