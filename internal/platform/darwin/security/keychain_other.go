//go:build !darwin

package security

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

var (
	storeMu sync.Mutex
	ErrNotFound = errors.New("secret not found")
)

func secretsFilePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Overtune", "secrets.json"), nil
}

func readAllLocked(path string) map[string]string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return map[string]string{}
	}
	out := map[string]string{}
	_ = json.Unmarshal(raw, &out)
	return out
}

func writeAllLocked(path string, data map[string]string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

func SaveSecret(account, secret string) error {
	if account == "" {
		return errors.New("account required")
	}
	storeMu.Lock()
	defer storeMu.Unlock()
	path, err := secretsFilePath()
	if err != nil {
		return err
	}
	all := readAllLocked(path)
	all[account] = secret
	return writeAllLocked(path, all)
}

func LoadSecret(account string) (string, error) {
	if account == "" {
		return "", ErrNotFound
	}
	storeMu.Lock()
	defer storeMu.Unlock()
	path, err := secretsFilePath()
	if err != nil {
		return "", ErrNotFound
	}
	all := readAllLocked(path)
	v, ok := all[account]
	if !ok || v == "" {
		return "", ErrNotFound
	}
	return v, nil
}

func DeleteSecret(account string) error {
	if account == "" {
		return nil
	}
	storeMu.Lock()
	defer storeMu.Unlock()
	path, err := secretsFilePath()
	if err != nil {
		return nil
	}
	all := readAllLocked(path)
	delete(all, account)
	return writeAllLocked(path, all)
}
