package transformationruns

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// CancelTransformationRunService asks a run in progress to stop. The response is Accepted and the run reports CANCELING until it stops.
type CancelTransformationRunService struct {
	httputils.HTTPService

	runID *string
}

// RunID sets the run.
func (s *CancelTransformationRunService) RunID(value string) *CancelTransformationRunService {
	s.runID = &value

	return s
}

// Do sends the request.
func (s *CancelTransformationRunService) Do(ctx context.Context) (RunResponse, error) {
	var response RunResponse

	if s.runID == nil {
		return response, errors.New("hevo: missing required runID")
	}

	err := s.HTTPService.Do(ctx, http.MethodPost, runPath(*s.runID, "/cancel"), nil, nil, &response)

	return response, err
}
