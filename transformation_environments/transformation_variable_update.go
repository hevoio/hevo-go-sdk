package transformationenvironments

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// UpdateTransformationVariableService replaces all of a variable's values: a value left unset is
// removed. Sending SecretMask keeps a secret's stored value.
type UpdateTransformationVariableService struct {
	httputils.HTTPService

	projectID           *int64
	key                 *string
	projectDefaultValue *string
	environmentValues   []EnvironmentValue
}

// ProjectID sets the project.
func (s *UpdateTransformationVariableService) ProjectID(value int64) *UpdateTransformationVariableService {
	s.projectID = &value

	return s
}

// Key sets the variable to update.
func (s *UpdateTransformationVariableService) Key(value string) *UpdateTransformationVariableService {
	s.key = &value

	return s
}

// ProjectDefaultValue sets the value used where an environment has none.
func (s *UpdateTransformationVariableService) ProjectDefaultValue(value string) *UpdateTransformationVariableService {
	s.projectDefaultValue = &value

	return s
}

// EnvironmentValue sets the variable's value in one environment. Call it once per environment.
func (s *UpdateTransformationVariableService) EnvironmentValue(environmentID int64, value string) *UpdateTransformationVariableService {
	s.environmentValues = append(s.environmentValues, EnvironmentValue{EnvironmentID: environmentID, Value: value})

	return s
}

// Do updates the variable.
func (s *UpdateTransformationVariableService) Do(ctx context.Context) (VariableResponse, error) {
	var response VariableResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	if s.key == nil {
		return response, errors.New("hevo: missing required key")
	}

	req := &variableRequest{ProjectDefaultValue: s.projectDefaultValue, EnvironmentValues: s.environmentValues}
	err := s.HTTPService.Do(ctx, http.MethodPut, variablePath(*s.projectID, *s.key), req, nil, &response)

	return response, err
}
