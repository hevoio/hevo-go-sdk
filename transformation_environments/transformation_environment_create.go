package transformationenvironments

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// CreateTransformationEnvironmentService adds an environment to a project.
type CreateTransformationEnvironmentService struct {
	httputils.HTTPService
	environmentFields

	projectID *int64
}

// ProjectID sets the project.
func (s *CreateTransformationEnvironmentService) ProjectID(value int64) *CreateTransformationEnvironmentService {
	s.projectID = &value

	return s
}

// Name sets the environment's name, unique within the project.
func (s *CreateTransformationEnvironmentService) Name(value string) *CreateTransformationEnvironmentService {
	s.name = &value

	return s
}

// Type sets EnvironmentTypeStaging or EnvironmentTypeProduction.
func (s *CreateTransformationEnvironmentService) Type(value string) *CreateTransformationEnvironmentService {
	s.environmentType = &value

	return s
}

// UseCustomBranch builds from CustomBranchName instead of the repository's default branch. Left
// unset, the API takes false.
func (s *CreateTransformationEnvironmentService) UseCustomBranch(value bool) *CreateTransformationEnvironmentService {
	s.useCustomBranch = &value

	return s
}

// CustomBranchName sets the branch to build from when UseCustomBranch is true.
func (s *CreateTransformationEnvironmentService) CustomBranchName(value string) *CreateTransformationEnvironmentService {
	s.customBranchName = &value

	return s
}

// DefaultSchema sets the schema dbt builds into, unique per Destination.
func (s *CreateTransformationEnvironmentService) DefaultSchema(value string) *CreateTransformationEnvironmentService {
	s.defaultSchema = &value

	return s
}

// DestinationID sets the Destination dbt runs against.
func (s *CreateTransformationEnvironmentService) DestinationID(value int64) *CreateTransformationEnvironmentService {
	s.destinationID = &value

	return s
}

// Do creates the environment.
func (s *CreateTransformationEnvironmentService) Do(ctx context.Context) (EnvironmentResponse, error) {
	var response EnvironmentResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	err := s.HTTPService.Do(ctx, http.MethodPost, environmentsPath(*s.projectID), s.request(), nil, &response)

	return response, err
}
