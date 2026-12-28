package transformationjobs

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// GetTransformationJobService reads one job with its settings.
type GetTransformationJobService struct {
	httputils.HTTPService

	jobID *int64
}

// JobID sets the job.
func (s *GetTransformationJobService) JobID(value int64) *GetTransformationJobService {
	s.jobID = &value

	return s
}

// Do sends the request.
func (s *GetTransformationJobService) Do(ctx context.Context) (JobResponse, error) {
	var response JobResponse

	if s.jobID == nil {
		return response, errors.New("hevo: missing required jobID")
	}

	err := s.HTTPService.Do(ctx, http.MethodGet, jobPath(*s.jobID, ""), nil, nil, &response)

	return response, err
}
