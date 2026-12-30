package hevo

import (
	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
	pipelineobjects "github.com/hevoio/hevo-go-sdk/pipeline_objects"
	"github.com/hevoio/hevo-go-sdk/pipelines"
	transformationjobs "github.com/hevoio/hevo-go-sdk/transformation_jobs"
)

// NewSource starts the Source of a new Pipeline, for CreatePipeline.
func NewSource() *pipelines.Source {
	return &pipelines.Source{}
}

// NewSourceAuth starts the OAuth app credentials of a Source.
func NewSourceAuth() *pipelines.SourceAuth {
	return &pipelines.SourceAuth{}
}

// NewSchedule starts a Pipeline schedule.
func NewSchedule() *pipelines.Schedule {
	return &pipelines.Schedule{}
}

// NewLatencyAlert starts a Pipeline latency alert.
func NewLatencyAlert() *pipelines.LatencyAlert {
	return &pipelines.LatencyAlert{}
}

// NewFailureHandlingPolicy starts a Pipeline failure handling policy.
func NewFailureHandlingPolicy() *pipelines.FailureHandlingPolicy {
	return &pipelines.FailureHandlingPolicy{}
}

// NewObjectSelection starts one object's change, for UpdatePipelineObjects.
func NewObjectSelection() *pipelineobjects.ObjectSelection {
	return &pipelineobjects.ObjectSelection{}
}

// NewTransformationSchedule starts the schedule of a SCHEDULED Transformation job.
func NewTransformationSchedule() *transformationjobs.Schedule {
	return &transformationjobs.Schedule{}
}

// Debug turns on printing every request and response to stderr.
func Debug(enable bool) {
	httputils.Debug(enable)
}

// DebugAuth also prints the Authorization header while Debug is on.
func DebugAuth(enable bool) {
	httputils.DebugAuth(enable)
}

// IsNotFound reports whether err is a 404, for example a resource deleted outside the caller.
func IsNotFound(err error) bool { return httputils.IsNotFound(err) }

// IsConflict reports whether err is a 409: the Pipeline or Transformation job is mid-transition or
// has an edit or run in progress, a Destination still has Pipelines, or a Transformation variable
// key already exists.
func IsConflict(err error) bool { return httputils.IsConflict(err) }

// IsRateLimited reports whether err is a 429 that outlasted the client's retries.
func IsRateLimited(err error) bool { return httputils.IsRateLimited(err) }
