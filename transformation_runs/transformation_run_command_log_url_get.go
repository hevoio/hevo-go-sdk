package transformationruns

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// GetTransformationRunCommandLogURLService returns a short-lived link to one command's log.
type GetTransformationRunCommandLogURLService struct {
	httputils.HTTPService

	runID     *string
	commandID *int64
}

// RunID sets the run.
func (s *GetTransformationRunCommandLogURLService) RunID(value string) *GetTransformationRunCommandLogURLService {
	s.runID = &value

	return s
}

// CommandID sets the command, from ListTransformationRunCommands.
func (s *GetTransformationRunCommandLogURLService) CommandID(value int64) *GetTransformationRunCommandLogURLService {
	s.commandID = &value

	return s
}

// Do sends the request.
func (s *GetTransformationRunCommandLogURLService) Do(ctx context.Context) (CommandLogURLResponse, error) {
	var response CommandLogURLResponse

	if s.runID == nil {
		return response, errors.New("hevo: missing required runID")
	}

	if s.commandID == nil {
		return response, errors.New("hevo: missing required commandID")
	}

	path := runPath(*s.runID, fmt.Sprintf("/commands/%d/logs/download", *s.commandID))
	err := s.HTTPService.Do(ctx, http.MethodGet, path, nil, nil, &response)

	return response, err
}
