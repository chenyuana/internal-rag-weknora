package service

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/searchutil"
	"github.com/stretchr/testify/require"
)

func TestPDFPageImageRequest(t *testing.T) {
	match := searchutil.MatchPDFPageImageRequest("非密★part 8 - airplane cost estimation - design development manufacturing and operating appendix B.pdf 第8页的图片内容是什么")
	require.Len(t, match, 4)
	require.Contains(t, match[1], "appendix B.pdf")
	require.Equal(t, "8", match[3])

	match = searchutil.MatchPDFPageImageRequest("请问《AC_20-184.pdf》的书内第 G-1 页的图是什么？")
	require.Len(t, match, 4)
	require.Equal(t, "AC_20-184.pdf", match[1])
	require.Equal(t, "书内", match[2])
	require.Equal(t, "G-1", match[3])

	require.Nil(t, searchutil.MatchPDFPageImageRequest("喷气发动机价格怎么估算？"))
	require.Nil(t, searchutil.MatchPDFPageImageRequest("AC_20-184.pdf 第 8 页讲了什么？"))
}
