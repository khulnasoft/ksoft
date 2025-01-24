package cluster

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	gitlab "gitlab.com/khulnasoft-org/api/client-go"
	"gitlab.com/khulnasoft-org/cli/commands/cmdutils"
	"gitlab.com/khulnasoft-org/cli/internal/glrepo"
	"gitlab.com/khulnasoft-org/cli/pkg/iostreams"
	"gitlab.com/khulnasoft-org/cli/test"
)

func TestNewCmdCluster(t *testing.T) {
	old := os.Stdout // keep backup of the real stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	assert.Nil(t, NewCmdCluster(&cmdutils.Factory{
		IO: &iostreams.IOStreams{
			StdOut: os.Stdout,
		},
		HttpClient: func() (*gitlab.Client, error) { return nil, nil },
		BaseRepo:   func() (glrepo.Interface, error) { return glrepo.New("OWNER", "REPO"), nil },
	}).Execute())

	out := test.ReturnBuffer(old, r, w)

	assert.Contains(t, out, "Manage KhulnaSoft Agents for Kubernetes and their clusters")
}
