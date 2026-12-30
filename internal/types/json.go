// Adapted from upstream internal/types/json.go (MIT). See licenses/ThirdPartyNotices.txt.
package types

import (
	"encoding/json"
)

// JSON is a custom type that wraps json.RawMessage.
// Used for storing JSON data in the database.
type JSON json.RawMessage
