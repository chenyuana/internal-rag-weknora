package service

import (
	"reflect"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
)

func TestFigureEvidence(t *testing.T) {
	if got := figureNumbers("Show Fig. 12.3 and 图 4-2，再看 Figure 12.3"); !reflect.DeepEqual(got, []string{"12.3", "4-2"}) {
		t.Fatalf("figure numbers = %v", got)
	}
	caption := &types.Chunk{ID: "figure", KnowledgeID: "doc", ChunkIndex: 18, Content: "Fig. 12.3 Aircraft purchase price against OEM", Metadata: types.JSON(`{"page_end":8,"content_type":"figure","asset_ids":["asset"]}`)}
	body := &types.Chunk{ID: "body", KnowledgeID: "doc", ChunkIndex: 19, Content: "The plot covers 100–500 passengers.", Metadata: types.JSON(`{"page_start":8}`)}
	other := &types.Chunk{ID: "other", KnowledgeID: "different", ChunkIndex: 18, Content: "Fig. 12.30 Another caption"}
	gotCaption, gotBody := selectFigureEvidence([]*types.Chunk{caption, body, other}, "12.3")
	if gotCaption != caption || gotBody != body {
		t.Fatalf("expected caption and same-page prose, got %v %v", gotCaption, gotBody)
	}
	other.Content = "Figure 12.3 shows a result discussed here."
	gotCaption, _ = selectFigureEvidence([]*types.Chunk{caption, other}, "12.3")
	if gotCaption != caption {
		t.Fatal("a prose reference must not make an actual caption ambiguous")
	}
	other.Content = "Figure 12.3 Different document"
	other.Metadata = caption.Metadata
	gotCaption, _ = selectFigureEvidence([]*types.Chunk{caption, body, other}, "12.3")
	if gotCaption != nil {
		t.Fatal("ambiguous figure number should leave ordinary ranking in place")
	}
}
