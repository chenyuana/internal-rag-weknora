package service

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
)

var figureReference = regexp.MustCompile(`(?i)(?:\bfig(?:ure)?\.?\s*|图\s*)([0-9]+(?:[.．-][0-9]+)*(?:[a-z])?)(?:[^0-9a-z.．-]|$)`)

var quotedFigureSource = regexp.MustCompile(`《([^《》]{3,160})》`)

func figureNumbers(question string) []string {
	var numbers []string
	seen := make(map[string]bool)
	for _, match := range figureReference.FindAllStringSubmatch(question, -1) {
		number := strings.ReplaceAll(strings.ToLower(match[1]), "．", ".")
		if !seen[number] {
			numbers = append(numbers, number)
			seen[number] = true
		}
	}
	if len(numbers) > 3 {
		return nil
	}
	return numbers
}

type figureChunkFinder interface {
	FindFigureChunks(context.Context, types.KnowledgeSearchScope, types.SearchParams, string, string) ([]*types.Chunk, error)
}

func captionFigureNumber(chunk *types.Chunk) string {
	caption, _, _ := strings.Cut(strings.TrimSpace(chunk.Content), "\n")
	match := figureReference.FindStringSubmatchIndex(caption)
	if len(match) == 0 || match[0] != 0 {
		return ""
	}
	return strings.ReplaceAll(strings.ToLower(caption[match[2]:match[3]]), "．", ".")
}

func hasFigureAsset(chunk *types.Chunk) bool {
	var metadata struct {
		ContentType string   `json:"content_type"`
		AssetIDs    []string `json:"asset_ids"`
	}
	_ = json.Unmarshal([]byte(chunk.Metadata), &metadata)
	return (metadata.ContentType == "figure" && len(metadata.AssetIDs) > 0) ||
		strings.Contains(chunk.Content, "![")
}

func figureChunkPage(chunk *types.Chunk, key string) int {
	var metadata map[string]json.RawMessage
	if json.Unmarshal([]byte(chunk.Metadata), &metadata) != nil {
		return 0
	}
	var page int
	_ = json.Unmarshal(metadata[key], &page)
	return page
}

func (s *knowledgeBaseService) findFigureEvidence(ctx context.Context, kbs []*types.KnowledgeBase, params types.SearchParams) []*types.IndexWithScore {
	finder, ok := s.chunkRepo.(figureChunkFinder)
	if !ok || params.OnlyRecommended || params.DisableKeywordsMatch {
		return nil
	}
	query := params.OriginalQuery
	if query == "" {
		query = params.QueryText
	}
	title := ""
	if match := quotedFigureSource.FindAllStringSubmatch(query, 2); len(match) == 1 && len(params.KnowledgeIDs) == 0 {
		title = strings.TrimSpace(match[0][1])
	}
	var evidence []*types.IndexWithScore
	for _, number := range figureNumbers(query) {
		var candidates []*types.Chunk
		for _, kb := range kbs {
			if kb == nil || kb.Type == types.KnowledgeBaseTypeFAQ {
				continue
			}
			rows, err := finder.FindFigureChunks(ctx, types.KnowledgeSearchScope{TenantID: kb.TenantID, KBID: kb.ID}, params, number, title)
			if err != nil {
				logger.Warnf(ctx, "Figure caption lookup failed: %v", err)
				return nil
			}
			candidates = append(candidates, rows...)
		}
		caption, companion := selectFigureEvidence(candidates, number)
		for _, chunk := range []*types.Chunk{caption, companion} {
			if chunk != nil {
				evidence = append(evidence, &types.IndexWithScore{
					ChunkID: chunk.ID, KnowledgeID: chunk.KnowledgeID,
					Score: 1, MatchType: types.MatchTypeKeywords,
				})
			}
		}
	}
	return evidence
}

func selectFigureEvidence(candidates []*types.Chunk, number string) (caption, companion *types.Chunk) {
	for _, chunk := range candidates {
		if captionFigureNumber(chunk) != number || !hasFigureAsset(chunk) {
			continue
		}
		if caption != nil && chunk.ID != caption.ID {
			return nil, nil
		}
		caption = chunk
	}
	if caption == nil {
		return nil, nil
	}
	page := figureChunkPage(caption, "page_end")
	for _, chunk := range candidates {
		if page > 0 && chunk.KnowledgeID == caption.KnowledgeID &&
			chunk.ChunkIndex == caption.ChunkIndex+1 && figureChunkPage(chunk, "page_start") == page &&
			(captionFigureNumber(chunk) == "" || !hasFigureAsset(chunk)) {
			return caption, chunk
		}
	}
	return caption, nil
}
