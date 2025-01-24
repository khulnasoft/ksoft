package agent

import (
	"github.com/spf13/cobra"
	agentBootstrapCmd "gitlab.com/khulnasoft-org/cli/commands/cluster/agent/bootstrap"
	checkManifestUsageCmd "gitlab.com/khulnasoft-org/cli/commands/cluster/agent/check_manifest_usage"
	agentGetTokenCmd "gitlab.com/khulnasoft-org/cli/commands/cluster/agent/get_token"
	agentListCmd "gitlab.com/khulnasoft-org/cli/commands/cluster/agent/list"
	agentUpdateKubeconfigCmd "gitlab.com/khulnasoft-org/cli/commands/cluster/agent/update_kubeconfig"
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"
)

func NewCmdAgent(f *cmdutils.Factory) *cobra.Command {
	agentCmd := &cobra.Command{
		Use:   "agent <command> [flags]",
		Short: `Manage KhulnaSoft Agents for Kubernetes.`,
		Long:  ``,
	}

	cmdutils.EnableRepoOverride(agentCmd, f)

	agentCmd.AddCommand(agentListCmd.NewCmdAgentList(f))
	agentCmd.AddCommand(agentGetTokenCmd.NewCmdAgentGetToken(f))
	agentCmd.AddCommand(agentUpdateKubeconfigCmd.NewCmdAgentUpdateKubeconfig(f))
	agentCmd.AddCommand(checkManifestUsageCmd.NewCmdCheckManifestUsage(f))

	agentCmd.AddCommand(agentBootstrapCmd.NewCmdAgentBootstrap(
		f,
		agentBootstrapCmd.EnsureRequirements,
		agentBootstrapCmd.NewAPI,
		agentBootstrapCmd.NewLocalKubectlWrapper,
		agentBootstrapCmd.NewLocalFluxWrapper,
		agentBootstrapCmd.NewCmd,
	))

	return agentCmd
}
