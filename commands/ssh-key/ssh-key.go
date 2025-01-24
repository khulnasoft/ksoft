package ssh

import (
	"github.com/spf13/cobra"
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"
	cmdAdd "gitlab.com/khulnasoft-org/cli/commands/ssh-key/add"
	cmdDelete "gitlab.com/khulnasoft-org/cli/commands/ssh-key/delete"
	cmdGet "gitlab.com/khulnasoft-org/cli/commands/ssh-key/get"
	cmdList "gitlab.com/khulnasoft-org/cli/commands/ssh-key/list"
)

func NewCmdSSHKey(f *cmdutils.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ssh-key <command>",
		Short: "Manage SSH keys registered with your KhulnaSoft account.",
		Long:  "",
	}

	cmdutils.EnableRepoOverride(cmd, f)

	cmd.AddCommand(cmdAdd.NewCmdAdd(f, nil))
	cmd.AddCommand(cmdGet.NewCmdGet(f, nil))
	cmd.AddCommand(cmdList.NewCmdList(f, nil))
	cmd.AddCommand(cmdDelete.NewCmdDelete(f, nil))

	return cmd
}
