package transformationjobs

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// DisableTransformationJobService stops a job's trigger. The response is Accepted and the job
// reports DISABLING until it is DISABLED.
type DisableTransformationJobService struct {
	httputils.HTTPService

	jobID                   *int64
	shouldCancelRunningJobs *bool
}

// JobID sets the job.
func (s *DisableTransformationJobService) JobID(value int64) *DisableTransformationJobService {
	s.jobID = &value

	return s
}

// ShouldCancelRunningJobs also cancels the job's run in progress.
func (s *DisableTransformationJobService) ShouldCancelRunningJobs(value bool) *DisableTransformationJobService {
	s.shouldCancelRunningJobs = &value

	return s
}

// Do sends the request.
func (s *DisableTransformationJobService) Do(ctx context.Context) (JobResponse, error) {
	var response JobResponse

	if s.jobID == nil {
		return response, errors.New("hevo: missing required jobID")
	}

	req := &jobDisableRequest{ShouldCancelRunningJobs: s.shouldCancelRunningJobs}
	err := s.HTTPService.Do(ctx, http.MethodPost, jobPath(*s.jobID, "/disable"), req, nil, &response)

	return response, err
}
