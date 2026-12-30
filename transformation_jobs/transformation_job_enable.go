package transformationjobs

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// EnableTransformationJobService enables a DISABLED or FAILED job. The response is Accepted and the job reports ENABLING until it is ACTIVE.
type EnableTransformationJobService struct {
	httputils.HTTPService

	jobID *int64
}

// JobID sets the job.
func (s *EnableTransformationJobService) JobID(value int64) *EnableTransformationJobService {
	s.jobID = &value

	return s
}

// Do sends the request.
func (s *EnableTransformationJobService) Do(ctx context.Context) (JobResponse, error) {
	var response JobResponse

	if s.jobID == nil {
		return response, errors.New("hevo: missing required jobID")
	}

	err := s.HTTPService.Do(ctx, http.MethodPost, jobPath(*s.jobID, "/enable"), nil, nil, &response)

	return response, err
}
