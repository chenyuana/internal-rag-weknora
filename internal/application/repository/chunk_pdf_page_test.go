package repository

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
)

func TestFindPDFPageImagesScopesDocumentAndPage(t *testing.T) {
	db := setupChunkTestDB(t)
	require.NoError(t, db.AutoMigrate(&types.Knowledge{}))
	repo := &chunkRepository{db: db}
	scope := types.KnowledgeSearchScope{TenantID: 1, KBID: "kb"}
	for _, doc := range []types.Knowledge{
		{ID: "main", TenantID: 1, KnowledgeBaseID: "kb", FileName: "★非密★Operating.pdf"},
		{ID: "appendix", TenantID: 1, KnowledgeBaseID: "kb", FileName: "★非密★Operating Appendix B.pdf",
			Metadata: types.JSON(`{"internal_rag_pdf_page_map":{"page_count":8,"labels":{"8":"328"}}}`)},
	} {
		doc.EnableStatus = "enabled"
		doc.ParseStatus = types.ParseStatusCompleted
		require.NoError(t, db.Create(&doc).Error)
	}

	for _, sample := range []struct{ doc, page, kind string }{
		{"main", "8", "figure"}, {"appendix", "7", "figure"},
		{"appendix", "8", "text"}, {"appendix", "8", "figure"},
	} {
		chunk := makeChunk("kb", sample.doc, types.ChunkTypeText)
		chunk.Metadata = types.JSON(`{"page_start":` + sample.page + `,"page_end":` + sample.page + `,"content_type":"` + sample.kind + `"}`)
		require.NoError(t, db.Create(chunk).Error)
	}

	ctx := context.Background()
	filename := "非密★operating appendix B.pdf"
	for _, request := range []struct {
		label   string
		printed bool
	}{{"8", false}, {"328", true}} {
		count, chunks, err := repo.FindPDFPageImages(ctx, scope, types.SearchParams{}, filename, request.label, request.printed)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		require.Len(t, chunks, 1)
		require.Equal(t, "appendix", chunks[0].KnowledgeID)
		require.Contains(t, string(chunks[0].Metadata), `"page_start":8`)
	}
	count, chunks, err := repo.FindPDFPageImages(ctx, scope, types.SearchParams{}, filename, "999", false)
	require.NoError(t, err)
	require.Equal(t, 1, count)
	require.Empty(t, chunks)

	count, chunks, err = repo.FindPDFPageImages(ctx, scope, types.SearchParams{KnowledgeIDs: []string{"main"}}, filename, "8", false)
	require.NoError(t, err)
	require.Zero(t, count)
	require.Empty(t, chunks)
}
