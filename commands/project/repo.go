package project

import (
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"
	repoCmdArchive "gitlab.com/khulnasoft-org/cli/commands/project/archive"
	repoCmdClone "gitlab.com/khulnasoft-org/cli/commands/project/clone"
	repoCmdContributors "gitlab.com/khulnasoft-org/cli/commands/project/contributors"
	repoCmdCreate "gitlab.com/khulnasoft-org/cli/commands/project/create"
	repoCmdDelete "gitlab.com/khulnasoft-org/cli/commands/project/delete"
	repoCmdFork "gitlab.com/khulnasoft-org/cli/commands/project/fork"
	repoCmdList "gitlab.com/khulnasoft-org/cli/commands/project/list"
	repoCmdMirror "gitlab.com/khulnasoft-org/cli/commands/project/mirror"
	repoCmdSearch "gitlab.com/khulnasoft-org/cli/commands/project/search"
	repoCmdTransfer "gitlab.com/khulnasoft-org/cli/commands/project/transfer"
	repoCmdView "gitlab.com/khulnasoft-org/cli/commands/project/view"

	"github.com/spf13/cobra"
)

func NewCmdRepo(f *cmdutils.Factory) *cobra.Command {
	repoCmd := &cobra.Command{
		Use:     "repo <command> [flags]",
		Short:   `Work with KhulnaSoft repositories and projects.`,
		Long:    ``,
		Aliases: []string{"project"},
	}

	repoCmd.AddCommand(repoCmdArchive.NewCmdArchive(f))
	repoCmd.AddCommand(repoCmdClone.NewCmdClone(f, nil))
	repoCmd.AddCommand(repoCmdContributors.NewCmdContributors(f))
	repoCmd.AddCommand(repoCmdList.NewCmdList(f))
	repoCmd.AddCommand(repoCmdCreate.NewCmdCreate(f))
	repoCmd.AddCommand(repoCmdDelete.NewCmdDelete(f))
	repoCmd.AddCommand(repoCmdFork.NewCmdFork(f, nil))
	repoCmd.AddCommand(repoCmdSearch.NewCmdSearch(f))
	repoCmd.AddCommand(repoCmdTransfer.NewCmdTransfer(f))
	repoCmd.AddCommand(repoCmdView.NewCmdView(f))
	repoCmd.AddCommand(repoCmdMirror.NewCmdMirror(f))

	return repoCmd
}
