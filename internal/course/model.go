package course

type Course struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type CreateCourseRequest struct {
	Title string `json:"title" validate:"required"`
}

type Module struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	CourseID  int    `json:"course_id"`
	SortOrder int    `json:"sort_order"`
}

type CreateModuleRequest struct {
	Title     string `json:"title" validate:"required"`
	SortOrder int    `json:"sort_order" validate:"required"`
}

type Lesson struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Length    int    `json:"length"`
	VideoURL  string `json:"video_url"`
	Content   string `json:"content"`
	ModuleID  int    `json:"module_id"`
	SortOrder int    `json:"sort_order"`
}

type CreateLessonRequest struct {
	Title     string `json:"title" validate:"required"`
	Length    int    `json:"length" validate:"required"`
	VideoURL  string `json:"video_url" validate:"required,http_url"`
	Content   string `json:"content" validate:"required"`
	SortOrder int    `json:"sort_order" validate:"required"`
}

type LessonWithProgress struct {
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

type ModuleWithLessons struct {
	ID        int64                `json:"id"`
	CourseID  int64                `json:"course_id"`
	Title     string               `json:"title"`
	SortOrder int                  `json:"sort_order"`
	Lessons   []LessonWithProgress `json:"lessons"`
}

type CourseDetailResponse struct {
	Course           Course              `json:"course"`
	TotalLessons     int                 `json:"total_lessons"`
	CompletedLessons int                 `json:"completed_lessons"`
	Modules          []ModuleWithLessons `json:"modules"`
}

type UpdateLessonProgressRequest struct {
	LastSeen    *int  `json:"last_seen" validate:"required,min=0"`
	IsCompleted *bool `json:"is_completed" validate:"required"`
}

type LessonProgress struct {
	UserID      int64 `json:"user_id"`
	LessonID    int64 `json:"lesson_id"`
	LastSeen    int   `json:"last_seen"`
	IsCompleted bool  `json:"is_completed"`
}
