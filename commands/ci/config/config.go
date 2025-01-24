package config

import (
	ConfigCompileCmd "gitlab.com/khulnasoft-org/cli/commands/ci/config/compile"
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"

	"github.com/spf13/cobra"
)

func NewCmdConfig(f *cmdutils.Factory) *cobra.Command {
	ConfigCmd := &cobra.Command{
		Use:   "config <command> [flags]",
		Short: `Work with KhulnaSoft CI/CD configuration.`,
		Long:  ``,
	}
	ConfigCmd.AddCommand(ConfigCompileCmd.NewCmdConfigCompile(f))
	return ConfigCmd
}
