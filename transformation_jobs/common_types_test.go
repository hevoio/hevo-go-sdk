package transformationjobs_test

import (
	"testing"

	testutils "github.com/hevoio/hevo-go-sdk/test_utils"
	transformationjobs "github.com/hevoio/hevo-go-sdk/transformation_jobs"
)

const jobJSON = `{
	"id": 9,
	"job_name": "Nightly build",
	"job_type": "DEPLOY",
	"status": "ACTIVE",
	"project_id": 3,
	"environment_id": 2,
	"trigger": "SCHEDULED",
	"run_source_freshness": false,
	"generate_docs_on_run": true,
	"schedule": {"schedule_type": "TIME_OF_DAY", "run_at": "02:30", "run_on_days": ["MONDAY", "FRIDAY"]},
	"dbt_commands": ["dbt deps", "dbt build"],
	"created_at": 1760000000000,
	"created_by": 501
}`

func jobResponse(code string) string {
	return `{"code": "` + code + `", "data": ` + jobJSON + `}`
}

func assertJob(t *testing.T, j transformationjobs.Job) {
	t.Helper()

	no, yes := false, true
	testutils.AssertEqual(t, j, transformationjobs.Job{
		ID:                 9,
		JobName:            "Nightly build",
		JobType:            "DEPLOY",
		Status:             "ACTIVE",
		ProjectID:          3,
		EnvironmentID:      2,
		Trigger:            "SCHEDULED",
		RunSourceFreshness: &no,
		GenerateDocsOnRun:  &yes,
		Schedule: &transformationjobs.ScheduleResponse{
			ScheduleType: "TIME_OF_DAY",
			RunAt:        "02:30",
			RunOnDays:    []string{"MONDAY", "FRIDAY"},
		},
		DbtCommands: []string{"dbt deps", "dbt build"},
		CreatedAt:   1760000000000,
		CreatedBy:   501,
	})
}
