package serverconfig_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/magiconair/properties"
	"github.com/spacechunks/supervisor/internal/serverconfig"
	"github.com/stretchr/testify/require"
)

func TestSanatizeConfigs(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)

	//	paperGlobal := `
	//proxies:
	//  bungee-cord:
	//    online-mode: false
	//  proxy-protocol: true
	//  velocity:
	//    enabled: false
	//    online-mode: false
	//    secret: "blalala"
	//`

	//err = root.Mkdir("config", os.ModePerm)
	//require.NoError(t, err)

	//err = root.WriteFile("config/paper-global.yml", []byte(paperGlobal), os.ModePerm)
	//require.NoError(t, err)

	properties := `
#Minecraft server properties
#Mon Mar 09 17:21:18 CET 2026
log-ips=true
management-server-allowed-origins=
management-server-enabled=false
management-server-host=1.1.1.1
management-server-port=1337
management-server-tls-enabled=false
server-ip=
server-port=1337
`

	err = root.WriteFile("server.properties", []byte(properties), os.ModePerm)
	require.NoError(t, err)

	err = serverconfig.SanitizeConfigs(root)
	require.NoError(t, err)

	//	expectedPaperGlobal := `proxies:
	//  proxy-protocol: false
	//  bungee-cord:
	//    online-mode: true
	//  velocity:
	//    enabled: false
	//`

	expectedProperties := `log-ips = false
management-server-allowed-origins = *
management-server-enabled = true
management-server-host = localhost
management-server-port = 26656
management-server-tls-enabled = false
server-ip = 0.0.0.0
server-port = 25565
`

	//actualPaperGlobal, err := root.ReadFile("config/paper-global.yml")
	//require.NoError(t, err)

	actualProperties, err := root.ReadFile("server.properties")
	require.NoError(t, err)

	//if d := cmp.Diff(expectedPaperGlobal, string(actualPaperGlobal)); d != "" {
	//	t.Fatalf("mismatch (-want +got):\n%s", d)
	//}

	if d := cmp.Diff(expectedProperties, string(actualProperties)); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestSanatizeConfigWritesDefaultConfigs(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)

	err = serverconfig.SanitizeConfigs(root)
	require.NoError(t, err)

	//	expectedPaperGlobal := `
	//proxies:
	//  proxy-protocol: false
	//  bungee-cord:
	//    online-mode: true
	//  velocity:
	//    enabled: false
	//`
	//
	//	expectedSpigot := `
	//settings:
	//  bungeecord: true
	//`

	expectedProperties := `
server-ip = 0.0.0.0
server-port = 25565
management-server-allowed-origins = *
management-server-enabled = true
management-server-host = localhost
management-server-port = 26656
management-server-tls-enabled = false
management-server-secret = %s
log-ips = false
`

	//actualPaperGlobal, err := root.ReadFile("config/paper-global.yml")
	//require.NoError(t, err)

	actualProperties, err := root.ReadFile("server.properties")
	require.NoError(t, err)

	//actualSpigot, err := root.ReadFile("spigot.yml")
	//require.NoError(t, err)

	//if d := cmp.Diff(expectedPaperGlobal, string(actualPaperGlobal)); d != "" {
	//	t.Fatalf("mismatch (-want +got):\n%s", d)
	//}

	// the secret is generated randomly, so we can only assert it was set
	// and then plug the actual value into the expected output, instead of
	// asserting an exact value for it.
	props, err := properties.LoadString(string(actualProperties))
	require.NoError(t, err)

	secret, ok := props.Get("management-server-secret")
	require.True(t, ok, "management-server-secret should be set")
	require.NotEmpty(t, secret)

	if d := cmp.Diff(fmt.Sprintf(expectedProperties, secret), string(actualProperties)); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}

	//if d := cmp.Diff(expectedSpigot, string(actualSpigot)); d != "" {
	//	t.Fatalf("mismatch (-want +got):\n%s", d)
	//}
}
