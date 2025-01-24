package user

import (
	"github.com/spf13/cobra"
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"
	userEventsCmd "gitlab.com/khulnasoft-org/cli/commands/user/events"
)

func NewCmdUser(f *cmdutils.Factory) *cobra.Command {
	userCmd := &cobra.Command{
		Use:   "user <command> [flags]",
		Short: "Interact with a KhulnaSoft user account.",
		Long:  "",
	}

	userCmd.AddCommand(userEventsCmd.NewCmdEvents(f))

	return userCmd
}
