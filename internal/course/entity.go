package course

type Course struct {
	ID    int64
	Title string
}

type Module struct {
	ID        int64
	Title     string
	CourseID  int64
	SortOrder int
}

type Lesson struct {
	ID        int64
	Title     string
	Length    int
	VideoURL  string
	Content   string
	ModuleID  int64
	SortOrder int
}

type LessonProgress struct {
	UserID      int64
	LessonID    int64
	LastSeen    int
	IsCompleted bool
}
