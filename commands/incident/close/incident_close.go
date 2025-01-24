package close

import (
	"github.com/spf13/cobra"
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"
	"gitlab.com/khulnasoft-org/cli/commands/issuable"

	issuableCloseCmd "gitlab.com/khulnasoft-org/cli/commands/issuable/close"
)

func NewCmdClose(f *cmdutils.Factory) *cobra.Command {
	return issuableCloseCmd.NewCmdClose(f, issuable.TypeIncident)
}
