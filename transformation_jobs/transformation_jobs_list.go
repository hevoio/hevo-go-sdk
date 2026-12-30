package transformationjobs

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// ListTransformationJobsService lists a project's jobs one page at a time, newest first. Pages
// carry each job's last and next run but not its settings; read those with GetTransformationJob.
type ListTransformationJobsService struct {
	httputils.HTTPService

	projectID *int64
	jobTypes  []string
	statuses  []string
	limit     *int
	cursor    *string
}

// ProjectID sets the project.
func (s *ListTransformationJobsService) ProjectID(value int64) *ListTransformationJobsService {
	s.projectID = &value

	return s
}

// JobTypes keeps only jobs of these types.
func (s *ListTransformationJobsService) JobTypes(values ...string) *ListTransformationJobsService {
	s.jobTypes = values

	return s
}

// Statuses keeps only jobs in these statuses.
func (s *ListTransformationJobsService) Statuses(values ...string) *ListTransformationJobsService {
	s.statuses = values

	return s
}

// Limit sets the page size, from 1 to 500. The default is 100. Keep it the same on every page.
func (s *ListTransformationJobsService) Limit(value int) *ListTransformationJobsService {
	s.limit = &value

	return s
}

// Cursor asks for the page after the one whose NextCursor it is.
func (s *ListTransformationJobsService) Cursor(value string) *ListTransformationJobsService {
	s.cursor = &value

	return s
}

// Do reads one page.
func (s *ListTransformationJobsService) Do(ctx context.Context) (JobsListResponse, error) {
	var response JobsListResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	queries := httputils.PageQueries(s.limit, s.cursor)
	for _, jobType := range s.jobTypes {
		queries.Add("job_type", jobType)
	}

	for _, status := range s.statuses {
		queries.Add("status", status)
	}

	path := fmt.Sprintf("%s/projects/%d", jobsPath, *s.projectID)
	err := s.HTTPService.Do(ctx, http.MethodGet, path, nil, queries, &response)

	return response, err
}
