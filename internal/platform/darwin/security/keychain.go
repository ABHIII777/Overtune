//go:build darwin

package security

import (
	"fmt"
	"os/exec"
	"strings"
)

const keychainService = "com.overtune.player"

// SaveSecret stores a credential securely in the macOS Keychain.
func SaveSecret(account, secret string) error {
	if strings.TrimSpace(account) == "" {
		return fmt.Errorf("empty account")
	}
	cmd := exec.Command("security", "add-generic-password",
		"-U",
		"-s", keychainService,
		"-a", account,
		"-w", secret,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("keychain save failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// LoadSecret retrieves a credential from the macOS Keychain.
func LoadSecret(account string) (string, error) {
	cmd := exec.Command("security", "find-generic-password",
		"-s", keychainService,
		"-a", account,
		"-w",
	)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("keychain load failed: %w", err)
	}
	return strings.TrimRight(string(out), "\r\n"), nil
}

// DeleteSecret removes a credential from the macOS Keychain.
func DeleteSecret(account string) error {
	cmd := exec.Command("security", "delete-generic-password",
		"-s", keychainService,
		"-a", account,
	)
	_ = cmd.Run()
	return nil
}
