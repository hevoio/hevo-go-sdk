//go:build e2e

package e2e_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/hevoio/hevo-go-sdk"
	testutils "github.com/hevoio/hevo-go-sdk/test_utils"
	transformationjobs "github.com/hevoio/hevo-go-sdk/transformation_jobs"
	transformationruns "github.com/hevoio/hevo-go-sdk/transformation_runs"
)

// transformationSpec is HEVO_E2E_TRANSFORMATION: a repository no project of the team links yet,
// the GitHub account (from ListGitAccounts) or SSH key that reaches it, a Destination, and the dbt
// command the job runs.
type transformationSpec struct {
	GitProvider   string `json:"git_provider"`
	RepoURL       string `json:"repo_url"`
	AccountID     int64  `json:"account_id"`
	DestinationID int64  `json:"destination_id"`
	DbtCommand    string `json:"dbt_command"`
}

func e2eTransformation(t *testing.T) transformationSpec {
	t.Helper()

	raw := os.Getenv("HEVO_E2E_TRANSFORMATION")
	if raw == "" {
		t.Skip("set HEVO_E2E_TRANSFORMATION to run the Transformation lifecycle test")
	}

	var spec transformationSpec
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		t.Fatalf("HEVO_E2E_TRANSFORMATION: %v", err)
	}

	if spec.DbtCommand == "" {
		spec.DbtCommand = "dbt run"
	}

	return spec
}

func TestGitAccountsE2E(t *testing.T) {
	t.Parallel()

	client := testutils.E2EClient(t)

	if _, err := client.ListGitAccounts().Do(t.Context()); err != nil {
		t.Fatal(err)
	}
}

