package issue

import (
	"github.com/MakeNowJust/heredoc/v2"
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"
	issueBoardCmd "gitlab.com/khulnasoft-org/cli/commands/issue/board"
	issueCloseCmd "gitlab.com/khulnasoft-org/cli/commands/issue/close"
	issueCreateCmd "gitlab.com/khulnasoft-org/cli/commands/issue/create"
	issueDeleteCmd "gitlab.com/khulnasoft-org/cli/commands/issue/delete"
	issueListCmd "gitlab.com/khulnasoft-org/cli/commands/issue/list"
	issueNoteCmd "gitlab.com/khulnasoft-org/cli/commands/issue/note"
	issueReopenCmd "gitlab.com/khulnasoft-org/cli/commands/issue/reopen"
	issueSubscribeCmd "gitlab.com/khulnasoft-org/cli/commands/issue/subscribe"
	issueUnsubscribeCmd "gitlab.com/khulnasoft-org/cli/commands/issue/unsubscribe"
	issueUpdateCmd "gitlab.com/khulnasoft-org/cli/commands/issue/update"
	issueViewCmd "gitlab.com/khulnasoft-org/cli/commands/issue/view"

	"github.com/spf13/cobra"
)

func NewCmdIssue(f *cmdutils.Factory) *cobra.Command {
	issueCmd := &cobra.Command{
		Use:   "issue [command] [flags]",
		Short: `Work with KhulnaSoft issues.`,
		Long:  ``,
		Example: heredoc.Doc(`
			ksoft issue list
			ksoft issue create --label --confidential
			ksoft issue view --web 123
			ksoft issue note -m "closing because !123 was merged" <issue number>
		`),
		Annotations: map[string]string{
			"help:arguments": heredoc.Doc(`
				An issue can be supplied as argument in any of the following formats:
				- by number, like "123"
				- by URL, like "https://gitlab.com/NAMESPACE/REPO/-/issues/123"
			`),
		},
	}

	cmdutils.EnableRepoOverride(issueCmd, f)

	issueCmd.AddCommand(issueCloseCmd.NewCmdClose(f))
	issueCmd.AddCommand(issueBoardCmd.NewCmdBoard(f))
	issueCmd.AddCommand(issueCreateCmd.NewCmdCreate(f))
	issueCmd.AddCommand(issueDeleteCmd.NewCmdDelete(f))
	issueCmd.AddCommand(issueListCmd.NewCmdList(f, nil))
	issueCmd.AddCommand(issueNoteCmd.NewCmdNote(f))
	issueCmd.AddCommand(issueReopenCmd.NewCmdReopen(f))
	issueCmd.AddCommand(issueViewCmd.NewCmdView(f))
	issueCmd.AddCommand(issueSubscribeCmd.NewCmdSubscribe(f))
	issueCmd.AddCommand(issueUnsubscribeCmd.NewCmdUnsubscribe(f))
	issueCmd.AddCommand(issueUpdateCmd.NewCmdUpdate(f))
	return issueCmd
}
