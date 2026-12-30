package transformationjobs

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
	transformationruns "github.com/hevoio/hevo-go-sdk/transformation_runs"
)

// ListTransformationJobRunsService lists a job's runs one page at a time, newest first.
type ListTransformationJobRunsService struct {
	httputils.HTTPService

	jobID     *int64
	statuses  []string
	triggers  []string
	gitBranch *string
	limit     *int
	cursor    *string
}

// JobID sets the job.
func (s *ListTransformationJobRunsService) JobID(value int64) *ListTransformationJobRunsService {
	s.jobID = &value

	return s
}

// Statuses keeps only runs in these statuses; see the transformationruns.RunStatus constants.
func (s *ListTransformationJobRunsService) Statuses(values ...string) *ListTransformationJobRunsService {
	s.statuses = values

	return s
}

// Triggers keeps only runs started by these triggers.
func (s *ListTransformationJobRunsService) Triggers(values ...string) *ListTransformationJobRunsService {
	s.triggers = values

	return s
}

// GitBranch keeps only runs of this source branch.
func (s *ListTransformationJobRunsService) GitBranch(value string) *ListTransformationJobRunsService {
	s.gitBranch = &value

	return s
}

// Limit sets the page size, from 1 to 500. The default is 100. Keep it the same on every page.
func (s *ListTransformationJobRunsService) Limit(value int) *ListTransformationJobRunsService {
	s.limit = &value

	return s
}

// Cursor asks for the page after the one whose NextCursor it is.
func (s *ListTransformationJobRunsService) Cursor(value string) *ListTransformationJobRunsService {
	s.cursor = &value

	return s
}

// Do reads one page.
func (s *ListTransformationJobRunsService) Do(ctx context.Context) (transformationruns.RunsListResponse, error) {
	var response transformationruns.RunsListResponse

	if s.jobID == nil {
		return response, errors.New("hevo: missing required jobID")
	}

	queries := httputils.PageQueries(s.limit, s.cursor)
	for _, status := range s.statuses {
		queries.Add("status", status)
	}

	for _, trigger := range s.triggers {
		queries.Add("trigger", trigger)
	}

	if s.gitBranch != nil {
		queries.Set("git_branch", *s.gitBranch)
	}

	err := s.HTTPService.Do(ctx, http.MethodGet, jobPath(*s.jobID, "/run-history"), nil, queries, &response)

	return response, err
}
