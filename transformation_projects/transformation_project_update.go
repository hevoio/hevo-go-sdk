package transformationprojects

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// UpdateTransformationProjectService renames a project or changes its subdirectory. The
// repository, Git provider and account can't be changed.
type UpdateTransformationProjectService struct {
	httputils.HTTPService

	projectID           *int64
	projectName         *string
	projectSubdirectory *string
}

// ProjectID sets the project to update.
func (s *UpdateTransformationProjectService) ProjectID(value int64) *UpdateTransformationProjectService {
	s.projectID = &value

	return s
}

// ProjectName sets the project's name. The API requires it on every update.
func (s *UpdateTransformationProjectService) ProjectName(value string) *UpdateTransformationProjectService {
	s.projectName = &value

	return s
}

// ProjectSubdirectory sets the dbt project's folder; an empty string clears it. Left unset, the
// current folder is kept.
func (s *UpdateTransformationProjectService) ProjectSubdirectory(value string) *UpdateTransformationProjectService {
	s.projectSubdirectory = &value

	return s
}

// Do updates the project.
func (s *UpdateTransformationProjectService) Do(ctx context.Context) (ProjectResponse, error) {
	var response ProjectResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	req := &projectUpdateRequest{ProjectName: s.projectName, ProjectSubdirectory: s.projectSubdirectory}
	err := s.HTTPService.Do(ctx, http.MethodPut, projectPath(*s.projectID), req, nil, &response)

	return response, err
}
