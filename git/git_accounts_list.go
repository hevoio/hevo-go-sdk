package git

import (
	"context"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// ListGitAccountsService lists the GitHub accounts the caller can link projects from, one page at
// a time.
type ListGitAccountsService struct {
	httputils.HTTPService

	limit  *int
	cursor *string
}

// Limit sets the page size, from 1 to 500. The default is 100.
func (s *ListGitAccountsService) Limit(value int) *ListGitAccountsService {
	s.limit = &value

	return s
}

// Cursor asks for the page after the one whose NextCursor it is.
func (s *ListGitAccountsService) Cursor(value string) *ListGitAccountsService {
	s.cursor = &value

	return s
}

// Do reads one page.
func (s *ListGitAccountsService) Do(ctx context.Context) (GitAccountsListResponse, error) {
	var response GitAccountsListResponse

	queries := httputils.PageQueries(s.limit, s.cursor)
	err := s.HTTPService.Do(ctx, http.MethodGet, gitAccountsPath, nil, queries, &response)

	return response, err
}
