// Package transformationruns reads and acts on the runs of Transformation jobs: their commands,
// logs and artifacts.
package transformationruns

import (
	"net/url"

	"github.com/hevoio/hevo-go-sdk/common"
)

// Run statuses. QUEUED, RUNNING and CANCELING are still in progress.
const (
	RunStatusQueued    = "QUEUED"
	RunStatusRunning   = "RUNNING"
	RunStatusCanceling = "CANCELING"
	RunStatusCompleted = "COMPLETED"
	RunStatusFailed    = "FAILED"
	RunStatusCanceled  = "CANCELED"
	RunStatusSkipped   = "SKIPPED"
)

// GitDetails is the commit a run built.
type GitDetails struct {
	SourceBranch  string `json:"source_branch"`
	TargetBranch  string `json:"target_branch"`
	CommitID      string `json:"commit_id"`
	PullRequestID *int64 `json:"pull_request_id"`
}

// Run is one run of a job. ID is a UUID; JobID is the job's sequence id; timestamps are epoch
// millis.
type Run struct {
	ID              string      `json:"id"`
	JobID           int64       `json:"job_id"`
	JobName         string      `json:"job_name"`
	JobType         string      `json:"job_type"`
	EnvironmentName string      `json:"environment_name"`
	EnvironmentType string      `json:"environment_type"`
	Trigger         string      `json:"trigger"`
	Status          string      `json:"status"`
	StatusReason    string      `json:"status_reason"`
	ParentRunID     string      `json:"parent_run_id"`
	GitDetails      *GitDetails `json:"git_details"`
	CreatedAt       int64       `json:"created_at"`
	StartedAt       *int64      `json:"started_at"`
	EndedAt         *int64      `json:"ended_at"`
}

// RunResponse is the response of a run's details, rerun and cancel.
type RunResponse struct {
	common.CommonResponse
	Data Run `json:"data"`
}

// RunsListResponse is one page of runs.
type RunsListResponse struct {
	common.CommonResponse
	common.ListResponse
	Data []Run `json:"data"`
}

// RunCommand is one step of a run, in execution order.
type RunCommand struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	Status        string `json:"status"`
	StartedAt     *int64 `json:"started_at"`
	EndedAt       *int64 `json:"ended_at"`
	DurationMs    *int64 `json:"duration_ms"`
	LogsAvailable bool   `json:"logs_available"`
	FailureReason string `json:"failure_reason"`
}

// RunCommandsListResponse is one page of a run's commands.
type RunCommandsListResponse struct {
	common.CommonResponse
	common.ListResponse
	Data []RunCommand `json:"data"`
}

// CommandLogURL is a short-lived link to a command's log.
type CommandLogURL struct {
	URL string `json:"url"`
}

// CommandLogURLResponse is the response of GetTransformationRunCommandLogURL.
type CommandLogURLResponse struct {
	common.CommonResponse
	Data CommandLogURL `json:"data"`
}

// RunArtifact is one file a run produced, such as manifest.json.
type RunArtifact struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// RunArtifactsListResponse is one page of a run's artifacts.
type RunArtifactsListResponse struct {
	common.CommonResponse
	common.ListResponse
	Data []RunArtifact `json:"data"`
}

// ArtifactURL is a short-lived link to download an artifact.
type ArtifactURL struct {
	URL       string `json:"url"`
	ExpiresAt int64  `json:"expires_at"`
	Filename  string `json:"filename"`
}

// ArtifactURLResponse is the response of GetTransformationRunArtifactURL.
type ArtifactURLResponse struct {
	common.CommonResponse
	Data ArtifactURL `json:"data"`
}

type artifactDownloadRequest struct {
	Path *string `json:"path,omitempty"`
}

func runPath(runID, suffix string) string {
	return "/api/v2/transformer/jobs/runs/" + url.PathEscape(runID) + suffix
}
