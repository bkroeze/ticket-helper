package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version is set via ldflags at build time: -ldflags "-X github.com/ticket-helpers/tkh/cmd.Version=1.0.0"
var Version = "dev"

var rootCmd = &cobra.Command{
	Use:   "tkh",
	Short: "Interactive helpers for the tk ticket system",
	Long: `tkh provides interactive wrappers around common tk commands,
adding prompts and picklists for better usability.

Commands:
  tkh create          Create ticket with interactive prompts
  tkh dep <id>        Add dependency via picklist
  tkh link <id>       Link tickets via multi-select picklist
  tkh unlink <id>     Remove link via picklist
  tkh undep <id>      Remove dependency via picklist
  tkh pri <id> [pri]  Change priority (prompts if pri not given)
  tkh type <id> [t]   Change type (prompts if type not given)`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
