// This package contains the old `ksoft pipeline ci` command which has been deprecated
// in favour of the `ksoft ci` command.
// This package is kept for backward compatibility but prints a deprecation warning
package legacyci

import (
	ciLintCmd "gitlab.com/khulnasoft-org/cli/commands/ci/lint"
	ciTraceCmd "gitlab.com/khulnasoft-org/cli/commands/ci/trace"
	ciViewCmd "gitlab.com/khulnasoft-org/cli/commands/ci/view"
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/spf13/cobra"
)

func NewCmdCI(f *cmdutils.Factory) *cobra.Command {
	pipelineCICmd := &cobra.Command{
		Use:   "ci <command> [flags]",
		Short: `Work with KhulnaSoft CI/CD pipelines and jobs`,
		Example: heredoc.Doc(`
	ksoft pipeline ci trace
	`),
	}

	pipelineCICmd.AddCommand(ciTraceCmd.NewCmdTrace(f))
	pipelineCICmd.AddCommand(ciViewCmd.NewCmdView(f))
	pipelineCICmd.AddCommand(ciLintCmd.NewCmdLint(f))
	pipelineCICmd.Deprecated = "This command is deprecated. All the commands under it has been moved to `ci` or `pipeline` command. See https://gitlab.com/khulnasoft-org/cli/issues/372 for more info."
	pipelineCICmd.Hidden = true
	return pipelineCICmd
}
