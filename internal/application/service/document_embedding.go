package service

import (
	"encoding/json"
	"strings"

	"gorm.io/gorm"
)

// Adapted from the upstream project's ResolveEmbeddingModelKeys (MIT). A learner's model
// row is reused across edits, so its database ID alone cannot identify the
// vector space. Include public options such as dimensions, never credentials.
func (m Model) embeddingModelKey() string {
	identity, _ := json.Marshal(struct {
		Provider, URL, Name string
		Extra               map[string]string `json:",omitempty"`
	}{m.providerID(), strings.TrimRight(m.URL, "/"), m.Name, m.Extra})
	return digest(identity)
}

// Before this column existed, changing the embedding model requeued all
// ready documents in the same transaction. Attribute only existing vectors
// to the owner's last configured model. NULL means a legacy row, "" means
// keyword-only or unknown. Never assign unknown rows to a future model.
func migrateDocumentEmbeddingKeys(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		legacy := tx.Model(&Document{}).Where("embedding_model_key IS NULL")
		var models []Model
		if err := tx.Select("owner", "provider", "catalog", "url", "name", "extra").
			Where("kind = ? AND owner IN (?)", "embedding", legacy.Select("owner")).
			Find(&models).Error; err != nil {
			return err
		}
		for _, m := range models {
			if err := tx.Model(&Document{}).
				Where("embedding_model_key IS NULL AND owner = ? AND status = ?", m.Owner, "ready").
				Where("EXISTS (SELECT 1 FROM lite_embeddings WHERE knowledge_id = documents.id AND dimension > 0)").
				UpdateColumn("embedding_model_key", m.embeddingModelKey()).Error; err != nil {
				return err
			}
		}
		return tx.Model(&Document{}).Where("embedding_model_key IS NULL").UpdateColumn("embedding_model_key", "").Error
	})
}
