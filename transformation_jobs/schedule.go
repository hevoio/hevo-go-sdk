package transformationjobs

// Schedule types and the one setting each takes.
const (
	// ScheduleTypeTimeOfDay runs once a day at RunAt.
	ScheduleTypeTimeOfDay = "TIME_OF_DAY"
	// ScheduleTypeFixedInterval runs every IntervalHours.
	ScheduleTypeFixedInterval = "FIXED_INTERVAL"
	// ScheduleTypeCron runs on CronExpression.
	ScheduleTypeCron = "CRON"
)

// Days for RunOnDays.
const (
	Sunday    = "SUNDAY"
	Monday    = "MONDAY"
	Tuesday   = "TUESDAY"
	Wednesday = "WEDNESDAY"
	Thursday  = "THURSDAY"
	Friday    = "FRIDAY"
	Saturday  = "SATURDAY"
)

// Schedule is when a SCHEDULED job runs. Start one with hevo.NewTransformationSchedule.
type Schedule struct {
	scheduleType   *string
	runAt          *string
	intervalHours  *int
	cronExpression *string
	runOnDays      []string
}

type scheduleRequest struct {
	ScheduleType   *string  `json:"schedule_type,omitempty"`
	RunAt          *string  `json:"run_at,omitempty"`
	IntervalHours  *int     `json:"interval_hours,omitempty"`
	CronExpression *string  `json:"cron_expression,omitempty"`
	RunOnDays      []string `json:"run_on_days,omitempty"`
}

// ScheduleType sets ScheduleTypeTimeOfDay, ScheduleTypeFixedInterval or ScheduleTypeCron.
func (s *Schedule) ScheduleType(value string) *Schedule {
	s.scheduleType = &value

	return s
}

// RunAt sets the UTC time of a TIME_OF_DAY schedule, as HH:MM.
func (s *Schedule) RunAt(value string) *Schedule {
	s.runAt = &value

	return s
}

// IntervalHours sets the hours between runs of a FIXED_INTERVAL schedule, from 1 to 24.
func (s *Schedule) IntervalHours(value int) *Schedule {
	s.intervalHours = &value

	return s
}

// CronExpression sets a five-field cron expression, at least 5 minutes between runs.
func (s *Schedule) CronExpression(value string) *Schedule {
	s.cronExpression = &value

	return s
}

// RunOnDays limits a TIME_OF_DAY or FIXED_INTERVAL schedule to these days. Left unset, it runs
// every day.
func (s *Schedule) RunOnDays(values ...string) *Schedule {
	s.runOnDays = values

	return s
}

func (s *Schedule) request() *scheduleRequest {
	if s == nil {
		return nil
	}

	return &scheduleRequest{
		ScheduleType:   s.scheduleType,
		RunAt:          s.runAt,
		IntervalHours:  s.intervalHours,
		CronExpression: s.cronExpression,
		RunOnDays:      s.runOnDays,
	}
}
