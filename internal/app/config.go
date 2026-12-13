package app

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/andrewjoncas/mpccloudsync/internal/msauth"
	"github.com/andrewjoncas/mpccloudsync/internal/vault"
)

// Config is the saved setup (config.json in the addin's folder).
type Config struct {
	ClientID      string       `json:"client_id,omitempty"`            // Microsoft app registration (public client)
	GoogleID      string       `json:"google_client_id,omitempty"`     // Google OAuth client ("TVs and Limited Input")
	GoogleSecret  string       `json:"google_client_secret,omitempty"` // its client secret (not confidential on a device)
	Tenant        string       `json:"tenant,omitempty"`               // default "common": personal and work accounts
	StorageDrive  string       `json:"storage_drive,omitempty"`
	DeviceName    string       `json:"device_name,omitempty"`
	FreeUpDays    int          `json:"free_up_days"` // default for roots with -1; 0 = never
	WebPage       bool         `json:"web_page"`     // the phone page on WebPort
	WebPort       int          `json:"web_port,omitempty"`
	Paused        bool         `json:"paused,omitempty"`
	Roots         []vault.Spec `json:"roots"`
	ConfigVersion int          `json:"config_version"`
}

// AccountFile is one signed-in account (accounts/<id>.json, mode 600).
type AccountFile struct {
	ID          string       `json:"id"`
	Provider    string       `json:"provider"` // "onedrive" or "gdrive"
	Label       string       `json:"label"`
	UserID      string       `json:"user_id"`
	DisplayName string       `json:"display_name"`
	Email       string       `json:"email"`
	DriveType   string       `json:"drive_type"`
	Token       msauth.Token `json:"token"`
	Cursor      string       `json:"cursor,omitempty"`
}

func defaultConfig() Config {
	return Config{FreeUpDays: 30, WebPort: 8791, ConfigVersion: 1}
}

func loadJSON(file string, v any) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func saveJSON(file string, v any, mode os.FileMode) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	tmp := file + ".new"
	if err := os.WriteFile(tmp, b, mode); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
