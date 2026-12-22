package capabilities

import (
	_ "embed"
	"encoding/json"
)

//go:embed node.json
var nodeJSON []byte

// NodeAdapters lists the adapters for which a node can apply controller updates.
var NodeAdapters struct {
	Inbounds []string          `json:"inbounds"`
	Limiters map[string]string `json:"limiters"`
}

func init() {
	if err := json.Unmarshal(nodeJSON, &NodeAdapters); err != nil {
		panic(err)
	}
}
