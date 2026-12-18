package serverconfig_test

import (
	"os"
	"testing"

	"github.com/spacechunks/supervisor/internal/serverconfig"
	"github.com/stretchr/testify/require"
)

func TestMCMgmtServerCredentials(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)

	properties := `
management-server-host=1.1.1.1
management-server-port=1337
management-server-secret=supersecret
`

	err = root.WriteFile("server.properties", []byte(properties), os.ModePerm)
	require.NoError(t, err)

	endpoint, secret, err := serverconfig.MCMgmtServerCredentials("paper", root)
	require.NoError(t, err)
	require.Equal(t, "ws://1.1.1.1:1337", endpoint)
	require.Equal(t, "supersecret", secret)
}

func TestMCMgmtServerCredentialsSpigot(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)

	properties := `
management-server-host=2.2.2.2
management-server-port=7331
management-server-secret=anothersecret
`

	err = root.WriteFile("server.properties", []byte(properties), os.ModePerm)
	require.NoError(t, err)

	endpoint, secret, err := serverconfig.MCMgmtServerCredentials("spigot", root)
	require.NoError(t, err)
	require.Equal(t, "ws://2.2.2.2:7331", endpoint)
	require.Equal(t, "anothersecret", secret)
}

func TestMCMgmtServerCredentialsUnknownPlatform(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)

	_, _, err = serverconfig.MCMgmtServerCredentials("bogus", root)
	require.Error(t, err)
}
