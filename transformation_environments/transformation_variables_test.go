package transformationenvironments_test

import (
	"net/http"
	"testing"

	"github.com/hevoio/hevo-go-sdk"
	testutils "github.com/hevoio/hevo-go-sdk/test_utils"
	"github.com/hevoio/hevo-go-sdk/tests/mock"
	transformationenvironments "github.com/hevoio/hevo-go-sdk/transformation_environments"
)

const variablesPath = "/api/v2/transformer/projects/3/environments/variables"

func TestGetTransformationVariablesMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, variablesPath).ThenReply(http.StatusOK, `{"code": "Success", "data": {
		"environments": [{"environment_id": 2, "environment_name": "Prod"}],
		"variables": [`+variableJSON+`, {"key": "DBT_ENV_SECRET_TOKEN", "environment_values": [{"environment_id": 2, "value": "**********"}]}]
	}}`)

	response, err := client.GetTransformationVariables().ProjectID(3).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, response.Data.Environments,
		[]transformationenvironments.EnvironmentHeader{{EnvironmentID: 2, EnvironmentName: "Prod"}})
	testutils.AssertEqual(t, len(response.Data.Variables), 2)
	assertVariable(t, response.Data.Variables[0])
	testutils.AssertEqual(t, response.Data.Variables[1].ProjectDefaultValue, (*string)(nil))
	testutils.AssertEqual(t, response.Data.Variables[1].EnvironmentValues[0].Value, transformationenvironments.SecretMask)
}

func TestCreateTransformationVariableMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPost, variablesPath).ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, testutils.RequestBodyToJSON(t, req), map[string]any{
				"key":                   "DBT_TARGET",
				"project_default_value": "dev",
				"environment_values": []any{
					map[string]any{"environment_id": float64(2), "value": "prod"},
				},
			})

			return mock.NewResponse(req, http.StatusOK, variableResponse()), nil
		})

	response, err := client.CreateTransformationVariable().
		ProjectID(3).
		Key("DBT_TARGET").
		ProjectDefaultValue("dev").
		EnvironmentValue(2, "prod").
		Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, handler.Interactions, 1)
	assertVariable(t, response.Data)
}

func TestCreateTransformationVariableConflict(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodPost, variablesPath).ThenReply(http.StatusConflict,
		`{"code": "RESOURCE_CONFLICT", "message": "Variable DBT_TARGET already exists."}`)

	_, err := client.CreateTransformationVariable().ProjectID(3).Key("DBT_TARGET").ProjectDefaultValue("x").
		Do(t.Context())
	if !hevo.IsConflict(err) {
		t.Fatalf("err = %v, want a 409", err)
	}
}

func TestUpdateTransformationVariableMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPut, variablesPath+"/DBT_TARGET").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, testutils.RequestBodyToJSON(t, req), map[string]any{
				"environment_values": []any{
					map[string]any{"environment_id": float64(2), "value": "prod"},
				},
			})

			return mock.NewResponse(req, http.StatusOK, variableResponse()), nil
		})

	_, err := client.UpdateTransformationVariable().ProjectID(3).Key("DBT_TARGET").EnvironmentValue(2, "prod").
		Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, handler.Interactions, 1)
}

func TestGetAndDeleteTransformationVariableMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, variablesPath+"/DBT_TARGET").ThenReply(http.StatusOK, variableResponse())
	deleted := mockClient.When(http.MethodDelete, variablesPath+"/DBT_TARGET").ThenReply(http.StatusOK, variableResponse())

	response, err := client.GetTransformationVariable().ProjectID(3).Key("DBT_TARGET").Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	assertVariable(t, response.Data)

	if _, err := client.DeleteTransformationVariable().ProjectID(3).Key("DBT_TARGET").Do(t.Context()); err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, deleted.Interactions, 1)
}

func TestTransformationVariableCallsRequireIDs(t *testing.T) {
	t.Parallel()

	client, _ := testutils.CreateTestClient()
	if _, err := client.GetTransformationVariables().Do(t.Context()); err == nil {
		t.Fatal("table: want an error without a project id")
	}

	if _, err := client.GetTransformationVariable().ProjectID(3).Do(t.Context()); err == nil {
		t.Fatal("get: want an error without a key")
	}

	if _, err := client.UpdateTransformationVariable().Key("DBT_X").Do(t.Context()); err == nil {
		t.Fatal("update: want an error without a project id")
	}

	if _, err := client.DeleteTransformationVariable().ProjectID(3).Do(t.Context()); err == nil {
		t.Fatal("delete: want an error without a key")
	}
}
