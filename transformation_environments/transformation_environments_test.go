package transformationenvironments_test

import (
	"net/http"
	"testing"

	testutils "github.com/hevoio/hevo-go-sdk/test_utils"
	"github.com/hevoio/hevo-go-sdk/tests/mock"
	transformationenvironments "github.com/hevoio/hevo-go-sdk/transformation_environments"
)

const environmentsPath = "/api/v2/transformer/projects/3/environments"

func TestListTransformationEnvironmentsMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, environmentsPath).ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, req.URL.Query().Get("limit"), "10")

			body := `{"code": "Success", "data": [` + environmentJSON + `], "next_cursor": null, "has_more": false}`

			return mock.NewResponse(req, http.StatusOK, body), nil
		})

	response, err := client.ListTransformationEnvironments().ProjectID(3).Limit(10).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, len(response.Data), 1)
	assertEnvironment(t, response.Data[0])
}

func TestCreateTransformationEnvironmentMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPost, environmentsPath).ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, testutils.RequestBodyToJSON(t, req), map[string]any{
				"name":               "Prod",
				"type":               "PRODUCTION",
				"use_custom_branch":  true,
				"custom_branch_name": "release",
				"default_schema":     "analytics",
				"destination_id":     float64(7),
			})

			return mock.NewResponse(req, http.StatusOK, environmentResponse("Success")), nil
		})

	response, err := client.CreateTransformationEnvironment().
		ProjectID(3).
		Name("Prod").
		Type(transformationenvironments.EnvironmentTypeProduction).
		UseCustomBranch(true).
		CustomBranchName("release").
		DefaultSchema("analytics").
		DestinationID(7).
		Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, handler.Interactions, 1)
	assertEnvironment(t, response.Data)
}

func TestUpdateTransformationEnvironmentSendsFalse(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPut, environmentsPath+"/2").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, testutils.RequestBodyToJSON(t, req), map[string]any{
				"name":              "Prod",
				"type":              "PRODUCTION",
				"use_custom_branch": false,
				"default_schema":    "analytics",
				"destination_id":    float64(7),
			})

			return mock.NewResponse(req, http.StatusOK, environmentResponse("Success")), nil
		})

	_, err := client.UpdateTransformationEnvironment().
		ProjectID(3).
		EnvironmentID(2).
		Name("Prod").
		Type("PRODUCTION").
		UseCustomBranch(false).
		DefaultSchema("analytics").
		DestinationID(7).
		Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, handler.Interactions, 1)
}

func TestGetAndDeleteTransformationEnvironmentMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, environmentsPath+"/2").ThenReply(http.StatusOK, environmentResponse("Success"))
	deleted := mockClient.When(http.MethodDelete, environmentsPath+"/2").
		ThenReply(http.StatusOK, environmentResponse("Success"))

	response, err := client.GetTransformationEnvironment().ProjectID(3).EnvironmentID(2).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	assertEnvironment(t, response.Data)

	if _, err := client.DeleteTransformationEnvironment().ProjectID(3).EnvironmentID(2).Do(t.Context()); err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, deleted.Interactions, 1)
}

func TestTransformationEnvironmentCallsRequireIDs(t *testing.T) {
	t.Parallel()

	client, _ := testutils.CreateTestClient()
	if _, err := client.ListTransformationEnvironments().Do(t.Context()); err == nil {
		t.Fatal("list: want an error without a project id")
	}

	if _, err := client.CreateTransformationEnvironment().Do(t.Context()); err == nil {
		t.Fatal("create: want an error without a project id")
	}

	if _, err := client.GetTransformationEnvironment().ProjectID(3).Do(t.Context()); err == nil {
		t.Fatal("get: want an error without an environment id")
	}

	if _, err := client.UpdateTransformationEnvironment().ProjectID(3).Do(t.Context()); err == nil {
		t.Fatal("update: want an error without an environment id")
	}

	if _, err := client.DeleteTransformationEnvironment().EnvironmentID(2).Do(t.Context()); err == nil {
		t.Fatal("delete: want an error without a project id")
	}
}
