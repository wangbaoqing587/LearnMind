// Adapted from upstream internal/types/chunk.go (MIT). See licenses/ThirdPartyNotices.txt.
package types

// ChunkType 定义了不同类型的 Chunk
type ChunkType = string

// ImageInfo 表示与 Chunk 关联的图片信息
type ImageInfo struct {
	// SHA256 identifies the exact stored image bytes across parser and preview.
	SHA256 string `json:"sha256,omitempty"`
	// 图片URL（COS）
	URL string `json:"url"          gorm:"type:text"`
	// 原始图片URL
	OriginalURL string `json:"original_url" gorm:"type:text"`
	// 图片在文本中的开始位置
	StartPos int `json:"start_pos"`
	// 图片在文本中的结束位置
	EndPos int `json:"end_pos"`
	// 图片描述
	Caption string `json:"caption"`
	// 图片OCR文本
	OCRText string `json:"ocr_text"`
	// Attrs 保存描述轮的图片观察结果（见 ImageAttrs / ImageAttrRegistry）和解析器 source.* 来源位置。
	// 只记录模型确实回答了的属性：观察失败或取值非法的属性不会写入默认值，而是直接缺键，
	// 因此读取方必须用 ImageAttrs.Observed 区分「未观察到」与「观察到了负值」。
	// 该字段以 JSON 存储在 chunks.image_info 中，无需迁移；属性观察能力上线前写入的
	// 行会缺省为空，读取方必须容忍空值。
	Attrs ImageAttrs `json:"attrs,omitempty"`
}
