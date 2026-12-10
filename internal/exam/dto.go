package exam

import "time"

type CreateExamRequest struct {
	Title            string    `json:"title" validate:"required,min=3,max=255"`
	Description      string    `json:"description" validate:"max=2000"`
	TimeLimitSeconds int       `json:"time_limit_seconds" validate:"required,gte=0,lte=28800"`
	OpensAt          time.Time `json:"opens_at" validate:"required"`
	IsPublished      bool      `json:"is_published"`
	CourseID         int64     `json:"course_id" validate:"required"`
}

type AddQuestionRequest struct {
	Title     string `json:"title" validate:"required"`
	Points    int64  `json:"points" validate:"required,min=1,max=10"`
	SortOrder int    `json:"sort_order"`
}

type UpdateExamPublishRequest struct {
	IsPublished *bool `json:"is_published" validate:"required"`
}

type CreateOptionRequest struct {
	OptionText string `json:"option_text" validate:"required,min=1"`
	IsCorrect  *bool  `json:"is_correct" validate:"required"`
}

type SaveAnswerRequest struct {
	SelectedOptionID int64 `json:"selected_option_id"`
}

type ExamResponse struct {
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

type QuestionResponse struct {
	ID        int64  `json:"id"`
	ExamID    int64  `json:"exam_id"`
	Title     string `json:"title"`
	Points    int64  `json:"points"`
	SortOrder int    `json:"sort_order"`
}

type OptionResponse struct {
	ID         int64  `json:"id"`
	QuestionID int64  `json:"question_id"`
	OptionText string `json:"option_text"`
	IsCorrect  bool   `json:"is_correct"`
}

type ExamAttemptResponse struct {
	ID          int64      `json:"id"`
	ExamID      int64      `json:"exam_id"`
	StudentID   int64      `json:"student_id"`
	StartedAt   time.Time  `json:"started_at"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	ExpiresAt   time.Time  `json:"expires_at"`
	Status      string     `json:"status"`
	Score       *int       `json:"score,omitempty"`
}

type AttemptAnswerResponse struct {
	AttemptID  int64 `json:"attempt_id"`
	QuestionID int64 `json:"question_id"`
	OptionID   int64 `json:"option_id"`
}

type AttemptOptionResponse struct {
	ID         int64  `json:"id"`
	OptionText string `json:"option_text"`
}

type AttemptQuestionResponse struct {
	ID               int64                   `json:"id"`
	Title            string                  `json:"title"`
	Points           int64                   `json:"points"`
	SortOrder        int                     `json:"sort_order"`
	SelectedOptionID *int64                  `json:"selected_option_id"`
	Options          []AttemptOptionResponse `json:"options"`
}

type ActiveAttemptResponse struct {
	AttemptID   int64                     `json:"attempt_id"`
	ExamID      int64                     `json:"exam_id"`
	StartedAt   time.Time                 `json:"started_at"`
	ExpiresAt   time.Time                 `json:"expires_at"`
	SecondsLeft int                       `json:"seconds_left"`
	Status      string                    `json:"status"`
	Questions   []AttemptQuestionResponse `json:"questions"`
}

type ResultOptionResponse struct {
	ID         int64  `json:"id"`
	OptionText string `json:"option_text"`
	IsCorrect  bool   `json:"is_correct"`
}

type ResultQuestionResponse struct {
	ID               int64                  `json:"id"`
	Title            string                 `json:"title"`
	Points           int64                  `json:"points"`
	SortOrder        int                    `json:"sort_order"`
	SelectedOptionID *int64                 `json:"selected_option_id"`
	EarnedPoints     int64                  `json:"earned_points"`
	Options          []ResultOptionResponse `json:"options"`
}

type AttemptResultResponse struct {
	AttemptID   int64                    `json:"attempt_id"`
	ExamID      int64                    `json:"exam_id"`
	ExamTitle   string                   `json:"exam_title"`
	StartedAt   time.Time                `json:"started_at"`
	SubmittedAt time.Time                `json:"submitted_at"`
	Score       int                      `json:"score"`
	TotalPoints int64                    `json:"total_points"`
	Questions   []ResultQuestionResponse `json:"questions"`
}

type StudentAttemptSummaryResponse struct {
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

type StudentExamResultResponse struct {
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
	ExamID      int64                       `json:"exam_id"`
	ExamTitle   string                      `json:"exam_title"`
	TotalPoints int64                       `json:"total_points"`
	Results     []StudentExamResultResponse `json:"results"`
}

func (e *Exam) ToResponse() ExamResponse {
	return ExamResponse{
		ID:               e.ID,
		Title:            e.Title,
		Description:      e.Description,
		TimeLimitSeconds: e.TimeLimitSeconds,
		OpensAt:          e.OpensAt,
		IsPublished:      e.IsPublished,
		CreatedBy:        e.CreatedBy,
		CreatedAt:        e.CreatedAt,
		CourseID:         e.CourseID,
	}
}

func (q *Question) ToResponse() QuestionResponse {
	return QuestionResponse{
		ID:        q.ID,
		ExamID:    q.ExamID,
		Title:     q.Title,
		Points:    q.Points,
		SortOrder: q.SortOrder,
	}
}

func (o *Option) ToResponse() OptionResponse {
	return OptionResponse{
		ID:         o.ID,
		QuestionID: o.QuestionID,
		OptionText: o.OptionText,
		IsCorrect:  o.IsCorrect,
	}
}

func (a *ExamAttempt) ToResponse() ExamAttemptResponse {
	return ExamAttemptResponse{
		ID:          a.ID,
		ExamID:      a.ExamID,
		StudentID:   a.StudentID,
		StartedAt:   a.StartedAt,
		SubmittedAt: a.SubmittedAt,
		ExpiresAt:   a.ExpiresAt,
		Status:      a.Status,
		Score:       a.Score,
	}
}

func (a *AttemptAnswer) ToResponse() AttemptAnswerResponse {
	return AttemptAnswerResponse{
		AttemptID:  a.AttemptID,
		QuestionID: a.QuestionID,
		OptionID:   a.OptionID,
	}
}
