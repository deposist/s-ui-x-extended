package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/deposist/s-ui-x-extended/config"
	"github.com/deposist/s-ui-x-extended/core/capabilities"
	"github.com/sagernet/sing-box/option"
)

var callCredentialsName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,119}\.json$`)

// Blink refreshes tokens by replacing the file. Keep the saved name portable
// and resolve it only when assembling the local core configuration.
func callCredentialsPath(name string) (string, error) {
	if !callCredentialsName.MatchString(name) || !filepath.IsLocal(name) {
		return "", errors.New("credentials_path must be a JSON file name, for example blink.json")
	}
	dir, err := filepath.Abs(filepath.Join(config.GetDBFolderPath(), "call"))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return "", errors.New("call credentials directory must be a local directory")
	}
	path := filepath.Join(dir, name)
	info, err = os.Lstat(path)
	if err == nil && !info.Mode().IsRegular() {
		return "", errors.New("call credentials must be a regular file")
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return path, nil
}

func validateCallOptions(data []byte, creator bool) error {
	var fields struct {
		option.CallCommonOptions
		Cookies    option.CallCookieList `json:"cookies"`
		JoinLink   string                `json:"join_link"`
		Email      string                `json:"email"`
		Password   string                `json:"password"`
		Server     json.RawMessage       `json:"server"`
		ServerPort json.RawMessage       `json:"server_port"`
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if !creator && (fields.Server != nil || fields.ServerPort != nil || strings.TrimSpace(fields.JoinLink) == "") {
		return errors.New("call outbounds require a join_link instead of a server address and port")
	}
	if !capabilities.CallSupported(fields.Platform, creator) {
		return errors.New("missing or unsupported call platform for this direction")
	}
	if !capabilities.CallModeSupported(fields.Platform, fields.Mode, creator) {
		return fmt.Errorf("unsupported call mode for %s", fields.Platform)
	}
	if fields.ReadBuffer < 0 || fields.MaxBufferedAmount < 0 {
		return errors.New("call buffer sizes cannot be negative")
	}
	if fields.CredentialsPath != "" && fields.Platform != "blink" {
		return errors.New("credentials_path is only supported for Blink")
	}
	if fields.Platform == "dion" && (fields.Email == "") != (fields.Password == "") {
		return errors.New("provide both email and password for Dion reauthentication")
	}
	tokens := make(map[string]bool)
	for _, cookie := range fields.Cookies {
		if strings.TrimSpace(cookie.Name) == "" || strings.ContainsAny(cookie.Name, ";=\r\n") || strings.ContainsAny(cookie.Value, "\r\n;") {
			return errors.New("invalid call cookie name or value")
		}
		tokens[cookie.Name] = strings.TrimSpace(cookie.Value) != ""
	}
	if fields.Platform == "blink" && fields.CredentialsPath == "" && !tokens["blink_access_token"] && !tokens["blink_refresh_token"] {
		return errors.New("Blink requires credentials_path or an access or refresh token in cookies")
	}
	if fields.Platform == "wbstream" && creator && !tokens["wb_access_token"] {
		return errors.New("WB Stream requires a wb_access_token cookie to host a call")
	}
	return nil
}

func callCoreJSON(data json.RawMessage) (json.RawMessage, error) {
	var options map[string]json.RawMessage
	if err := json.Unmarshal(data, &options); err != nil {
		return nil, err
	}
	delete(options, "memory_limit")
	if raw, ok := options["credentials_path"]; ok {
		var name string
		if err := json.Unmarshal(raw, &name); err != nil {
			return nil, err
		}
		delete(options, "credentials_path")
		if name != "" {
			path, err := callCredentialsPath(name)
			if err != nil {
				return nil, err
			}
			options["credentials_path"], err = json.Marshal(path)
			if err != nil {
				return nil, err
			}
		}
	}
	return json.Marshal(options)
}
