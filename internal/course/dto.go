package course

type CreateCourseRequest struct {
	Title string `json:"title" validate:"required"`
}

type CreateModuleRequest struct {
	Title     string `json:"title" validate:"required"`
	SortOrder int    `json:"sort_order" validate:"required"`
}

type CreateLessonRequest struct {
	Title     string `json:"title" validate:"required"`
	Length    int    `json:"length" validate:"required"`
	VideoURL  string `json:"video_url" validate:"required,http_url"`
	Content   string `json:"content" validate:"required"`
	SortOrder int    `json:"sort_order" validate:"required"`
}

type UpdateLessonProgressRequest struct {
	LastSeen    *int  `json:"last_seen" validate:"required,min=0"`
	IsCompleted *bool `json:"is_completed" validate:"required"`
}

type EnrollStudentRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type CourseResponse struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type ModuleResponse struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	CourseID  int64  `json:"course_id"`
	SortOrder int    `json:"sort_order"`
}

type LessonResponse struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Length    int    `json:"length"`
	VideoURL  string `json:"video_url"`
	Content   string `json:"content"`
	ModuleID  int64  `json:"module_id"`
	SortOrder int    `json:"sort_order"`
}

type LessonProgressResponse struct {
	UserID      int64 `json:"user_id"`
	LessonID    int64 `json:"lesson_id"`
	LastSeen    int   `json:"last_seen"`
	IsCompleted bool  `json:"is_completed"`
}

type LessonDetailResponse struct {
	ID          int64   `json:"id"`
	ModuleID    int64   `json:"module_id"`
	Title       string  `json:"title"`
	Length      int     `json:"length"`
	VideoURL    *string `json:"video_url,omitempty"`
	Content     *string `json:"content,omitempty"`
	SortOrder   int     `json:"sort_order"`
	LastSeen    int     `json:"last_seen"`
	IsCompleted bool    `json:"is_completed"`
}

type ModuleDetailResponse struct {
	ID        int64                  `json:"id"`
	CourseID  int64                  `json:"course_id"`
	Title     string                 `json:"title"`
	SortOrder int                    `json:"sort_order"`
	Lessons   []LessonDetailResponse `json:"lessons"`
}

type CourseDetailResponse struct {
	Course           CourseResponse         `json:"course"`
	TotalLessons     int                    `json:"total_lessons"`
	CompletedLessons int                    `json:"completed_lessons"`
	Modules          []ModuleDetailResponse `json:"modules"`
}

func (c *Course) ToResponse() CourseResponse {
	return CourseResponse{
		ID:    c.ID,
		Title: c.Title,
	}
}

func (m *Module) ToResponse() ModuleResponse {
	return ModuleResponse{
		ID:        m.ID,
		Title:     m.Title,
		CourseID:  m.CourseID,
		SortOrder: m.SortOrder,
	}
}

func (l *Lesson) ToResponse() LessonResponse {
	return LessonResponse{
		ID:        l.ID,
		Title:     l.Title,
		Length:    l.Length,
		VideoURL:  l.VideoURL,
		Content:   l.Content,
		ModuleID:  l.ModuleID,
		SortOrder: l.SortOrder,
	}
}

func (p *LessonProgress) ToResponse() LessonProgressResponse {
	return LessonProgressResponse{
		UserID:      p.UserID,
		LessonID:    p.LessonID,
		LastSeen:    p.LastSeen,
		IsCompleted: p.IsCompleted,
	}
}

type EnrollmentResponse struct {
	StudentID int64 `json:"student_id"`
	CourseID  int64 `json:"course_id"`
}

func (e *Enrollment) ToResponse() EnrollmentResponse {
	return EnrollmentResponse{
		StudentID: e.StudentID,
		CourseID:  e.CourseID,
	}
}
