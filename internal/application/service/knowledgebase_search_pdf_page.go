package service

import (
	"context"
	"strconv"
	"strings"

	"github.com/Tencent/WeKnora/internal/searchutil"
	"github.com/Tencent/WeKnora/internal/types"
)

type pageImageFinder interface {
	FindPDFPageImages(context.Context, types.KnowledgeSearchScope, types.SearchParams, string, string, bool) (int, []*types.Chunk, error)
}

func (s *knowledgeBaseService) searchPDFPageImages(ctx context.Context, kbs []*types.KnowledgeBase, params types.SearchParams) ([]*types.SearchResult, bool, error) {
	finder, ok := s.chunkRepo.(pageImageFinder)
	if !ok || params.OnlyRecommended || params.DisableKeywordsMatch {
		return nil, false, nil
	}
	query := params.OriginalQuery
	if query == "" {
		query = params.QueryText
	}
	match := searchutil.MatchPDFPageImageRequest(query)
	if match == nil {
		return nil, false, nil
	}

	mode, label := strings.TrimSpace(match[2]), strings.ReplaceAll(match[3], "–", "-")
	_, numberError := strconv.Atoi(label)
	printed := mode == "书内" || mode == "印刷" || (mode == "" && numberError != nil)
	var candidates []*types.IndexWithScore
	pageImageInfo := make(map[string]string)
	matches := 0
	for _, kb := range kbs {
		if kb == nil || kb.Type == types.KnowledgeBaseTypeFAQ {
			continue
		}
		count, chunks, err := finder.FindPDFPageImages(ctx, types.KnowledgeSearchScope{TenantID: kb.TenantID, KBID: kb.ID}, params, strings.TrimSpace(match[1]), label, printed)
		if err != nil {
			return nil, true, err
		}
		matches += count
		for _, chunk := range chunks {
			if hasFigureAsset(chunk) {
				pageImageInfo[chunk.ID] = string(chunk.ImageInfo)
				candidates = append(candidates, &types.IndexWithScore{
					ChunkID: chunk.ID, KnowledgeID: chunk.KnowledgeID, Score: 1, MatchType: types.MatchTypeKeywords,
				})
			}
		}
	}
	if matches != 1 || len(candidates) == 0 {
		return nil, true, nil
	}
	results, err := s.processSearchResults(ctx, candidates, true)
	for _, result := range results {
		result.ExactFigureEvidence = true
		result.ExactPageEvidence = true
		result.ImageInfo = pageImageInfo[result.ID]
	}
	return results, true, err
}
