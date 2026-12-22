//go:build darwin

package security

import (
	"fmt"
	"os/exec"
	"strings"
)

const keychainService = "com.overtune.player"

// SaveSecret stores a credential securely in the macOS Keychain via `security -i`
// (stdin) so the secret is never exposed in process command-line arguments.
func SaveSecret(account, secret string) error {
	account = strings.TrimSpace(account)
	if account == "" {
		return fmt.Errorf("empty account")
	}
	if strings.ContainsAny(account, "\r\n\x00\"") || strings.ContainsAny(secret, "\r\n\x00\"") {
		return fmt.Errorf("invalid characters in keychain credential")
	}

	script := fmt.Sprintf("add-generic-password -U -s %q -a %q -w %q\n", keychainService, account, secret)
	cmd := exec.Command("security", "-i")
	cmd.Stdin = strings.NewReader(script)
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
