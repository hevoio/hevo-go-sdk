package transformationprojects

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// DeleteTransformationProjectService deletes a project with its environments and jobs. The
// response is Accepted: the project reads as not found at once, and its jobs and Git Clone SSH key
// are removed in the background.
type DeleteTransformationProjectService struct {
	httputils.HTTPService

	projectID *int64
}

// ProjectID sets the project.
func (s *DeleteTransformationProjectService) ProjectID(value int64) *DeleteTransformationProjectService {
	s.projectID = &value

	return s
}

// Do sends the request.
func (s *DeleteTransformationProjectService) Do(ctx context.Context) (ProjectResponse, error) {
	var response ProjectResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	err := s.HTTPService.Do(ctx, http.MethodDelete, projectPath(*s.projectID), nil, nil, &response)

	return response, err
}
