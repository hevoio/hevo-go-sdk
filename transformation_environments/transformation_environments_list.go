package transformationenvironments

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// ListTransformationEnvironmentsService lists a project's environments one page at a time,
// newest first.
type ListTransformationEnvironmentsService struct {
	httputils.HTTPService

	projectID *int64
	limit     *int
	cursor    *string
}

// ProjectID sets the project.
func (s *ListTransformationEnvironmentsService) ProjectID(value int64) *ListTransformationEnvironmentsService {
	s.projectID = &value

	return s
}

// Limit sets the page size, from 1 to 500. The default is 100. Keep it the same on every page.
func (s *ListTransformationEnvironmentsService) Limit(value int) *ListTransformationEnvironmentsService {
	s.limit = &value

	return s
}

// Cursor asks for the page after the one whose NextCursor it is.
func (s *ListTransformationEnvironmentsService) Cursor(value string) *ListTransformationEnvironmentsService {
	s.cursor = &value

	return s
}

// Do reads one page.
func (s *ListTransformationEnvironmentsService) Do(ctx context.Context) (EnvironmentsListResponse, error) {
	var response EnvironmentsListResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	queries := httputils.PageQueries(s.limit, s.cursor)
	err := s.HTTPService.Do(ctx, http.MethodGet, environmentsPath(*s.projectID), nil, queries, &response)

	return response, err
}
