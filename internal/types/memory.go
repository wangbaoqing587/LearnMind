// Adapted from upstream internal/types/memory.go (MIT). See licenses/ThirdPartyNotices.txt.
package types

// MemoryDisabledContextKey marks a request whose agent opted out of memory.
// The agent switch is per-request rather than per-scope, so it travels in the
// context instead of the database: the same user talking to two agents gets
// memory in one conversation and not the other.
//
// Exported because logger.CloneContext rebuilds contexts from an allowlist of
// keys, and the memory write path (extraction, explicit remember, document
// affinity) runs on the far side of one of those rebuilds. A key left
// unexported here would be silently dropped there, leaving an opted-out agent
// unable to read memory while still writing to it.
const MemoryDisabledContextKey ContextKey = "MemoryDisabled"
