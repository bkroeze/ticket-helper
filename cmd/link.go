package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/ticket-helpers/tkh/internal/prompt"
	"github.com/ticket-helpers/tkh/internal/tk"
)

var linkCmd = &cobra.Command{
	Use:   "link <id>",
	Short: "Link tickets via multi-select picklist",
	Long:  `Link tickets together. Shows a multi-select picklist of non-closed tickets.`,
	Args:  cobra.ExactArgs(1),
	Run:   runLink,
}

func init() {
	rootCmd.AddCommand(linkCmd)
}

func runLink(cmd *cobra.Command, args []string) {
	ticketID := args[0]

	// Get non-closed tickets
	tickets, err := tk.ListNonClosed()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing tickets: %v\n", err)
		os.Exit(1)
	}

	// Select tickets to link (multi-select, excluding the current ticket)
	selectedIDs, err := prompt.SelectMultipleTickets(tickets, "Select tickets to link (toggle with Enter, 'Done' to finish)", ticketID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Add the current ticket ID to the front for the link command
	allIDs := append([]string{ticketID}, selectedIDs...)

	// Link the tickets
	if err := tk.Link(allIDs...); err != nil {
		fmt.Fprintf(os.Stderr, "Error linking tickets: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Linked tickets: %v\n", allIDs)
}
