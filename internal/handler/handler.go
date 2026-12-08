package handler

import (
	"github.com/hasanm95/quizpeak/internal/auth"
	"github.com/hasanm95/quizpeak/internal/course"
	"github.com/hasanm95/quizpeak/internal/exam"
)

type Handlers struct {
	Auth   *auth.AuthHandler
	Course *course.CourseHandler
	Exam   *exam.ExamHandler
}
