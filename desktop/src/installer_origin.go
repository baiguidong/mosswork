package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"mosswork.desktop/internal/company"
)

var installerCopySuffix = regexp.MustCompile(`(?: \([0-9]+\)|-[0-9]+)$`)

func windowsInstallerOrigin(name string) (string, error) {
	ext := filepath.Ext(name)
	if !strings.EqualFold(ext, ".exe") {
		return "", errors.New("invalid installer filename")
	}
	stem := installerCopySuffix.ReplaceAllString(strings.TrimSuffix(name, ext), "")
	if stem == "mosswork-default" || stem == "mosswork-company-windows-amd64-"+desktopVersion ||
		stem == "mosswork-company-windows-arm64-"+desktopVersion {
		return "", nil
	}
	token, ok := strings.CutPrefix(stem, "mosswork-")
	token, companyFile := strings.CutSuffix(token, ".company")
	if !ok || !companyFile || len(token) > 224 || strings.ContainsAny(token, "\r\n") {
		return "", errors.New("invalid enterprise installer filename")
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || !utf8.Valid(raw) {
		return "", errors.New("invalid enterprise installer address encoding")
	}
	origin, err := company.BaseURL(string(raw))
	if err != nil || origin != string(raw) {
		return "", errors.New("invalid enterprise installer address")
	}
	return origin, nil
}

// Preserve preferences written by older or newer clients when provisioning an installation.
func writeInstallerOrigin(origin string) error {
	if origin == "" {
		return nil
	}
	prefs := map[string]json.RawMessage{}
	data, err := os.ReadFile(settingsPath())
	switch {
	case err == nil:
		if err := json.Unmarshal(data, &prefs); err != nil || prefs == nil {
			return errors.New("cannot read desktop-settings.json")
		}
	case !errors.Is(err, os.ErrNotExist):
		return err
	}
	var previous string
	_ = json.Unmarshal(prefs["companyUrl"], &previous)
	if previous != origin {
		prefs["companyRemember"] = json.RawMessage("false")
		prefs["companyAccountLogin"] = json.RawMessage("false")
	}
	prefs["companyUrl"], _ = json.Marshal(origin)
	prefs["connectionMode"] = json.RawMessage(`"company"`)
	if err := os.MkdirAll(mossworkHome(), 0700); err != nil {
		return err
	}
	staged, err := os.CreateTemp(mossworkHome(), ".desktop-settings-*")
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	err = json.NewEncoder(staged).Encode(prefs)
	closeErr := staged.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(staged.Name(), settingsPath())
}

func handleInstallerOrigin(mode, filename string) error {
	origin, err := windowsInstallerOrigin(filename)
	if err != nil {
		return err
	}
	if mode == "--show-installer-origin" {
		_, err = fmt.Fprint(os.Stdout, origin)
		return err
	}
	return writeInstallerOrigin(origin)
}
