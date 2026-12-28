// Package transformationenvironments manages a Transformation project's environments and its dbt
// variables.
package transformationenvironments

import (
	"fmt"
	"net/url"

	"github.com/hevoio/hevo-go-sdk/common"
)

// Environment types; a project has at most one of each.
const (
	EnvironmentTypeStaging    = "STAGING"
	EnvironmentTypeProduction = "PRODUCTION"
)

// SecretMask replaces the values of DBT_ENV_SECRET_ variables in responses. Sending it back keeps
// the stored value.
const SecretMask = "**********"

// Environment is one environment of a project. Ids are sequence ids; DestinationID is the Hevo
// Destination the environment's dbt runs build into.
type Environment struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Type             string `json:"type"`
	UseCustomBranch  bool   `json:"use_custom_branch"`
	CustomBranchName string `json:"custom_branch_name"`
	DefaultSchema    string `json:"default_schema"`
	DestinationID    int64  `json:"destination_id"`
	CreatedAt        int64  `json:"created_at"`
	CreatedBy        int64  `json:"created_by"`
}

// EnvironmentResponse is the response of create, details, update and delete.
type EnvironmentResponse struct {
	common.CommonResponse
	Data Environment `json:"data"`
}

// EnvironmentsListResponse is one page of environments.
type EnvironmentsListResponse struct {
	common.CommonResponse
	common.ListResponse
	Data []Environment `json:"data"`
}

// EnvironmentValue is a variable's value in one environment.
type EnvironmentValue struct {
	EnvironmentID int64  `json:"environment_id"`
	Value         string `json:"value"`
}

// Variable is one dbt variable: a project default and per-environment values.
type Variable struct {
	Key                 string             `json:"key"`
	ProjectDefaultValue *string            `json:"project_default_value"`
	EnvironmentValues   []EnvironmentValue `json:"environment_values"`
}

// VariableResponse is the response of a variable's create, details, update and delete.
type VariableResponse struct {
	common.CommonResponse
	Data Variable `json:"data"`
}

// EnvironmentHeader names an environment column of the variables table.
type EnvironmentHeader struct {
	EnvironmentID   int64  `json:"environment_id"`
	EnvironmentName string `json:"environment_name"`
}

// Variables is a project's whole variables table.
type Variables struct {
	Environments []EnvironmentHeader `json:"environments"`
	Variables    []Variable          `json:"variables"`
}

// VariablesResponse is the response of GetTransformationVariables.
type VariablesResponse struct {
	common.CommonResponse
	Data Variables `json:"data"`
}

type environmentRequest struct {
	Name             *string `json:"name,omitempty"`
	Type             *string `json:"type,omitempty"`
	UseCustomBranch  *bool   `json:"use_custom_branch,omitempty"`
	CustomBranchName *string `json:"custom_branch_name,omitempty"`
	DefaultSchema    *string `json:"default_schema,omitempty"`
	DestinationID    *int64  `json:"destination_id,omitempty"`
}

type variableRequest struct {
	Key                 *string            `json:"key,omitempty"`
	ProjectDefaultValue *string            `json:"project_default_value,omitempty"`
	EnvironmentValues   []EnvironmentValue `json:"environment_values,omitempty"`
}

func environmentsPath(projectID int64) string {
	return fmt.Sprintf("/api/v2/transformer/projects/%d/environments", projectID)
}

func environmentPath(projectID, environmentID int64) string {
	return fmt.Sprintf("%s/%d", environmentsPath(projectID), environmentID)
}

func variablesPath(projectID int64) string {
	return environmentsPath(projectID) + "/variables"
}

func variablePath(projectID int64, key string) string {
	return variablesPath(projectID) + "/" + url.PathEscape(key)
}
