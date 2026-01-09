package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/ticket-helpers/tkh/internal/prompt"
)

var typeCmd = &cobra.Command{
	Use:   "type <id> [type]",
	Short: "Change ticket type",
	Long:  `Change ticket type. Prompts for type if not provided.`,
	Args:  cobra.RangeArgs(1, 2),
	Run:   runType,
}

func init() {
	rootCmd.AddCommand(typeCmd)
}

func runType(cmd *cobra.Command, args []string) {
	ticketID := args[0]

	validTypes := []string{"bug", "feature", "task", "epic", "chore"}

	var ticketType string
	if len(args) > 1 {
		ticketType = args[1]
	} else {
		// Prompt for type
		selected, err := prompt.SelectFromStrings(validTypes, "Select type")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		ticketType = selected
	}

	// Validate type
	valid := false
	for _, t := range validTypes {
		if ticketType == t {
			valid = true
			break
		}
	}
	if !valid {
		fmt.Fprintf(os.Stderr, "Error: type must be one of: bug, feature, task, epic, chore\n")
		os.Exit(1)
	}

	// Update the ticket file
	if err := updateTicketField(ticketID, "type", ticketType); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Updated %s type to %s\n", ticketID, ticketType)
}
