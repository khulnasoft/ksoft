package note

import (
	"github.com/spf13/cobra"
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"
	"gitlab.com/khulnasoft-org/cli/commands/issuable"

	issuableNoteCmd "gitlab.com/khulnasoft-org/cli/commands/issuable/note"
)

func NewCmdNote(f *cmdutils.Factory) *cobra.Command {
	return issuableNoteCmd.NewCmdNote(f, issuable.TypeIncident)
}
