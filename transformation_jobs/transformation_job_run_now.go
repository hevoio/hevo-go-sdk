package transformationjobs

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
	transformationruns "github.com/hevoio/hevo-go-sdk/transformation_runs"
)

// RunTransformationJobNowService queues a run of a job. The response is Accepted with the run's id;
// the API answers 409 while the job has a run in progress.
type RunTransformationJobNowService struct {
	httputils.HTTPService

	jobID         *int64
	gitSha        *string
	gitBranch     *string
	pullRequestID *int64
}

// JobID sets the job.
func (s *RunTransformationJobNowService) JobID(value int64) *RunTransformationJobNowService {
	s.jobID = &value

	return s
}

// GitSha sets the 40-character commit a CI job builds. CI jobs take all three Git settings or
// none; DEPLOY jobs take none.
func (s *RunTransformationJobNowService) GitSha(value string) *RunTransformationJobNowService {
	s.gitSha = &value

	return s
}

// GitBranch sets the pull request's branch of a CI run.
func (s *RunTransformationJobNowService) GitBranch(value string) *RunTransformationJobNowService {
	s.gitBranch = &value

	return s
}

// PullRequestID sets the open pull request of a CI run.
func (s *RunTransformationJobNowService) PullRequestID(value int64) *RunTransformationJobNowService {
	s.pullRequestID = &value

	return s
}

// Do sends the request.
func (s *RunTransformationJobNowService) Do(ctx context.Context) (transformationruns.RunResponse, error) {
	var response transformationruns.RunResponse

	if s.jobID == nil {
		return response, errors.New("hevo: missing required jobID")
	}

	req := &jobRunNowRequest{GitSha: s.gitSha, GitBranch: s.gitBranch, PullRequestID: s.pullRequestID}
	err := s.HTTPService.Do(ctx, http.MethodPost, jobPath(*s.jobID, "/run-now"), req, nil, &response)

	return response, err
}
