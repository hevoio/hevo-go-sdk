// Package transformationjobs manages Transformation jobs: dbt commands that run in an environment
// on a trigger.
package transformationjobs

import (
	"fmt"

	"github.com/hevoio/hevo-go-sdk/common"
)

// Job types.
const (
	JobTypeDeploy = "DEPLOY"
	JobTypeCI     = "CI"
	JobTypeMerge  = "MERGE"
)

// Triggers. DEPLOY takes SCHEDULED, ON_PIPELINE_SYNC or ON_DEMAND; CI takes ON_PULL_REQUEST or
// ON_DEMAND; MERGE takes ON_MERGE or ON_DEMAND.
const (
	TriggerScheduled      = "SCHEDULED"
	TriggerOnPipelineSync = "ON_PIPELINE_SYNC"
	TriggerOnDemand       = "ON_DEMAND"
	TriggerOnPullRequest  = "ON_PULL_REQUEST"
	TriggerOnMerge        = "ON_MERGE"
)

// Job statuses. INITIALIZING, ENABLING, DISABLING and DELETING are transitional: the API answers
// 409 to changes until the job leaves them.
const (
	JobStatusInitializing = "INITIALIZING"
	JobStatusActive       = "ACTIVE"
	JobStatusEnabling     = "ENABLING"
	JobStatusDisabling    = "DISABLING"
	JobStatusDisabled     = "DISABLED"
	JobStatusDeleting     = "DELETING"
	JobStatusFailed       = "FAILED"
	JobStatusDeleted      = "DELETED"
)

// ScheduleResponse is when a SCHEDULED job runs.
type ScheduleResponse struct {
	ScheduleType   string   `json:"schedule_type"`
	RunAt          string   `json:"run_at"`
	IntervalHours  *int     `json:"interval_hours"`
	RunOnDays      []string `json:"run_on_days"`
	CronExpression string   `json:"cron_expression"`
}

// Job is one Transformation job. Ids, including IntegrationIDs (Pipelines), are sequence ids;
// timestamps are epoch millis. Details carry the job's settings; list pages leave them out and
// carry the last and next run instead. DbtCommands starts with "dbt deps", which the API adds.
type Job struct {
	ID                    int64             `json:"id"`
	JobName               string            `json:"job_name"`
	JobType               string            `json:"job_type"`
	Status                string            `json:"status"`
	StatusReason          string            `json:"status_reason"`
	ProjectID             int64             `json:"project_id"`
	EnvironmentID         int64             `json:"environment_id"`
	DeferralEnvironmentID *int64            `json:"deferral_environment_id"`
	Trigger               string            `json:"trigger"`
	RunSourceFreshness    *bool             `json:"run_source_freshness"`
	GenerateDocsOnRun     *bool             `json:"generate_docs_on_run"`
	Schedule              *ScheduleResponse `json:"schedule"`
	IntegrationIDs        []int64           `json:"integration_ids"`
	DbtCommands           []string          `json:"dbt_commands"`
	LastRunAt             *int64            `json:"last_run_at"`
	LastRunStatus         string            `json:"last_run_status"`
	NextRunAt             *int64            `json:"next_run_at"`
	CreatedAt             int64             `json:"created_at"`
	CreatedBy             int64             `json:"created_by"`
}

// JobResponse is the response of create, details, update, delete, enable and disable.
type JobResponse struct {
	common.CommonResponse
	Data Job `json:"data"`
}

// JobsListResponse is one page of jobs.
type JobsListResponse struct {
	common.CommonResponse
	common.ListResponse
	Data []Job `json:"data"`
}

type jobRequest struct {
	JobName               *string          `json:"job_name,omitempty"`
	ProjectID             *int64           `json:"project_id,omitempty"`
	EnvironmentID         *int64           `json:"environment_id,omitempty"`
	JobType               *string          `json:"job_type,omitempty"`
	DbtCommands           []string         `json:"dbt_commands,omitempty"`
	Trigger               *string          `json:"trigger,omitempty"`
	RunSourceFreshness    *bool            `json:"run_source_freshness,omitempty"`
	GenerateDocsOnRun     *bool            `json:"generate_docs_on_run,omitempty"`
	Schedule              *scheduleRequest `json:"schedule,omitempty"`
	IntegrationIDs        []int64          `json:"integration_ids,omitempty"`
	DeferralEnvironmentID *int64           `json:"deferral_environment_id,omitempty"`
}

type jobDisableRequest struct {
	ShouldCancelRunningJobs *bool `json:"should_cancel_running_jobs,omitempty"`
}

type jobRunNowRequest struct {
	GitSha        *string `json:"git_sha,omitempty"`
	GitBranch     *string `json:"git_branch,omitempty"`
	PullRequestID *int64  `json:"pull_request_id,omitempty"`
}

const jobsPath = "/api/v2/transformer/jobs"

func jobPath(jobID int64, suffix string) string {
	return fmt.Sprintf("%s/%d%s", jobsPath, jobID, suffix)
}
