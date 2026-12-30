package transformationenvironments_test

import (
	"testing"

	testutils "github.com/hevoio/hevo-go-sdk/test_utils"
	transformationenvironments "github.com/hevoio/hevo-go-sdk/transformation_environments"
)

const environmentJSON = `{
	"id": 2,
	"name": "Prod",
	"type": "PRODUCTION",
	"use_custom_branch": true,
	"custom_branch_name": "release",
	"default_schema": "analytics",
	"destination_id": 7,
	"created_at": 1760000000000,
	"created_by": 501
}`

const variableJSON = `{
	"key": "DBT_TARGET",
	"project_default_value": "dev",
	"environment_values": [{"environment_id": 2, "value": "prod"}]
}`

func environmentResponse(code string) string {
	return `{"code": "` + code + `", "data": ` + environmentJSON + `}`
}

func variableResponse() string {
	return `{"code": "Success", "data": ` + variableJSON + `}`
}

func assertEnvironment(t *testing.T, e transformationenvironments.Environment) {
	t.Helper()

	testutils.AssertEqual(t, e, transformationenvironments.Environment{
		ID:               2,
		Name:             "Prod",
		Type:             "PRODUCTION",
		UseCustomBranch:  true,
		CustomBranchName: "release",
		DefaultSchema:    "analytics",
		DestinationID:    7,
		CreatedAt:        1760000000000,
		CreatedBy:        501,
	})
}

func assertVariable(t *testing.T, v transformationenvironments.Variable) {
	t.Helper()

	defaultValue := "dev"
	testutils.AssertEqual(t, v, transformationenvironments.Variable{
		Key:                 "DBT_TARGET",
		ProjectDefaultValue: &defaultValue,
		EnvironmentValues:   []transformationenvironments.EnvironmentValue{{EnvironmentID: 2, Value: "prod"}},
	})
}
