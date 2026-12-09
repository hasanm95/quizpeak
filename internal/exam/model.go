package exam

import "time"

type Exam struct {
	ID               int64     `json:"id"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	TimeLimitSeconds int       `json:"time_limit_seconds"`
	OpensAt          time.Time `json:"opens_at"`
	IsPublished      bool      `json:"is_published"`
	CreatedBy        int64     `json:"created_by"`
	CreatedAt        time.Time `json:"created_at"`
	CourseID         int64     `json:"course_id"`
}

type CreateExamRequest struct {
	Title            string    `json:"title" validate:"required,min=3,max=255"`
	Description      string    `json:"description" validate:"max=2000"`
	TimeLimitSeconds int       `json:"time_limit_seconds" validate:"required,gte=0,lte=28800"`
	OpensAt          time.Time `json:"opens_at" validate:"required"`
	IsPublished      bool      `json:"is_published"`
	CourseID         int64     `json:"course_id" validate:"required"`
}

type Question struct {
	ID        int64  `json:"id"`
	ExamID    int64  `json:"exam_id"`
	Title     string `json:"title"`
	Points    int64  `json:"points"`
	SortOrder int    `json:"sort_order"`
}

type AddQuestionRequest struct {
	Title     string `json:"title" validate:"required"`
	Points    int64  `json:"Points" validate:"required,min=1,max=10"`
	SortOrder int    `json:"sort_order"`
}

type UpdateExamPublishRequest struct {
	IsPublished *bool `json:"is_published" validate:"required"`
}

type Option struct {
	ID         int64  `json:"id"`
	QuestionID int64  `json:"question_id"`
	OptionText string `json:"option_text"`
	IsCorrect  bool   `json:"is_correct"`
}

type CreateOptionRequest struct {
	OptionText string `json:"option_text" validate:"required,min=1"`
	IsCorrect  *bool  `json:"is_correct" validate:"required"`
}

type ExamAttempt struct {
	ID          int64      `json:"id"`
	ExamID      int64      `json:"exam_id"`
	StudentID   int64      `json:"student_id"`
	StartedAt   time.Time  `json:"started_at"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	ExpiresAt   time.Time  `json:"expires_at"`
	Status      string     `json:"status"`
	Score       *int       `json:"score,omitempty"`
}

type SaveAnswerRequest struct {
	SelectedOptionID int64 `json:"selected_option_id"`
}

type AttemptAnswer struct {
	AttemptID  int64 `json:"attempt_id"`
	QuestionID int64 `json:"question_id"`
	OptionID   int64 `json:"option_id"`
}

type AttemptOptionDTO struct {
	ID         int64  `json:"id"`
	OptionText string `json:"option_text"`
}

type AttemptQuestionDTO struct {
	ID               int64              `json:"id"`
	Title            string             `json:"title"`
	Points           int64              `json:"points"`
	SortOrder        int                `json:"sort_order"`
	SelectedOptionID *int64             `json:"selected_option_id"`
	Options          []AttemptOptionDTO `json:"options"`
}

type ActiveAttemptResponse struct {
	AttemptID   int64                `json:"attempt_id"`
	ExamID      int64                `json:"exam_id"`
	StartedAt   time.Time            `json:"started_at"`
	ExpiresAt   time.Time            `json:"expires_at"`
	SecondsLeft int                  `json:"seconds_left"`
	Status      string               `json:"status"`
	Questions   []AttemptQuestionDTO `json:"questions"`
}

type ResultOptionDTO struct {
	ID         int64  `json:"id"`
	OptionText string `json:"option_text"`
	IsCorrect  bool   `json:"is_correct"`
}

type ResultQuestionDTO struct {
	ID               int64             `json:"id"`
	Title            string            `json:"title"`
	Points           int64             `json:"points"`
	SortOrder        int               `json:"sort_order"`
	SelectedOptionID *int64            `json:"selected_option_id"`
	EarnedPoints     int64             `json:"earned_points"`
	Options          []ResultOptionDTO `json:"options"`
}

type AttemptResultResponse struct {
	AttemptID   int64               `json:"attempt_id"`
	ExamID      int64               `json:"exam_id"`
	ExamTitle   string              `json:"exam_title"`
	StartedAt   time.Time           `json:"started_at"`
	SubmittedAt time.Time           `json:"submitted_at"`
	Score       int                 `json:"score"`
	TotalPoints int64               `json:"total_points"`
	Questions   []ResultQuestionDTO `json:"questions"`
}

type StudentAttemptSummary struct {
	AttemptID   int64      `json:"attempt_id"`
	ExamID      int64      `json:"exam_id"`
	ExamTitle   string     `json:"exam_title"`
	CourseID    int64      `json:"course_id"`
	CourseTitle string     `json:"course_title"`
	StartedAt   time.Time  `json:"started_at"`
	ExpiresAt   time.Time  `json:"expires_at"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	Status      string     `json:"status"`
	Score       *int       `json:"score,omitempty"`
}

type StudentExamResultRow struct {
	AttemptID    int64      `json:"attempt_id"`
	StudentID    int64      `json:"student_id"`
	StudentName  string     `json:"student_name"`
	StudentEmail string     `json:"student_email"`
	StartedAt    time.Time  `json:"started_at"`
	SubmittedAt  *time.Time `json:"submitted_at,omitempty"`
	Status       string     `json:"status"`
	Score        *int       `json:"score,omitempty"`
}


type TeacherExamResultsResponse struct {
	ExamID      int64                  `json:"exam_id"`
	ExamTitle   string                 `json:"exam_title"`
	TotalPoints int64                  `json:"total_points"`
	Results     []StudentExamResultRow `json:"results"`
}
