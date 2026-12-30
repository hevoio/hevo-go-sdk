package transformationjobs

// jobFields are the settings of a job's create and update, which take the same body apart from
// the project.
type jobFields struct {
	jobName               *string
	environmentID         *int64
	jobType               *string
	dbtCommands           []string
	trigger               *string
	runSourceFreshness    *bool
	generateDocsOnRun     *bool
	schedule              *Schedule
	integrationIDs        []int64
	deferralEnvironmentID *int64
}

func (f *jobFields) request(projectID *int64) *jobRequest {
	return &jobRequest{
		JobName:               f.jobName,
		ProjectID:             projectID,
		EnvironmentID:         f.environmentID,
		JobType:               f.jobType,
		DbtCommands:           f.dbtCommands,
		Trigger:               f.trigger,
		RunSourceFreshness:    f.runSourceFreshness,
		GenerateDocsOnRun:     f.generateDocsOnRun,
		Schedule:              f.schedule.request(),
		IntegrationIDs:        f.integrationIDs,
		DeferralEnvironmentID: f.deferralEnvironmentID,
	}
}
