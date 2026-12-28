package transformationjobs_test

import (
	"net/http"
	"testing"

	"github.com/hevoio/hevo-go-sdk"
	testutils "github.com/hevoio/hevo-go-sdk/test_utils"
	"github.com/hevoio/hevo-go-sdk/tests/mock"
	transformationjobs "github.com/hevoio/hevo-go-sdk/transformation_jobs"
)

func TestListTransformationJobsMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, "/api/v2/transformer/jobs/projects/3").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			q := req.URL.Query()
			testutils.AssertEqual(t, q["job_type"], []string{"DEPLOY", "CI"})
			testutils.AssertEqual(t, q["status"], []string{"ACTIVE"})

			body := `{"code": "Success", "data": [{"id": 9, "job_name": "Nightly build", "job_type": "DEPLOY",
				"status": "ACTIVE", "project_id": 3, "environment_id": 2, "trigger": "SCHEDULED",
				"last_run_at": 1760000500000, "last_run_status": "COMPLETED", "next_run_at": 1760086400000,
				"created_at": 1760000000000, "created_by": 501}], "next_cursor": null, "has_more": false}`

			return mock.NewResponse(req, http.StatusOK, body), nil
		})

	response, err := client.ListTransformationJobs().
		ProjectID(3).
		JobTypes(transformationjobs.JobTypeDeploy, transformationjobs.JobTypeCI).
		Statuses(transformationjobs.JobStatusActive).
		Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	job := response.Data[0]
	testutils.AssertEqual(t, *job.LastRunAt, int64(1760000500000))
	testutils.AssertEqual(t, job.LastRunStatus, "COMPLETED")
	testutils.AssertEqual(t, job.Schedule, (*transformationjobs.ScheduleResponse)(nil))
	testutils.AssertEqual(t, job.DbtCommands, []string(nil))
}

func TestCreateTransformationJobMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPost, "/api/v2/transformer/jobs").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, testutils.RequestBodyToJSON(t, req), map[string]any{
				"job_name":             "Nightly build",
				"project_id":           float64(3),
				"environment_id":       float64(2),
				"job_type":             "DEPLOY",
				"dbt_commands":         []any{"dbt build"},
				"trigger":              "SCHEDULED",
				"run_source_freshness": false,
				"generate_docs_on_run": true,
				"schedule": map[string]any{
					"schedule_type": "TIME_OF_DAY",
					"run_at":        "02:30",
					"run_on_days":   []any{"MONDAY", "FRIDAY"},
				},
			})

			return mock.NewResponse(req, http.StatusAccepted, jobResponse("Accepted")), nil
		})

	response, err := client.CreateTransformationJob().
		ProjectID(3).
		EnvironmentID(2).
		JobName("Nightly build").
		JobType(transformationjobs.JobTypeDeploy).
		DbtCommands("dbt build").
		Trigger(transformationjobs.TriggerScheduled).
		RunSourceFreshness(false).
		GenerateDocsOnRun(true).
		Schedule(hevo.NewTransformationSchedule().
			ScheduleType(transformationjobs.ScheduleTypeTimeOfDay).
			RunAt("02:30").
			RunOnDays(transformationjobs.Monday, transformationjobs.Friday)).
		Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, handler.Interactions, 1)
	testutils.AssertEqual(t, response.Code, "Accepted")
	assertJob(t, response.Data)
}

func TestUpdateTransformationJobMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	handler := mockClient.When(http.MethodPut, "/api/v2/transformer/jobs/9").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, testutils.RequestBodyToJSON(t, req), map[string]any{
				"job_name":        "After sync",
				"environment_id":  float64(2),
				"dbt_commands":    []any{"dbt run", "dbt test"},
				"trigger":         "ON_PIPELINE_SYNC",
				"integration_ids": []any{float64(42)},
			})

			return mock.NewResponse(req, http.StatusOK, jobResponse("Success")), nil
		})

	_, err := client.UpdateTransformationJob().
		JobID(9).
		JobName("After sync").
		EnvironmentID(2).
		DbtCommands("dbt run", "dbt test").
		Trigger(transformationjobs.TriggerOnPipelineSync).
		IntegrationIDs(42).
		Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, handler.Interactions, 1)
}

func TestUpdateTransformationJobConflict(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodPut, "/api/v2/transformer/jobs/9").ThenReply(http.StatusConflict,
		`{"code": "RESOURCE_CONFLICT", "message": "The job is INITIALIZING."}`)

	_, err := client.UpdateTransformationJob().JobID(9).JobName("x").Do(t.Context())
	if !hevo.IsConflict(err) {
		t.Fatalf("err = %v, want a 409", err)
	}
}

func TestTransformationJobActionsMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	got := mockClient.When(http.MethodGet, "/api/v2/transformer/jobs/9").ThenReply(http.StatusOK, jobResponse("Success"))
	deleted := mockClient.When(http.MethodDelete, "/api/v2/transformer/jobs/9").
		ThenReply(http.StatusAccepted, jobResponse("Accepted"))
	enabled := mockClient.When(http.MethodPost, "/api/v2/transformer/jobs/9/enable").
		ThenReply(http.StatusAccepted, jobResponse("Accepted"))
	disabled := mockClient.When(http.MethodPost, "/api/v2/transformer/jobs/9/disable").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, testutils.RequestBodyToJSON(t, req),
				map[string]any{"should_cancel_running_jobs": true})

			return mock.NewResponse(req, http.StatusAccepted, jobResponse("Accepted")), nil
		})

	response, err := client.GetTransformationJob().JobID(9).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	assertJob(t, response.Data)

	if _, err := client.EnableTransformationJob().JobID(9).Do(t.Context()); err != nil {
		t.Fatal(err)
	}

	if _, err := client.DisableTransformationJob().JobID(9).ShouldCancelRunningJobs(true).Do(t.Context()); err != nil {
		t.Fatal(err)
	}

	if _, err := client.DeleteTransformationJob().JobID(9).Do(t.Context()); err != nil {
		t.Fatal(err)
	}

	for _, handler := range []*mock.Handler{got, enabled, disabled, deleted} {
		testutils.AssertEqual(t, handler.Interactions, 1)
	}
}

func TestRunTransformationJobNowMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodPost, "/api/v2/transformer/jobs/9/run-now").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			testutils.AssertEqual(t, testutils.RequestBodyToJSON(t, req), map[string]any{
				"git_sha":         "0123456789abcdef0123456789abcdef01234567",
				"git_branch":      "feature/x",
				"pull_request_id": float64(17),
			})

			return mock.NewResponse(req, http.StatusAccepted,
				`{"code": "Accepted", "data": {"id": "6b1c-run", "job_id": 9, "status": "QUEUED"}}`), nil
		})

	response, err := client.RunTransformationJobNow().
		JobID(9).
		GitSha("0123456789abcdef0123456789abcdef01234567").
		GitBranch("feature/x").
		PullRequestID(17).
		Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, response.Data.ID, "6b1c-run")
	testutils.AssertEqual(t, response.Data.Status, "QUEUED")
}

func TestListTransformationJobRunsMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, "/api/v2/transformer/jobs/9/run-history").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			q := req.URL.Query()
			testutils.AssertEqual(t, q["status"], []string{"FAILED"})
			testutils.AssertEqual(t, q["trigger"], []string{"SCHEDULED"})
			testutils.AssertEqual(t, q.Get("git_branch"), "main")
			testutils.AssertEqual(t, q.Get("limit"), "5")

			body := `{"code": "Success", "data": [{"id": "r-1", "job_id": 9, "trigger": "SCHEDULED",
				"status": "FAILED", "git_details": {"source_branch": "main", "commit_id": "abc"},
				"created_at": 1760000000000, "ended_at": 1760000100000}], "next_cursor": null, "has_more": false}`

			return mock.NewResponse(req, http.StatusOK, body), nil
		})

	response, err := client.ListTransformationJobRuns().
		JobID(9).
		Statuses("FAILED").
		Triggers(transformationjobs.TriggerScheduled).
		GitBranch("main").
		Limit(5).
		Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	run := response.Data[0]
	testutils.AssertEqual(t, run.ID, "r-1")
	testutils.AssertEqual(t, run.GitDetails.CommitID, "abc")
	testutils.AssertEqual(t, *run.EndedAt, int64(1760000100000))
	testutils.AssertEqual(t, run.StartedAt, (*int64)(nil))
}

func TestTransformationJobCallsRequireIDs(t *testing.T) {
	t.Parallel()

	client, _ := testutils.CreateTestClient()
	ctx := t.Context()

	for name, call := range map[string]func() error{
		"list":    func() error { _, err := client.ListTransformationJobs().Do(ctx); return err },
		"get":     func() error { _, err := client.GetTransformationJob().Do(ctx); return err },
		"update":  func() error { _, err := client.UpdateTransformationJob().Do(ctx); return err },
		"delete":  func() error { _, err := client.DeleteTransformationJob().Do(ctx); return err },
		"enable":  func() error { _, err := client.EnableTransformationJob().Do(ctx); return err },
		"disable": func() error { _, err := client.DisableTransformationJob().Do(ctx); return err },
		"run now": func() error { _, err := client.RunTransformationJobNow().Do(ctx); return err },
		"runs":    func() error { _, err := client.ListTransformationJobRuns().Do(ctx); return err },
	} {
		if call() == nil {
			t.Errorf("%s: want an error without an id", name)
		}
	}
}
