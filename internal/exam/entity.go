package exam

import "time"

type Exam struct {
	ID               int64
	Title            string
	Description      string
	TimeLimitSeconds int
	OpensAt          time.Time
	IsPublished      bool
	CreatedBy        int64
	CreatedAt        time.Time
	CourseID         int64
}

type Question struct {
	ID        int64
	ExamID    int64
	Title     string
	Points    int64
	SortOrder int
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Option struct {
	ID         int64
	QuestionID int64
	OptionText string
	IsCorrect  bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type ExamAttempt struct {
	ID          int64
	ExamID      int64
	StudentID   int64
	StartedAt   time.Time
	SubmittedAt *time.Time
	ExpiresAt   time.Time
	Status      string
	Score       *int
}

type AttemptAnswer struct {
	AttemptID  int64
	QuestionID int64
	OptionID   int64
}
