package enums

type JobStatus string

const (
	JobStatusPending    JobStatus = "pending"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
	JobStatusDead       JobStatus = "dead"
)

func JobStatusAll() []JobStatus {
	return []JobStatus{JobStatusPending, JobStatusDead, JobStatusProcessing, JobStatusCompleted, JobStatusFailed}
}
