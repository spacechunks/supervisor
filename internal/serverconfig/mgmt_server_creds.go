package serverconfig

import (
	"fmt"
	"os"
)

type reader func(*os.Root) (string, string, error)

var readers map[string]reader

func init() {
	readers = map[string]reader{
		"paper":  mcServerMgmtCredentialsVanilla,
		"spigot": mcServerMgmtCredentialsVanilla,
	}
}

func MCMgmtServerCredentials(platform string, serverRoot *os.Root) (string, string, error) {
	r, ok := readers[platform]
	if !ok {
		return "", "", fmt.Errorf("no mgmt server reader found")
	}

	endpoint, secret, err := r(serverRoot)
	if err != nil {
		return "", "", fmt.Errorf("failed to read: %v", err)
	}

	return endpoint, secret, nil
}
