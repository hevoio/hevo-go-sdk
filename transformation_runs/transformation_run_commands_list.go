package transformationruns

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// ListTransformationRunCommandsService lists a run's commands one page at a time, in execution order.
type ListTransformationRunCommandsService struct {
	httputils.HTTPService

	runID  *string
	limit  *int
	cursor *string
}

// RunID sets the run.
func (s *ListTransformationRunCommandsService) RunID(value string) *ListTransformationRunCommandsService {
	s.runID = &value

	return s
}

// Limit sets the page size, from 1 to 500. The default is 100. Keep it the same on every page.
func (s *ListTransformationRunCommandsService) Limit(value int) *ListTransformationRunCommandsService {
	s.limit = &value

	return s
}

// Cursor asks for the page after the one whose NextCursor it is.
func (s *ListTransformationRunCommandsService) Cursor(value string) *ListTransformationRunCommandsService {
	s.cursor = &value

	return s
}

// Do reads one page.
func (s *ListTransformationRunCommandsService) Do(ctx context.Context) (RunCommandsListResponse, error) {
	var response RunCommandsListResponse

	if s.runID == nil {
		return response, errors.New("hevo: missing required runID")
	}

	queries := httputils.PageQueries(s.limit, s.cursor)
	err := s.HTTPService.Do(ctx, http.MethodGet, runPath(*s.runID, "/commands"), nil, queries, &response)

	return response, err
}
