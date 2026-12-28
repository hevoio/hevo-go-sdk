package transformationenvironments

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// GetTransformationVariableService reads one variable. A DBT_ENV_SECRET_ variable's values come back as SecretMask.
type GetTransformationVariableService struct {
	httputils.HTTPService

	projectID *int64
	key       *string
}

// ProjectID sets the project.
func (s *GetTransformationVariableService) ProjectID(value int64) *GetTransformationVariableService {
	s.projectID = &value

	return s
}

// Key sets the variable's key.
func (s *GetTransformationVariableService) Key(value string) *GetTransformationVariableService {
	s.key = &value

	return s
}

// Do sends the request.
func (s *GetTransformationVariableService) Do(ctx context.Context) (VariableResponse, error) {
	var response VariableResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	if s.key == nil {
		return response, errors.New("hevo: missing required key")
	}

	err := s.HTTPService.Do(ctx, http.MethodGet, variablePath(*s.projectID, *s.key), nil, nil, &response)

	return response, err
}