//nolint:funlen,gocyclo // One lifecycle, top to bottom.
func TestTransformationLifecycleE2E(t *testing.T) {
	t.Parallel()

	client := testutils.E2EClient(t)
	spec := e2eTransformation(t)
	ctx := t.Context()
	suffix := strconv.FormatInt(time.Now().UnixNano(), 36)

	project, err := client.CreateTransformationProject().
		ProjectName("hevo-go-e2e-" + suffix).
		GitProvider(spec.GitProvider).
		RepoURL(spec.RepoURL).
		AccountID(spec.AccountID).
		Do(ctx)
	if err != nil {
		t.Fatal(err)
	}

	projectID := project.Data.ID

	t.Cleanup(func() {
		_, err := client.DeleteTransformationProject().ProjectID(projectID).Do(context.WithoutCancel(ctx))
		if err != nil && !hevo.IsNotFound(err) {
			t.Errorf("deleting project %d: %v", projectID, err)
		}
	})

	renamed, err := client.UpdateTransformationProject().ProjectID(projectID).ProjectName("hevo-go-e2e-" + suffix + "-r").
		Do(ctx)
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, renamed.Data.Name, "hevo-go-e2e-"+suffix+"-r")

	environment, err := client.CreateTransformationEnvironment().
		ProjectID(projectID).
		Name("Prod").
		Type("PRODUCTION").
		DefaultSchema("hevo_go_e2e_" + suffix).
		DestinationID(spec.DestinationID).
		Do(ctx)
	if err != nil {
		t.Fatal(err)
	}

	environmentID := environment.Data.ID
	testutils.AssertEqual(t, environment.Data.DestinationID, spec.DestinationID)

	environments, err := client.ListTransformationEnvironments().ProjectID(projectID).Do(ctx)
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, len(environments.Data), 1)

	if _, err := client.CreateTransformationVariable().
		ProjectID(projectID).
		Key("DBT_ENV_SECRET_E2E").
		EnvironmentValue(environmentID, "s3cret").
		Do(ctx); err != nil {
		t.Fatal(err)
	}

	secret, err := client.GetTransformationVariable().ProjectID(projectID).Key("DBT_ENV_SECRET_E2E").Do(ctx)
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, secret.Data.EnvironmentValues[0].Value, "**********")

	job, err := client.CreateTransformationJob().
		ProjectID(projectID).
		EnvironmentID(environmentID).
		JobName("hevo-go-e2e").
		JobType(transformationjobs.JobTypeDeploy).
		Trigger(transformationjobs.TriggerOnDemand).
		DbtCommands(spec.DbtCommand).
		RunSourceFreshness(false).
		GenerateDocsOnRun(false).
		Do(ctx)
	if err != nil {
		t.Fatal(err)
	}

	jobID := job.Data.ID
	testutils.AssertEqual(t, job.Data.DbtCommands, []string{"dbt deps", spec.DbtCommand})

	disabled := waitForJob(t, client, jobID, "disable", func() error {
		_, err := client.DisableTransformationJob().JobID(jobID).Do(ctx)

		return err
	})
	testutils.AssertEqual(t, disabled, transformationjobs.JobStatusDisabled)

	enabled := waitForJob(t, client, jobID, "enable", func() error {
		_, err := client.EnableTransformationJob().JobID(jobID).Do(ctx)

		return err
	})
	testutils.AssertEqual(t, enabled, transformationjobs.JobStatusActive)

	queued, err := client.RunTransformationJobNow().JobID(jobID).Do(ctx)
	if err != nil {
		t.Fatal(err)
	}

	run := waitForRun(t, client, queued.Data.ID)
	t.Logf("run %s finished %s %s", run.ID, run.Status, run.StatusReason)

	commands, err := client.ListTransformationRunCommands().RunID(run.ID).Do(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if len(commands.Data) == 0 {
		t.Error("want the run's commands")
	}

	history, err := client.ListTransformationJobRuns().JobID(jobID).Limit(5).Do(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.ContainsFunc(history.Data, func(r transformationruns.Run) bool { return r.ID == run.ID }) {
		t.Errorf("run %s missing from the job's history", run.ID)
	}

	if _, err := client.DeleteTransformationJob().JobID(jobID).Do(ctx); err != nil {
		t.Fatal(err)
	}

	if _, err := client.DeleteTransformationEnvironment().ProjectID(projectID).EnvironmentID(environmentID).
		Do(ctx); err != nil {
		t.Fatal(err)
	}
}

// waitForJob sends action, retrying while the job is transitional, then waits until the job
// settles and returns its status.
func waitForJob(t *testing.T, client *hevo.Client, jobID int64, what string, action func() error) string {
	t.Helper()

	deadline := time.Now().Add(5 * time.Minute)

	for err := action(); err != nil; err = action() {
		if !hevo.IsConflict(err) || time.Now().After(deadline) {
			t.Fatalf("%s job %d: %v", what, jobID, err)
		}

		time.Sleep(5 * time.Second)
	}

	for time.Now().Before(deadline) {
		job, err := client.GetTransformationJob().JobID(jobID).Do(t.Context())
		if err != nil {
			t.Fatal(err)
		}

		switch job.Data.Status {
		case transformationjobs.JobStatusInitializing, transformationjobs.JobStatusEnabling,
			transformationjobs.JobStatusDisabling:
			time.Sleep(3 * time.Second)
		default:
			return job.Data.Status
		}
	}

	t.Fatalf("%s job %d: still transitional after 5 minutes", what, jobID)

	return ""
}

func waitForRun(t *testing.T, client *hevo.Client, runID string) transformationruns.Run {
	t.Helper()

	deadline := time.Now().Add(15 * time.Minute)

	for time.Now().Before(deadline) {
		run, err := client.GetTransformationRun().RunID(runID).Do(t.Context())
		if err != nil {
			t.Fatal(err)
		}

		switch run.Data.Status {
		case transformationruns.RunStatusQueued, transformationruns.RunStatusRunning,
			transformationruns.RunStatusCanceling:
			time.Sleep(10 * time.Second)
		default:
			return run.Data
		}
	}

	t.Fatal(errors.New("run still in progress after 15 minutes"))

	return transformationruns.Run{}
}
