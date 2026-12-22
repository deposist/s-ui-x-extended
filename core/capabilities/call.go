package capabilities

import (
	_ "embed"
	"encoding/json"
	"slices"
)

//go:embed call.json
var callJSON []byte

type callPlatform struct {
	Creator  bool     `json:"creator"`
	Modes    []string `json:"modes"`
	Buffered bool     `json:"buffered"`
}

var callPlatforms map[string]callPlatform

func init() {
	if err := json.Unmarshal(callJSON, &callPlatforms); err != nil {
		panic(err)
	}
}

func CallSupported(platform string, creator bool) bool {
	p, ok := callPlatforms[platform]
	return ok && (!creator || p.Creator)
}

func CallModeSupported(platform, mode string, creator bool) bool {
	if mode == "" {
		return true
	}
	// VK creators negotiate the mode with the joining peer.
	return !(creator && platform == "vk") && slices.Contains(callPlatforms[platform].Modes, mode)
}
