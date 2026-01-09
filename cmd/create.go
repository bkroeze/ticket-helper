package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/ticket-helpers/tkh/internal/prompt"
	"github.com/ticket-helpers/tkh/internal/tk"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new ticket with interactive prompts",
	Long:  `Create a new ticket interactively. Prompts for title, description, type, priority, and assignee.`,
	Run:   runCreate,
}

func init() {
	rootCmd.AddCommand(createCmd)
}

func runCreate(cmd *cobra.Command, args []string) {
	// Prompt for title (required)
	title, err := prompt.PromptString("Title", "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if title == "" {
		fmt.Fprintf(os.Stderr, "Error: title is required\n")
		os.Exit(1)
	}

	// Prompt for description (optional)
	description, err := prompt.PromptStringOptional("Description (optional)")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Prompt for type
	types := []string{"task", "bug", "feature", "epic", "chore"}
	ticketType, err := prompt.SelectFromStrings(types, "Type")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Prompt for priority
	priorities := []string{"0 (highest)", "1", "2 (default)", "3", "4 (lowest)"}
	priorityStr, err := prompt.SelectFromStrings(priorities, "Priority")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	priority := string(priorityStr[0])

	// Prompt for assignee (optional)
	assignee, err := prompt.PromptStringOptional("Assignee (optional)")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Build options
	var opts []string
	if description != "" {
		opts = append(opts, "-d", description)
	}
	opts = append(opts, "-t", ticketType)
	opts = append(opts, "-p", priority)
	if assignee != "" {
		opts = append(opts, "-a", assignee)
	}

	// Create the ticket
	id, err := tk.Create(title, opts...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating ticket: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Created ticket: %s\n", id)
}
