package auth

import (
	"github.com/spf13/cobra"
	authLoginCmd "gitlab.com/khulnasoft-org/cli/commands/auth/login"
	authStatusCmd "gitlab.com/khulnasoft-org/cli/commands/auth/status"
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"
)

func NewCmdAuth(f *cmdutils.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth <command>",
		Short: "Manage ksoft's authentication state.",
	}

	cmd.AddCommand(authLoginCmd.NewCmdLogin(f))
	cmd.AddCommand(authStatusCmd.NewCmdStatus(f, nil))
	cmd.AddCommand(authLoginCmd.NewCmdCredential(f, nil))

	return cmd
}
