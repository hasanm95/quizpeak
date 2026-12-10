package course

import "time"

type Course struct {
	ID        int64
	Title     string
	CreatedBy *int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Module struct {
	ID        int64
	Title     string
	CourseID  int64
	SortOrder int
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Lesson struct {
	ID        int64
	Title     string
	Length    int
	VideoURL  string
	Content   string
	ModuleID  int64
	SortOrder int
	CreatedAt time.Time
	UpdatedAt time.Time
}

type LessonProgress struct {
	UserID      int64
	LessonID    int64
	LastSeen    int
	IsCompleted bool
}

type Enrollment struct {
	StudentID int64
	CourseID  int64
}
