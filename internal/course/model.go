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
