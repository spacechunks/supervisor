package serverconfig

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"

	"github.com/magiconair/properties"
)

func mcServerMgmtCredentialsVanilla(serverRoot *os.Root) (string, string, error) {
	data, err := serverRoot.ReadFile("server.properties")
	if err != nil {
		return "", "", err
	}

	props, err := properties.LoadString(string(data))
	if err != nil {
		return "", "", fmt.Errorf("parse properties: %w", err)
	}

	endpoint := fmt.Sprintf(
		"ws://%s:%d",
		props.GetString("management-server-host", ""),
		props.GetInt("management-server-port", 0),
	)

	return endpoint, props.GetString("management-server-secret", ""), nil
}

func defaultServerProperties() string {
	b := make([]byte, 20)
	_, _ = rand.Read(b) // crypto/rand; never returns an error since Go 1.24
	fmt.Println(hex.EncodeToString(b))

	str := fmt.Sprintf(`
server-ip = 0.0.0.0
server-port = 25565
management-server-allowed-origins = *
management-server-enabled = true
management-server-host = localhost
management-server-port = 26656
management-server-tls-enabled = false
management-server-secret = %s
log-ips = false
`, hex.EncodeToString(b))

	return str
}

func sanatizeServerProperties(data []byte) ([]byte, error) {
	props, err := properties.LoadString(string(data))
	if err != nil {
		return nil, fmt.Errorf("parse properties: %w", err)
	}

	vals := map[string]any{
		"server-ip":                         "0.0.0.0",
		"server-port":                       25565,
		"management-server-allowed-origins": "*",
		"management-server-enabled":         true,
		"management-server-host":            "localhost",
		"management-server-port":            26656,
		"management-server-tls-enabled":     false,
		"log-ips":                           false,
	}

	for k, v := range vals {
		if err := props.SetValue(k, v); err != nil {
			return nil, fmt.Errorf("set %s: %w", k, err)
		}
	}

	return []byte(props.String()), nil
}
