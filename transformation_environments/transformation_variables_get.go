package transformationenvironments

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// GetTransformationVariablesService reads a project's whole variables table. Values of
// DBT_ENV_SECRET_ variables come back as SecretMask.
type GetTransformationVariablesService struct {
	httputils.HTTPService

	projectID *int64
}

// ProjectID sets the project.
func (s *GetTransformationVariablesService) ProjectID(value int64) *GetTransformationVariablesService {
	s.projectID = &value

	return s
}

// Do sends the request.
func (s *GetTransformationVariablesService) Do(ctx context.Context) (VariablesResponse, error) {
	var response VariablesResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	err := s.HTTPService.Do(ctx, http.MethodGet, variablesPath(*s.projectID), nil, nil, &response)

	return response, err
}
