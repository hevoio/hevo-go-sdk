package transformationjobs

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// DeleteTransformationJobService deletes a job. The response is Accepted; the job reports DELETING, and keeps its name, until it is gone.
type DeleteTransformationJobService struct {
	httputils.HTTPService

	jobID *int64
}

// JobID sets the job.
func (s *DeleteTransformationJobService) JobID(value int64) *DeleteTransformationJobService {
	s.jobID = &value

	return s
}

// Do sends the request.
func (s *DeleteTransformationJobService) Do(ctx context.Context) (JobResponse, error) {
	var response JobResponse

	if s.jobID == nil {
		return response, errors.New("hevo: missing required jobID")
	}

	err := s.HTTPService.Do(ctx, http.MethodDelete, jobPath(*s.jobID, ""), nil, nil, &response)

	return response, err
}
