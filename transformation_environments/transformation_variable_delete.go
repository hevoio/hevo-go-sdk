package transformationenvironments

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// DeleteTransformationVariableService deletes a variable from every environment.
type DeleteTransformationVariableService struct {
	httputils.HTTPService

	projectID *int64
	key       *string
}

// ProjectID sets the project.
func (s *DeleteTransformationVariableService) ProjectID(value int64) *DeleteTransformationVariableService {
	s.projectID = &value

	return s
}

// Key sets the variable's key.
func (s *DeleteTransformationVariableService) Key(value string) *DeleteTransformationVariableService {
	s.key = &value

	return s
}

// Do sends the request.
func (s *DeleteTransformationVariableService) Do(ctx context.Context) (VariableResponse, error) {
	var response VariableResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	if s.key == nil {
		return response, errors.New("hevo: missing required key")
	}

	err := s.HTTPService.Do(ctx, http.MethodDelete, variablePath(*s.projectID, *s.key), nil, nil, &response)

	return response, err
}
