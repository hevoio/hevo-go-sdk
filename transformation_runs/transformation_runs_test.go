package transformationruns_test

import (
	"net/http"
	"testing"

	"github.com/hevoio/hevo-go-sdk"
	testutils "github.com/hevoio/hevo-go-sdk/test_utils"
	"github.com/hevoio/hevo-go-sdk/tests/mock"
	transformationruns "github.com/hevoio/hevo-go-sdk/transformation_runs"
)

const runPath = "/api/v2/transformer/jobs/runs/6b1c-run"

const runJSON = `{
	"id": "6b1c-run",
	"job_id": 9,
	"job_name": "Nightly build",
	"job_type": "DEPLOY",
	"environment_name": "Prod",
	"environment_type": "PRODUCTION",
	"trigger": "ON_DEMAND",
	"status": "COMPLETED",
	"git_details": {"source_branch": "main", "commit_id": "abc123"},
	"created_at": 1760000000000,
	"started_at": 1760000001000,
	"ended_at": 1760000100000
}`

func TestGetTransformationRunMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, runPath).ThenReply(http.StatusOK, `{"code": "Success", "data": `+runJSON+`}`)

	response, err := client.GetTransformationRun().RunID("6b1c-run").Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	started, ended := int64(1760000001000), int64(1760000100000)
	testutils.AssertEqual(t, response.Data, transformationruns.Run{
		ID:              "6b1c-run",
		JobID:           9,
		JobName:         "Nightly build",
		JobType:         "DEPLOY",
		EnvironmentName: "Prod",
		EnvironmentType: "PRODUCTION",
		Trigger:         "ON_DEMAND",
		Status:          transformationruns.RunStatusCompleted,
		GitDetails:      &transformationruns.GitDetails{SourceBranch: "main", CommitID: "abc123"},
		CreatedAt:       1760000000000,
		StartedAt:       &started,
		EndedAt:         &ended,
	})
}

func TestRerunAndCancelTransformationRunMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodPost, runPath+"/rerun").ThenReply(http.StatusAccepted,
		`{"code": "Accepted", "data": {"id": "7c2d-run", "trigger": "ON_DEMAND", "status": "QUEUED",
			"parent_run_id": "6b1c-run", "created_at": 1760000200000}}`)
	mockClient.When(http.MethodPost, runPath+"/cancel").ThenReply(http.StatusAccepted,
		`{"code": "Accepted", "data": {"id": "6b1c-run", "status": "CANCELING"}}`)

	rerun, err := client.RerunTransformationRun().RunID("6b1c-run").Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, rerun.Data.ParentRunID, "6b1c-run")

	canceled, err := client.CancelTransformationRun().RunID("6b1c-run").Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, canceled.Data.Status, transformationruns.RunStatusCanceling)
}

func TestRerunTransformationRunConflict(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodPost, runPath+"/rerun").ThenReply(http.StatusConflict,
		`{"code": "RESOURCE_CONFLICT", "message": "The job has a run in progress."}`)

	_, err := client.RerunTransformationRun().RunID("6b1c-run").Do(t.Context())
	if !hevo.IsConflict(err) {
		t.Fatalf("err = %v, want a 409", err)
	}
}

func TestListTransformationRunCommandsAndLogMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, runPath+"/commands").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, req.URL.Query().Get("limit"), "20")

			return mock.NewResponse(req, http.StatusOK, `{"code": "Success", "data": [{"id": 31,
				"name": "dbt build", "type": "DBT", "status": "COMPLETED", "duration_ms": 4200,
				"logs_available": true}], "next_cursor": null, "has_more": false}`), nil
		})
	mockClient.When(http.MethodGet, runPath+"/commands/31/logs/download").ThenReply(http.StatusOK,
		`{"code": "Success", "data": {"url": "https://s3.example/log"}}`)

	commands, err := client.ListTransformationRunCommands().RunID("6b1c-run").Limit(20).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, commands.Data[0].Name, "dbt build")
	testutils.AssertEqual(t, *commands.Data[0].DurationMs, int64(4200))
	testutils.AssertEqual(t, commands.Data[0].LogsAvailable, true)

	log, err := client.GetTransformationRunCommandLogURL().RunID("6b1c-run").CommandID(31).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, log.Data.URL, "https://s3.example/log")
}

func TestTransformationRunArtifactsMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, runPath+"/artifacts").ThenReply(http.StatusOK,
		`{"code": "Success", "data": [{"name": "manifest.json", "path": "target/manifest.json"}],
			"next_cursor": null, "has_more": false}`)
	mockClient.When(http.MethodPost, runPath+"/artifacts/download").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, testutils.RequestBodyToJSON(t, req), map[string]any{"path": "target/manifest.json"})

			return mock.NewResponse(req, http.StatusOK, `{"code": "Success", "data": {
				"url": "https://s3.example/manifest", "expires_at": 1760000900000, "filename": "manifest.json"}}`), nil
		})

	artifacts, err := client.ListTransformationRunArtifacts().RunID("6b1c-run").Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, artifacts.Data, []transformationruns.RunArtifact{{Name: "manifest.json", Path: "target/manifest.json"}})

	link, err := client.GetTransformationRunArtifactURL().RunID("6b1c-run").Path("target/manifest.json").Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, link.Data.Filename, "manifest.json")
}

func TestTransformationRunCallsRequireIDs(t *testing.T) {
	t.Parallel()

	client, _ := testutils.CreateTestClient()
	ctx := t.Context()

	for name, call := range map[string]func() error{
		"get":       func() error { _, err := client.GetTransformationRun().Do(ctx); return err },
		"rerun":     func() error { _, err := client.RerunTransformationRun().Do(ctx); return err },
		"cancel":    func() error { _, err := client.CancelTransformationRun().Do(ctx); return err },
		"commands":  func() error { _, err := client.ListTransformationRunCommands().Do(ctx); return err },
		"log":       func() error { _, err := client.GetTransformationRunCommandLogURL().RunID("r").Do(ctx); return err },
		"artifacts": func() error { _, err := client.ListTransformationRunArtifacts().Do(ctx); return err },
		"artifact":  func() error { _, err := client.GetTransformationRunArtifactURL().Do(ctx); return err },
	} {
		if call() == nil {
			t.Errorf("%s: want an error without an id", name)
		}
	}
}
