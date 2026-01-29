package jobs

import "time"

type JobStatus string

const (
	StatusPending    JobStatus = "PENDING"
	StatusProcessing JobStatus = "PROCESSING"
	StatusCompleted  JobStatus = "COMPLETED"
	StatusFailed     JobStatus = "FAILED"
)

// need to be updated in future based on the requirement
type Job struct {
	ID        string
	Status    JobStatus
	Payload   string
	CreatedAt time.Time
	UpdatedAt time.Time
	Attempts  int
	Err       string
}
