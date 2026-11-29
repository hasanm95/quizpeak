package course

type Course struct {
	ID int `json:"id"`
	Title string `json:"title"`
}

type CreateCourseRequest struct {
	Title string `json:"title" validate:"required"`
}

type Module struct {
	ID int `json:"id"`
	Title string `json:"title"`
	CourseID int `json:"course_id"`
	SortOrder int `json:"sort_order"`
}

type CreateModuleRequest struct {
	Title string `json:"title" validate:"required"`
	SortOrder int `json:"sort_order" validate:"required"`
}