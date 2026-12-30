// Adapted from upstream internal/types/quality_context.go (MIT). See licenses/ThirdPartyNotices.txt.
package types

// PrivateEvaluationContextKey suppresses sensitive payload logging in isolated evaluations.
// PrivateEvaluation is a server-only opt-out from telemetry that can contain
// raw payloads. It must also survive detached generation and worker contexts.
const PrivateEvaluationContextKey ContextKey = "PrivateEvaluation"
