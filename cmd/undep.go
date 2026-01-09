package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/ticket-helpers/tkh/internal/prompt"
	"github.com/ticket-helpers/tkh/internal/tk"
)

var undepCmd = &cobra.Command{
	Use:   "undep <id>",
	Short: "Remove a dependency via picklist",
	Long:  `Remove a dependency from a ticket. Shows a picklist of current dependencies.`,
	Args:  cobra.ExactArgs(1),
	Run:   runUndep,
}

func init() {
	rootCmd.AddCommand(undepCmd)
}

func runUndep(cmd *cobra.Command, args []string) {
	ticketID := args[0]

	// Get the ticket info to find current dependencies
	info, err := tk.Show(ticketID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if len(info.Deps) == 0 {
		fmt.Println("No dependencies to remove")
		return
	}

	// Build ticket list from deps - we need to get titles for each
	var depTickets []tk.Ticket
	for _, depID := range info.Deps {
		depInfo, err := tk.Show(depID)
		if err != nil {
			// Use ID as title if we can't get info
			depTickets = append(depTickets, tk.Ticket{ID: depID, Title: "(unknown)"})
		} else {
			depTickets = append(depTickets, tk.Ticket{ID: depInfo.ID, Title: depInfo.Title})
		}
	}

	// Select a dependency to remove
	depToRemove, err := prompt.SelectTicket(depTickets, "Select dependency to remove", "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Remove the dependency
	if err := tk.Undep(ticketID, depToRemove); err != nil {
		fmt.Fprintf(os.Stderr, "Error removing dependency: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Removed dependency: %s -> %s\n", ticketID, depToRemove)
}
