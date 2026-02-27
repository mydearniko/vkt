package store

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
)

type Store struct {
	path string
}

type StoredUserData struct {
	AccessToken string `json:"accessToken"`
	UserID      int    `json:"userId"`
}

func OpenUserStore() (*Store, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	return &Store{
		path: filepath.Join(configDir, "configstore", filepath.FromSlash(core.UserStorageName)+".json"),
	}, nil
}

func (s *Store) Load() (StoredUserData, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return StoredUserData{}, nil
		}
		return StoredUserData{}, err
	}

	var stored StoredUserData
	if err := json.Unmarshal(data, &stored); err != nil {
		return StoredUserData{}, nil
	}

	return stored, nil
}

func (s *Store) Save(stored StoredUserData) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.path, data, 0o600)
}

func (s *Store) Clear() error {
	if err := os.Remove(s.path); err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}
