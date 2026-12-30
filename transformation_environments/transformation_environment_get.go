package transformationenvironments

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// GetTransformationEnvironmentService reads one environment.
type GetTransformationEnvironmentService struct {
	httputils.HTTPService

	projectID     *int64
	environmentID *int64
}

// ProjectID sets the project.
func (s *GetTransformationEnvironmentService) ProjectID(value int64) *GetTransformationEnvironmentService {
	s.projectID = &value

	return s
}

// EnvironmentID sets the environment.
func (s *GetTransformationEnvironmentService) EnvironmentID(value int64) *GetTransformationEnvironmentService {
	s.environmentID = &value

	return s
}

// Do sends the request.
func (s *GetTransformationEnvironmentService) Do(ctx context.Context) (EnvironmentResponse, error) {
	var response EnvironmentResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	if s.environmentID == nil {
		return response, errors.New("hevo: missing required environmentID")
	}

	path := environmentPath(*s.projectID, *s.environmentID)
	err := s.HTTPService.Do(ctx, http.MethodGet, path, nil, nil, &response)

	return response, err
}
