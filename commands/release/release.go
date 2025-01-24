package release

import (
	"github.com/spf13/cobra"
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"
	releaseCreateCmd "gitlab.com/khulnasoft-org/cli/commands/release/create"
	releaseDeleteCmd "gitlab.com/khulnasoft-org/cli/commands/release/delete"
	releaseDownloadCmd "gitlab.com/khulnasoft-org/cli/commands/release/download"
	releaseListCmd "gitlab.com/khulnasoft-org/cli/commands/release/list"
	releaseUploadCmd "gitlab.com/khulnasoft-org/cli/commands/release/upload"
	releaseViewCmd "gitlab.com/khulnasoft-org/cli/commands/release/view"
)

func NewCmdRelease(f *cmdutils.Factory) *cobra.Command {
	releaseCmd := &cobra.Command{
		Use:   "release <command> [flags]",
		Short: `Manage KhulnaSoft releases.`,
		Long:  ``,
	}

	cmdutils.EnableRepoOverride(releaseCmd, f)

	releaseCmd.AddCommand(releaseListCmd.NewCmdReleaseList(f))
	releaseCmd.AddCommand(releaseCreateCmd.NewCmdCreate(f))
	releaseCmd.AddCommand(releaseUploadCmd.NewCmdUpload(f))
	releaseCmd.AddCommand(releaseDeleteCmd.NewCmdDelete(f))
	releaseCmd.AddCommand(releaseViewCmd.NewCmdView(f))
	releaseCmd.AddCommand(releaseDownloadCmd.NewCmdDownload(f, nil))

	return releaseCmd
}
