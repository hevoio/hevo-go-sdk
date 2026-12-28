package transformationruns

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// ListTransformationRunArtifactsService lists the files a run produced one page at a time.
type ListTransformationRunArtifactsService struct {
	httputils.HTTPService

	runID  *string
	limit  *int
	cursor *string
}

// RunID sets the run.
func (s *ListTransformationRunArtifactsService) RunID(value string) *ListTransformationRunArtifactsService {
	s.runID = &value

	return s
}

// Limit sets the page size, from 1 to 500. The default is 100. Keep it the same on every page.
func (s *ListTransformationRunArtifactsService) Limit(value int) *ListTransformationRunArtifactsService {
	s.limit = &value

	return s
}

// Cursor asks for the page after the one whose NextCursor it is.
func (s *ListTransformationRunArtifactsService) Cursor(value string) *ListTransformationRunArtifactsService {
	s.cursor = &value

	return s
}

// Do reads one page.
func (s *ListTransformationRunArtifactsService) Do(ctx context.Context) (RunArtifactsListResponse, error) {
	var response RunArtifactsListResponse

	if s.runID == nil {
		return response, errors.New("hevo: missing required runID")
	}

	queries := httputils.PageQueries(s.limit, s.cursor)
	err := s.HTTPService.Do(ctx, http.MethodGet, runPath(*s.runID, "/artifacts"), nil, queries, &response)

	return response, err
}
