package transformationjobs

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// UpdateTransformationJobService replaces a job's settings: a setting left unset is cleared. An
// active scheduled or Pipeline-triggered DEPLOY job reports INITIALIZING again while its trigger is
// set up; a disabled job stays disabled.
type UpdateTransformationJobService struct {
	httputils.HTTPService
	jobFields

	jobID *int64
}

// JobID sets the job to update.
func (s *UpdateTransformationJobService) JobID(value int64) *UpdateTransformationJobService {
	s.jobID = &value

	return s
}

// JobName sets the job's name, unique within the project.
func (s *UpdateTransformationJobService) JobName(value string) *UpdateTransformationJobService {
	s.jobName = &value

	return s
}

// EnvironmentID sets the environment the job runs in.
func (s *UpdateTransformationJobService) EnvironmentID(value int64) *UpdateTransformationJobService {
	s.environmentID = &value

	return s
}

// JobType sets JobTypeDeploy, JobTypeCI or JobTypeMerge. A job's type can't change.
func (s *UpdateTransformationJobService) JobType(value string) *UpdateTransformationJobService {
	s.jobType = &value

	return s
}

// DbtCommands sets the commands to run, such as "dbt build". Leave out "dbt deps": it always runs
// first.
func (s *UpdateTransformationJobService) DbtCommands(values ...string) *UpdateTransformationJobService {
	s.dbtCommands = values

	return s
}

// Trigger sets what starts a run; see the Trigger constants for the ones each job type takes.
func (s *UpdateTransformationJobService) Trigger(value string) *UpdateTransformationJobService {
	s.trigger = &value

	return s
}

// RunSourceFreshness runs dbt source freshness first. DEPLOY jobs require it; others reject it.
func (s *UpdateTransformationJobService) RunSourceFreshness(value bool) *UpdateTransformationJobService {
	s.runSourceFreshness = &value

	return s
}

// GenerateDocsOnRun runs dbt docs generate last. DEPLOY jobs require it; others reject it.
func (s *UpdateTransformationJobService) GenerateDocsOnRun(value bool) *UpdateTransformationJobService {
	s.generateDocsOnRun = &value

	return s
}

// Schedule sets when a SCHEDULED job runs. Other triggers reject it.
func (s *UpdateTransformationJobService) Schedule(value *Schedule) *UpdateTransformationJobService {
	s.schedule = value

	return s
}

// IntegrationIDs sets the Pipeline whose syncs start an ON_PIPELINE_SYNC job: exactly one.
func (s *UpdateTransformationJobService) IntegrationIDs(values ...int64) *UpdateTransformationJobService {
	s.integrationIDs = values

	return s
}

// DeferralEnvironmentID sets the environment a CI or MERGE job defers to.
func (s *UpdateTransformationJobService) DeferralEnvironmentID(value int64) *UpdateTransformationJobService {
	s.deferralEnvironmentID = &value

	return s
}

// Do updates the job.
func (s *UpdateTransformationJobService) Do(ctx context.Context) (JobResponse, error) {
	var response JobResponse

	if s.jobID == nil {
		return response, errors.New("hevo: missing required jobID")
	}

	err := s.HTTPService.Do(ctx, http.MethodPut, jobPath(*s.jobID, ""), s.request(nil), nil, &response)

	return response, err
}
