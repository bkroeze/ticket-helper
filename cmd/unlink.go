package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/ticket-helpers/tkh/internal/prompt"
	"github.com/ticket-helpers/tkh/internal/tk"
)

var unlinkCmd = &cobra.Command{
	Use:   "unlink <id>",
	Short: "Remove a link via picklist",
	Long:  `Remove a link from a ticket. Shows a picklist of currently linked tickets.`,
	Args:  cobra.ExactArgs(1),
	Run:   runUnlink,
}

func init() {
	rootCmd.AddCommand(unlinkCmd)
}

func runUnlink(cmd *cobra.Command, args []string) {
	ticketID := args[0]

	// Get the ticket info to find current links
	info, err := tk.Show(ticketID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if len(info.Links) == 0 {
		fmt.Println("No linked tickets to unlink")
		return
	}

	// Build ticket list from links - we need to get titles for each
	var linkedTickets []tk.Ticket
	for _, linkID := range info.Links {
		linkInfo, err := tk.Show(linkID)
		if err != nil {
			// Use ID as title if we can't get info
			linkedTickets = append(linkedTickets, tk.Ticket{ID: linkID, Title: "(unknown)"})
		} else {
			linkedTickets = append(linkedTickets, tk.Ticket{ID: linkInfo.ID, Title: linkInfo.Title})
		}
	}

	// Select a ticket to unlink
	targetID, err := prompt.SelectTicket(linkedTickets, "Select ticket to unlink", "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Remove the link
	if err := tk.Unlink(ticketID, targetID); err != nil {
		fmt.Fprintf(os.Stderr, "Error removing link: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Removed link between %s and %s\n", ticketID, targetID)
}
