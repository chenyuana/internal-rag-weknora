package repository

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/Tencent/WeKnora/internal/types"
)

func normalizePDFFileName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	// Only ignore stars when they mark the classification prefix.
	withoutStars := strings.TrimLeft(name, "★☆")
	if strings.HasPrefix(withoutStars, "非密") {
		name = strings.TrimPrefix(withoutStars, "非密")
		name = strings.TrimLeft(name, "★☆ ")
	}
	return name
}

func (r *chunkRepository) FindPDFPageImages(ctx context.Context, scope types.KnowledgeSearchScope, params types.SearchParams, filename, label string, printed bool) (int, []*types.Chunk, error) {
	name := normalizePDFFileName(filename)
	query := r.db.WithContext(ctx).Model(&types.Knowledge{}).
		Where("tenant_id = ? AND knowledge_base_id = ? AND deleted_at IS NULL AND enable_status = ? AND parse_status = ?", scope.TenantID, scope.KBID, "enabled", types.ParseStatusCompleted).
		Where("LOWER(TRIM(file_name)) LIKE ? ESCAPE '!'", "%"+escapeFigureLike(name))
	if len(params.KnowledgeIDs) > 0 {
		query = query.Where("id IN ?", params.KnowledgeIDs)
	}
	var documents []types.Knowledge
	if err := query.Select("id", "file_name", "metadata").Find(&documents).Error; err != nil {
		return 0, nil, err
	}
	var matched []types.Knowledge
	for _, document := range documents {
		if normalizePDFFileName(document.FileName) == name {
			matched = append(matched, document)
		}
	}
	if len(matched) != 1 {
		return len(matched), nil, nil
	}
	document := matched[0]
	var metadata struct {
		PageMap types.PDFPageMap `json:"internal_rag_pdf_page_map"`
	}
	_ = json.Unmarshal(document.Metadata, &metadata)
	if printed {
		var pages []string
		for page, printedLabel := range metadata.PageMap.Labels {
			if strings.EqualFold(strings.ReplaceAll(printedLabel, "–", "-"), label) {
				pages = append(pages, page)
			}
		}
		if len(pages) != 1 {
			return 1, nil, nil
		}
		label = pages[0]
	}
	page, err := strconv.Atoi(label)
	if err != nil || page < 1 || (metadata.PageMap.PageCount > 0 && page > metadata.PageMap.PageCount) {
		return 1, nil, nil
	}
	pageValue := strconv.Itoa(page)
	chunksQuery := r.db.WithContext(ctx).Model(&types.Chunk{}).
		Where("tenant_id = ? AND knowledge_base_id = ? AND knowledge_id = ? AND deleted_at IS NULL AND is_enabled = ? AND chunk_type = ?", scope.TenantID, scope.KBID, document.ID, true, types.ChunkTypeText).
		Where("CAST(metadata ->> 'page_start' AS TEXT) = ? AND CAST(metadata ->> 'page_end' AS TEXT) = ? AND metadata ->> 'content_type' IN ?", pageValue, pageValue, []string{"figure", "image"})
	if len(params.TagIDs) > 0 {
		chunksQuery = chunksQuery.Where("tag_id IN ?", params.TagIDs)
	}
	if len(params.ScopeTagIDs) > 0 {
		chunksQuery = chunksQuery.Where("tag_id IN ?", params.ScopeTagIDs)
	}
	var chunks []*types.Chunk
	err = chunksQuery.Order("chunk_index, id").Limit(32).Find(&chunks).Error
	return 1, chunks, err
}
