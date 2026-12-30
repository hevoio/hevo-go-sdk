package transformationprojects_test

import (
	"net/http"
	"testing"

	"github.com/hevoio/hevo-go-sdk"
	testutils "github.com/hevoio/hevo-go-sdk/test_utils"
	"github.com/hevoio/hevo-go-sdk/tests/mock"
	transformationprojects "github.com/hevoio/hevo-go-sdk/transformation_projects"
)

func TestListTransformationProjectsMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodGet, "/api/v2/transformer/projects").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			q := req.URL.Query()
			testutils.AssertEqual(t, q.Get("limit"), "50")
			testutils.AssertEqual(t, q.Get("cursor"), "MTo1MA==")

			body := `{"code": "Success", "data": [` + projectJSON + `], "next_cursor": "Mjo1MA==", "has_more": true}`

			return mock.NewResponse(req, http.StatusOK, body), nil
		})

	response, err := client.ListTransformationProjects().Limit(50).Cursor("MTo1MA==").Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, handler.Interactions, 1)
	testutils.AssertEqual(t, len(response.Data), 1)
	assertProject(t, response.Data[0])
	testutils.AssertEqual(t, response.HasMore, true)
	testutils.AssertEqual(t, response.NextCursor, "Mjo1MA==")
}

func TestCreateTransformationProjectMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPost, "/api/v2/transformer/projects").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, testutils.RequestBodyToJSON(t, req), map[string]any{
				"project_name":         "Analytics",
				"account_id":           float64(11),
				"git_provider":         "github",
				"repo_url":             "https://github.com/acme/dbt-analytics",
				"project_subdirectory": "dbt",
			})

			return mock.NewResponse(req, http.StatusOK, projectResponse("Success")), nil
		})

	response, err := client.CreateTransformationProject().
		ProjectName("Analytics").
		AccountID(11).
		GitProvider(transformationprojects.GitProviderGitHub).
		RepoURL("https://github.com/acme/dbt-analytics").
		ProjectSubdirectory("dbt").
		Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, handler.Interactions, 1)
	assertProject(t, response.Data)
}

func TestGetTransformationProjectMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, "/api/v2/transformer/projects/3").ThenReply(http.StatusOK, projectResponse("Success"))

	response, err := client.GetTransformationProject().ProjectID(3).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	assertProject(t, response.Data)
}

func TestGetTransformationProjectNotFound(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, "/api/v2/transformer/projects/3").ThenReply(http.StatusNotFound,
		`{"code": "RESOURCE_NOT_FOUND", "message": "No project with ID 3 exists in your team."}`)

	_, err := client.GetTransformationProject().ProjectID(3).Do(t.Context())
	if !hevo.IsNotFound(err) {
		t.Fatalf("err = %v, want a 404", err)
	}
}

func TestUpdateTransformationProjectMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPut, "/api/v2/transformer/projects/3").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, testutils.RequestBodyToJSON(t, req), map[string]any{
				"project_name":         "Renamed",
				"project_subdirectory": "",
			})

			return mock.NewResponse(req, http.StatusOK, projectResponse("Success")), nil
		})

	_, err := client.UpdateTransformationProject().ProjectID(3).ProjectName("Renamed").ProjectSubdirectory("").
		Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, handler.Interactions, 1)
}

func TestDeleteTransformationProjectMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodDelete, "/api/v2/transformer/projects/3").
		ThenReply(http.StatusAccepted, projectResponse("Accepted"))

	response, err := client.DeleteTransformationProject().ProjectID(3).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, response.Code, "Accepted")
}

func TestTransformationProjectCallsRequireProjectID(t *testing.T) {
	t.Parallel()

	client, _ := testutils.CreateTestClient()
	if _, err := client.GetTransformationProject().Do(t.Context()); err == nil {
		t.Fatal("get: want an error without a project id")
	}

	if _, err := client.UpdateTransformationProject().Do(t.Context()); err == nil {
		t.Fatal("update: want an error without a project id")
	}

	if _, err := client.DeleteTransformationProject().Do(t.Context()); err == nil {
		t.Fatal("delete: want an error without a project id")
	}
}
