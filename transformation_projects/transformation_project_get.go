package transformationprojects

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// GetTransformationProjectService reads one project.
type GetTransformationProjectService struct {
	httputils.HTTPService

	projectID *int64
}

// ProjectID sets the project.
func (s *GetTransformationProjectService) ProjectID(value int64) *GetTransformationProjectService {
	s.projectID = &value

	return s
}

// Do sends the request.
func (s *GetTransformationProjectService) Do(ctx context.Context) (ProjectResponse, error) {
	var response ProjectResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	err := s.HTTPService.Do(ctx, http.MethodGet, projectPath(*s.projectID), nil, nil, &response)

	return response, err
}
