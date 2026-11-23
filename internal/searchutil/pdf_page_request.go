package searchutil

import "regexp"

var pdfPageImageRequest = regexp.MustCompile(`(?i)^\s*(?:请问|请查看|请告诉我|请)?\s*[《“"]?([^\r\n《》“”"]+?\.pdf)[》”"]?\s*(?:的\s*)?(?:(pdf\s*(?:物理)?|物理|书内|印刷)\s*)?第\s*([a-z0-9]+(?:[-–][0-9]+)?)\s*页[^。！？?\r\n]*(?:图|image|figure)`)

// MatchPDFPageImageRequest returns the filename, page mode, and page label captures.
func MatchPDFPageImageRequest(query string) []string {
	return pdfPageImageRequest.FindStringSubmatch(query)
}
