package course

type Course struct {
	ID int `json:"id"`
	Title string `json:"title"`
}

type CreateCourseRequest struct {
	Title string `json:"title" validate:"required"`
}
