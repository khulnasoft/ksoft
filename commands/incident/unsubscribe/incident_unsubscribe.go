package unsubscribe

import (
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"
	"gitlab.com/khulnasoft-org/cli/commands/issuable"

	issuableUnsubscribeCmd "gitlab.com/khulnasoft-org/cli/commands/issuable/unsubscribe"

	"github.com/spf13/cobra"
)

func NewCmdUnsubscribe(f *cmdutils.Factory) *cobra.Command {
	return issuableUnsubscribeCmd.NewCmdUnsubscribe(f, issuable.TypeIncident)
}
