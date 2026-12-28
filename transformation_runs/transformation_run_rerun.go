package transformationruns

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// RerunTransformationRunService starts a new run from a finished one, on the same commit. The response is Accepted; the API answers 409 while the job has a run in progress.
type RerunTransformationRunService struct {
	httputils.HTTPService

	runID *string
}

// RunID sets the run.
func (s *RerunTransformationRunService) RunID(value string) *RerunTransformationRunService {
	s.runID = &value

	return s
}

// Do sends the request.
func (s *RerunTransformationRunService) Do(ctx context.Context) (RunResponse, error) {
	var response RunResponse

	if s.runID == nil {
		return response, errors.New("hevo: missing required runID")
	}

	err := s.HTTPService.Do(ctx, http.MethodPost, runPath(*s.runID, "/rerun"), nil, nil, &response)

	return response, err
}
