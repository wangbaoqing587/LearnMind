// Adapted from upstream internal/types/image_attrs.go (MIT). See licenses/ThirdPartyNotices.txt.
package types

// ImageAttrSource records how an observation was produced, so post-split data
// can be bucketed by provenance and evaluations do not mix sources.
type ImageAttrSource struct {
	Schema string `json:"schema"`           // ImageAttrSchemaVersion
	Prompt string `json:"prompt"`           // prompt fingerprint (version + whether custom instructions were appended)
	Custom bool   `json:"custom,omitempty"` // true if the describe prompt carried user custom instructions
}

// ImageAttrs is the persisted observation result. Attrs is a map, not a fixed
// struct, so adding an attribute never breaks storage or rows written before
// the attribute existed. Stored inside chunks.image_info as JSON; no migration.
type ImageAttrs struct {
	Schema string          `json:"schema"`
	Source ImageAttrSource `json:"source"`
	Attrs  map[string]any  `json:"attrs,omitempty"`
}
