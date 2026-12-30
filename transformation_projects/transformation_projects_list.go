package transformationprojects

import (
	"context"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// ListTransformationProjectsService lists the team's projects one page at a time, newest first.
type ListTransformationProjectsService struct {
	httputils.HTTPService

	limit  *int
	cursor *string
}

// Limit sets the page size, from 1 to 500. The default is 100. Keep it the same on every page.
func (s *ListTransformationProjectsService) Limit(value int) *ListTransformationProjectsService {
	s.limit = &value

	return s
}

// Cursor asks for the page after the one whose NextCursor it is.
func (s *ListTransformationProjectsService) Cursor(value string) *ListTransformationProjectsService {
	s.cursor = &value

	return s
}

// Do reads one page.
func (s *ListTransformationProjectsService) Do(ctx context.Context) (ProjectsListResponse, error) {
	var response ProjectsListResponse

	queries := httputils.PageQueries(s.limit, s.cursor)
	err := s.HTTPService.Do(ctx, http.MethodGet, projectsPath, nil, queries, &response)

	return response, err
}
