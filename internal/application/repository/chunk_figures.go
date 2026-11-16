package repository

import (
	"context"
	"regexp"
	"strings"

	"github.com/Tencent/WeKnora/internal/types"
	"gorm.io/gorm"
)

// FindFigureChunks searches caption candidates inside an already authorized KB.
func (r *chunkRepository) FindFigureChunks(ctx context.Context, scope types.KnowledgeSearchScope, params types.SearchParams, number, title string) ([]*types.Chunk, error) {
	documents := r.db.WithContext(ctx).Table("knowledges").Select("id").
		Where("tenant_id = ? AND knowledge_base_id = ? AND deleted_at IS NULL AND enable_status = ? AND parse_status = ?", scope.TenantID, scope.KBID, "enabled", types.ParseStatusCompleted)
	if title != "" {
		// Split books can carry the full title only on their front matter.
		var frontMatter []string
		err := documents.Session(&gorm.Session{}).Select("file_name").
			Where("LOWER(file_name) LIKE ? ESCAPE '!'", "%!_fm.pdf").
			Where("id IN (?)", r.db.Model(&types.Chunk{}).Select("knowledge_id").
				Where("tenant_id = ? AND knowledge_base_id = ? AND is_enabled = ? AND chunk_type = ?", scope.TenantID, scope.KBID, true, types.ChunkTypeText).
				Where("chunk_index BETWEEN 0 AND 2 AND LOWER(content) LIKE ? ESCAPE '!'", escapeFigureLike(title)+"%")).
			Limit(2).Pluck("file_name", &frontMatter).Error
		if err != nil {
			return nil, err
		}
		titlePattern := "%" + escapeFigureLike(title) + "%"
		if len(frontMatter) == 1 && splitBookFrontMatter.MatchString(frontMatter[0]) {
			prefix := strings.TrimSuffix(strings.ToLower(frontMatter[0]), "_fm.pdf")
			documents = documents.Where("(LOWER(title) LIKE ? ESCAPE '!' OR LOWER(file_name) LIKE ? ESCAPE '!' OR LOWER(file_name) LIKE ? ESCAPE '!')",
				titlePattern, titlePattern, escapeFigureLike(prefix)+"!_%.pdf")
		} else {
			documents = documents.Where("(LOWER(title) LIKE ? ESCAPE '!' OR LOWER(file_name) LIKE ? ESCAPE '!')", titlePattern, titlePattern)
		}
	}
	query := r.db.WithContext(ctx).Model(&types.Chunk{}).
		Where("chunks.tenant_id = ? AND chunks.knowledge_base_id = ? AND chunks.is_enabled = ? AND chunks.chunk_type = ?", scope.TenantID, scope.KBID, true, types.ChunkTypeText).
		Where("knowledge_id IN (?)", documents)

	if len(params.KnowledgeIDs) > 0 {
		query = query.Where("knowledge_id IN ?", params.KnowledgeIDs)
	}
	if len(params.TagIDs) > 0 {
		query = query.Where("tag_id IN ?", params.TagIDs)
	}
	if len(params.ScopeTagIDs) > 0 {
		query = query.Where("tag_id IN ?", params.ScopeTagIDs)
	}
	var captions []*types.Chunk
	err := query.Session(&gorm.Session{}).
		Where("(LOWER(TRIM(content)) LIKE ? OR TRIM(content) LIKE ?) AND (LOWER(content) LIKE ? OR LOWER(content) LIKE ?)", "fig%", "图%", "%"+number+"%", "%"+strings.ReplaceAll(number, ".", "．")+"%").
		Order("knowledge_id, chunk_index, id").Limit(32).Find(&captions).Error
	if err != nil {
		return nil, err
	}

	results := captions
	for _, caption := range captions {
		var next []*types.Chunk
		err := query.Session(&gorm.Session{}).
			Where("knowledge_id = ? AND chunk_index = ?", caption.KnowledgeID, caption.ChunkIndex+1).
			Order("id").Limit(1).Find(&next).Error
		if err != nil {
			return nil, err
		}
		results = append(results, next...)
	}
	return results, nil
}

var splitBookFrontMatter = regexp.MustCompile(`(?i)^[a-z0-9-]+_fm\.pdf$`)

func escapeFigureLike(value string) string {
	return strings.NewReplacer("!", "!!", "_", "!_", "%", "!%").Replace(strings.ToLower(value))
}
