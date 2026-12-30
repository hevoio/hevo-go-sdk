package transformationruns

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// GetTransformationRunService reads one run.
type GetTransformationRunService struct {
	httputils.HTTPService

	runID *string
}

// RunID sets the run.
func (s *GetTransformationRunService) RunID(value string) *GetTransformationRunService {
	s.runID = &value

	return s
}

// Do sends the request.
func (s *GetTransformationRunService) Do(ctx context.Context) (RunResponse, error) {
	var response RunResponse

	if s.runID == nil {
		return response, errors.New("hevo: missing required runID")
	}

	err := s.HTTPService.Do(ctx, http.MethodGet, runPath(*s.runID, ""), nil, nil, &response)

	return response, err
}
