package transformationenvironments

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// UpdateTransformationEnvironmentService replaces an environment's settings. Every setting is
// sent as given, so set them all: an unset UseCustomBranch becomes false.
type UpdateTransformationEnvironmentService struct {
	httputils.HTTPService
	environmentFields

	projectID     *int64
	environmentID *int64
}

// ProjectID sets the project.
func (s *UpdateTransformationEnvironmentService) ProjectID(value int64) *UpdateTransformationEnvironmentService {
	s.projectID = &value

	return s
}

// EnvironmentID sets the environment to update.
func (s *UpdateTransformationEnvironmentService) EnvironmentID(value int64) *UpdateTransformationEnvironmentService {
	s.environmentID = &value

	return s
}

// Name sets the environment's name, unique within the project.
func (s *UpdateTransformationEnvironmentService) Name(value string) *UpdateTransformationEnvironmentService {
	s.name = &value

	return s
}

// Type sets EnvironmentTypeStaging or EnvironmentTypeProduction.
func (s *UpdateTransformationEnvironmentService) Type(value string) *UpdateTransformationEnvironmentService {
	s.environmentType = &value

	return s
}

// UseCustomBranch builds from CustomBranchName instead of the repository's default branch. Left
// unset, the API takes false.
func (s *UpdateTransformationEnvironmentService) UseCustomBranch(value bool) *UpdateTransformationEnvironmentService {
	s.useCustomBranch = &value

	return s
}

// CustomBranchName sets the branch to build from when UseCustomBranch is true.
func (s *UpdateTransformationEnvironmentService) CustomBranchName(value string) *UpdateTransformationEnvironmentService {
	s.customBranchName = &value

	return s
}

// DefaultSchema sets the schema dbt builds into, unique per Destination.
func (s *UpdateTransformationEnvironmentService) DefaultSchema(value string) *UpdateTransformationEnvironmentService {
	s.defaultSchema = &value

	return s
}

// DestinationID sets the Destination dbt runs against.
func (s *UpdateTransformationEnvironmentService) DestinationID(value int64) *UpdateTransformationEnvironmentService {
	s.destinationID = &value

	return s
}

// Do updates the environment.
func (s *UpdateTransformationEnvironmentService) Do(ctx context.Context) (EnvironmentResponse, error) {
	var response EnvironmentResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	if s.environmentID == nil {
		return response, errors.New("hevo: missing required environmentID")
	}

	path := environmentPath(*s.projectID, *s.environmentID)
	err := s.HTTPService.Do(ctx, http.MethodPut, path, s.request(), nil, &response)

	return response, err
}
