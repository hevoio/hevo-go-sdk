package transformationenvironments

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// DeleteTransformationEnvironmentService deletes an environment at once; active jobs that use it are disabled.
type DeleteTransformationEnvironmentService struct {
	httputils.HTTPService

	projectID     *int64
	environmentID *int64
}

// ProjectID sets the project.
func (s *DeleteTransformationEnvironmentService) ProjectID(value int64) *DeleteTransformationEnvironmentService {
	s.projectID = &value

	return s
}

// EnvironmentID sets the environment.
func (s *DeleteTransformationEnvironmentService) EnvironmentID(value int64) *DeleteTransformationEnvironmentService {
	s.environmentID = &value

	return s
}

// Do sends the request.
func (s *DeleteTransformationEnvironmentService) Do(ctx context.Context) (EnvironmentResponse, error) {
	var response EnvironmentResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	if s.environmentID == nil {
		return response, errors.New("hevo: missing required environmentID")
	}

	path := environmentPath(*s.projectID, *s.environmentID)
	err := s.HTTPService.Do(ctx, http.MethodDelete, path, nil, nil, &response)

	return response, err
}
