package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/ticket-helpers/tkh/internal/prompt"
	"github.com/ticket-helpers/tkh/internal/tk"
)

var depCmd = &cobra.Command{
	Use:   "dep <id>",
	Short: "Add a dependency via picklist",
	Long:  `Add a dependency to a ticket. Shows a picklist of non-closed tickets to select from.`,
	Args:  cobra.ExactArgs(1),
	Run:   runDep,
}

func init() {
	rootCmd.AddCommand(depCmd)
}

func runDep(cmd *cobra.Command, args []string) {
	ticketID := args[0]

	// Get non-closed tickets
	tickets, err := tk.ListNonClosed()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing tickets: %v\n", err)
		os.Exit(1)
	}

	// Select a ticket to depend on (excluding the current ticket)
	depID, err := prompt.SelectTicket(tickets, "Select dependency (ticket to depend on)", ticketID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Add the dependency
	if err := tk.Dep(ticketID, depID); err != nil {
		fmt.Fprintf(os.Stderr, "Error adding dependency: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Added dependency: %s -> %s\n", ticketID, depID)
}
