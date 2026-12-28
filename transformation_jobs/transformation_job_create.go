package transformationjobs

import (
	"context"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// CreateTransformationJobService creates a job. A job that sets up a schedule, webhook or Pipeline
// trigger answers Accepted and reports INITIALIZING until that finishes, then ACTIVE or FAILED.
type CreateTransformationJobService struct {
	httputils.HTTPService
	jobFields

	projectID *int64
}

// ProjectID sets the project.
func (s *CreateTransformationJobService) ProjectID(value int64) *CreateTransformationJobService {
	s.projectID = &value

	return s
}

// JobName sets the job's name, unique within the project.
func (s *CreateTransformationJobService) JobName(value string) *CreateTransformationJobService {
	s.jobName = &value

	return s
}

// EnvironmentID sets the environment the job runs in.
func (s *CreateTransformationJobService) EnvironmentID(value int64) *CreateTransformationJobService {
	s.environmentID = &value

	return s
}

// JobType sets JobTypeDeploy, JobTypeCI or JobTypeMerge. A job's type can't change.
func (s *CreateTransformationJobService) JobType(value string) *CreateTransformationJobService {
	s.jobType = &value

	return s
}

// DbtCommands sets the commands to run, such as "dbt build". Leave out "dbt deps": it always runs
// first.
func (s *CreateTransformationJobService) DbtCommands(values ...string) *CreateTransformationJobService {
	s.dbtCommands = values

	return s
}

// Trigger sets what starts a run; see the Trigger constants for the ones each job type takes.
func (s *CreateTransformationJobService) Trigger(value string) *CreateTransformationJobService {
	s.trigger = &value

	return s
}

// RunSourceFreshness runs dbt source freshness first. DEPLOY jobs require it; others reject it.
func (s *CreateTransformationJobService) RunSourceFreshness(value bool) *CreateTransformationJobService {
	s.runSourceFreshness = &value

	return s
}

// GenerateDocsOnRun runs dbt docs generate last. DEPLOY jobs require it; others reject it.
func (s *CreateTransformationJobService) GenerateDocsOnRun(value bool) *CreateTransformationJobService {
	s.generateDocsOnRun = &value

	return s
}

// Schedule sets when a SCHEDULED job runs. Other triggers reject it.
func (s *CreateTransformationJobService) Schedule(value *Schedule) *CreateTransformationJobService {
	s.schedule = value

	return s
}

// IntegrationIDs sets the Pipeline whose syncs start an ON_PIPELINE_SYNC job: exactly one.
func (s *CreateTransformationJobService) IntegrationIDs(values ...int64) *CreateTransformationJobService {
	s.integrationIDs = values

	return s
}

// DeferralEnvironmentID sets the environment a CI or MERGE job defers to.
func (s *CreateTransformationJobService) DeferralEnvironmentID(value int64) *CreateTransformationJobService {
	s.deferralEnvironmentID = &value

	return s
}

// Do creates the job.
func (s *CreateTransformationJobService) Do(ctx context.Context) (JobResponse, error) {
	var response JobResponse

	err := s.HTTPService.Do(ctx, http.MethodPost, jobsPath, s.request(s.projectID), nil, &response)

	return response, err
}
