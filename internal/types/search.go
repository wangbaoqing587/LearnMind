// Adapted from upstream internal/types/search.go (MIT). See licenses/ThirdPartyNotices.txt.
package types

// MatchedImage retains an image vector hit's identity before context expansion
// replaces ImageInfo with all images in a surrounding text chunk.
type MatchedImage struct {
	ChunkID         string `json:"chunk_id"`
	KnowledgeBaseID string `json:"knowledge_base_id"`
	URL             string `json:"url"`
}

// SearchResult represents the search result
type SearchResult struct {
	// CitationSources retains independently citeable bodies after context expansion.
	CitationSources []*SearchResult `json:"-" gorm:"-"`
	// ID
	ID string `gorm:"column:id"              json:"id" extensions:"x-agent=chunk_id"`
	// Content
	Content string `gorm:"column:content"         json:"content" extensions:"x-agent,x-agent-max-runes=600"`
	// Knowledge ID
	KnowledgeID string `gorm:"column:knowledge_id"    json:"knowledge_id" extensions:"x-agent"`
	// Chunk index
	ChunkIndex int `gorm:"column:chunk_index"     json:"chunk_index" extensions:"x-agent"`
	// Knowledge title
	KnowledgeTitle string `gorm:"column:knowledge_title" json:"knowledge_title" extensions:"x-agent"`
	// Start at
	StartAt int `gorm:"column:start_at"        json:"start_at"`
	// End at
	EndAt int `gorm:"column:end_at"          json:"end_at"`
	// Seq
	Seq int `gorm:"column:seq"             json:"seq"`
	// Score
	Score float64 `                              json:"score" extensions:"x-agent"`
	// VectorScore is the engine's own similarity of a vector hit, before
	// fusion replaced Score with a rank-based one; 0 for other hits. See
	// IndexWithScore.VectorScore.
	VectorScore float64 `json:"-"`
	// Match type
	MatchType MatchType `                              json:"match_type" extensions:"x-agent"`
	// SubChunkIndex
	SubChunkID []string `                              json:"sub_chunk_id"`
	// Metadata
	Metadata map[string]string `                              json:"metadata"`

	// Chunk 类型
	ChunkType string `json:"chunk_type" extensions:"x-agent"`
	// 父 Chunk ID
	ParentChunkID string `json:"parent_chunk_id"`
	// 图片信息 (JSON 格式)
	ImageInfo string `json:"image_info"`
	// MatchedImages survives merging, deduplication and stored reference replay.
	// It contains storage references, never image bytes.
	MatchedImages []MatchedImage `json:"matched_images,omitempty" gorm:"-"`
	// EvidenceHandles records storage references that citation sources of this
	// result expose to the model even though merge scoping kept them out of
	// Content and ImageInfo. The message-scoped file proxy reads them as
	// retrieval evidence (#5069); prompts and UI do not consume them.
	EvidenceHandles []string `json:"evidence_handles,omitempty" gorm:"-"`

	// Knowledge file name
	// Used for file type knowledge, contains the original file name
	KnowledgeFilename string `json:"knowledge_filename"`

	// Knowledge source
	// Used to indicate the source of the knowledge, such as "url"
	KnowledgeSource string `json:"knowledge_source"`

	// KnowledgeChannel indicates through which channel the knowledge was ingested (web, api, wechat, etc.)
	KnowledgeChannel string `json:"knowledge_channel"`

	// ChunkMetadata stores chunk-level metadata (e.g., generated questions)
	ChunkMetadata JSON `json:"chunk_metadata,omitempty"`
	// SkipGeneratedQuestions keeps generated questions out of the rerank
	// passage. Search sets it when the knowledge base's question generation
	// switch is off, including bases that were turned off before the index
	// rows were disabled.
	SkipGeneratedQuestions bool `json:"-" gorm:"-"`
	// ContextHeader is the chunk's heading breadcrumb, part of what was
	// embedded (Chunk.EmbeddingContent) but not of Content. Internal only.
	ContextHeader string `json:"-"`

	// MatchedContent is the actual content that was matched in vector search
	// For FAQ: this is the matched question text (standard or similar question)
	MatchedContent string `json:"matched_content,omitempty"`

	// KnowledgeDescription is the description of the knowledge document
	KnowledgeDescription string `json:"knowledge_description,omitempty"`

	// KnowledgeCustomMetadata is user-authored context safe to expose to models.
	KnowledgeCustomMetadata string `json:"knowledge_custom_metadata,omitempty"`

	// KnowledgeBaseID is the ID of the knowledge base this result belongs to
	KnowledgeBaseID string `json:"knowledge_base_id,omitempty"`

	// SourceLocators point back into the original file for citation
	// navigation. Merged results carry the union of their chunks' locators.
	SourceLocators SourceLocators `json:"source_locators,omitempty"`

	// ContentRevision is the chunk edit revision at retrieval time.
	// Internal only: used by the merge pipeline to decide whether source
	// coordinates are still trustworthy.
	//
	// Zero means "never edited", so any construction path that forgets to carry
	// it over fails open to the position path. Results rebuilt from JSON (stored
	// message references) always land on zero because the field is not
	// serialized; the length invariant in chunkTrusted is the remaining guard
	// there. Keep the gorm column explicit so direct row scans populate it.
	ContentRevision int `gorm:"column:content_revision" json:"-"`

	// ContentRewritten reports that the merge pipeline replaced Content
	// (parent or neighbor expansion) after retrieval, so StartAt/EndAt no
	// longer describe the body. Internal only: used by the merge pipeline,
	// never serialized.
	ContentRewritten bool `json:"-"`
}
