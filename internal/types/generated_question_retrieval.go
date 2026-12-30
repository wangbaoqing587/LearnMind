// Adapted from upstream internal/types/generated_question_retrieval.go (MIT). See licenses/ThirdPartyNotices.txt.
package types

import (
	"fmt"
)

// GeneratedQuestionRowPredicate is the SQL form of IsGeneratedQuestionSource.
// alias is the table qualifier without a dot, or empty for an unqualified
// column. source_type is inlined; chunk ids are ASCII so length and substr
// agree on PostgreSQL and SQLite.
func GeneratedQuestionRowPredicate(alias string) string {
	col := func(name string) string {
		if alias == "" {
			return name
		}
		return alias + "." + name
	}
	return fmt.Sprintf(
		"%s = %d AND %s <> '' AND %s <> %s AND substr(%s, 1, length(%s) + 1) = %s || '-'",
		col("source_type"), int(ChunkSourceType),
		col("chunk_id"),
		col("source_id"), col("chunk_id"),
		col("source_id"), col("chunk_id"), col("chunk_id"),
	)
}
