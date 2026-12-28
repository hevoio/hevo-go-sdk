package transformationenvironments

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// CreateTransformationVariableService adds a dbt variable to a project. It needs a project default
// or at least one environment value; the API answers 409 if the key exists.
type CreateTransformationVariableService struct {
	httputils.HTTPService

	projectID           *int64
	key                 *string
	projectDefaultValue *string
	environmentValues   []EnvironmentValue
}

// ProjectID sets the project.
func (s *CreateTransformationVariableService) ProjectID(value int64) *CreateTransformationVariableService {
	s.projectID = &value

	return s
}

// Key sets the variable's key: DBT_ followed by capital letters, digits and underscores.
func (s *CreateTransformationVariableService) Key(value string) *CreateTransformationVariableService {
	s.key = &value

	return s
}

// ProjectDefaultValue sets the value used where an environment has none.
func (s *CreateTransformationVariableService) ProjectDefaultValue(value string) *CreateTransformationVariableService {
	s.projectDefaultValue = &value

	return s
}

// EnvironmentValue sets the variable's value in one environment. Call it once per environment.
func (s *CreateTransformationVariableService) EnvironmentValue(environmentID int64, value string) *CreateTransformationVariableService {
	s.environmentValues = append(s.environmentValues, EnvironmentValue{EnvironmentID: environmentID, Value: value})

	return s
}

// Do creates the variable.
func (s *CreateTransformationVariableService) Do(ctx context.Context) (VariableResponse, error) {
	var response VariableResponse

	if s.projectID == nil {
		return response, errors.New("hevo: missing required projectID")
	}

	req := &variableRequest{
		Key:                 s.key,
		ProjectDefaultValue: s.projectDefaultValue,
		EnvironmentValues:   s.environmentValues,
	}
	err := s.HTTPService.Do(ctx, http.MethodPost, variablesPath(*s.projectID), req, nil, &response)

	return response, err
}
