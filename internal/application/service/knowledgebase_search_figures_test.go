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
	metadata := types.JSON(`{"page_end":8,"content_type":"figure","asset_ids":["asset"]}`)
	caption := &types.Chunk{ID: "figure", KnowledgeID: "doc", ChunkIndex: 18, Content: "Fig. 12.3 Aircraft purchase price against OEM", Metadata: metadata}
	body := &types.Chunk{ID: "body", KnowledgeID: "doc", ChunkIndex: 19, Content: "The plot covers 100–500 passengers.", Metadata: types.JSON(`{"page_start":8}`)}
	other := &types.Chunk{ID: "other", KnowledgeID: "different", ChunkIndex: 18, Content: "Fig. 12.30 Another caption"}
	gotCaptions, gotBody := selectFigureEvidence([]*types.Chunk{caption, body, other}, "12.3")
	if len(gotCaptions) != 1 || gotCaptions[0] != caption || gotBody != body {
		t.Fatalf("expected caption and same-page prose, got %v %v", gotCaptions, gotBody)
	}

	// A prose reference must not make an actual caption ambiguous.
	other.Content = "Figure 12.3 shows a result discussed here."
	gotCaptions, _ = selectFigureEvidence([]*types.Chunk{caption, other}, "12.3")
	if len(gotCaptions) != 1 || gotCaptions[0] != caption {
		t.Fatal("a prose reference must not make an actual caption ambiguous")
	}

	// Several captions for one number inside a document are one figure family
	// (Fig. 10.28 is drawn for C_Lmax 1.75 and 2.00; Fig. 9.20 has parts a-d).
	second := &types.Chunk{ID: "figure-2", KnowledgeID: "doc", ChunkIndex: 20, Content: "Fig. 12.3 Aircraft purchase price (condition B)", Metadata: metadata}
	gotCaptions, _ = selectFigureEvidence([]*types.Chunk{caption, body, second}, "12.3")
	if len(gotCaptions) != 2 || gotCaptions[0] != caption || gotCaptions[1] != second {
		t.Fatalf("expected both parts of the figure family, got %v", gotCaptions)
	}

	// The same number in a different document stays ambiguous.
	other.Content = "Figure 12.3 Different document"
	other.Metadata = metadata
	gotCaptions, _ = selectFigureEvidence([]*types.Chunk{caption, body, other}, "12.3")
	if gotCaptions != nil {
		t.Fatal("ambiguous figure number should leave ordinary ranking in place")
	}
}
