package exam

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth/v5"
)

type mockExamService struct {
	ExamServiceInterface
	submitFn func(ctx context.Context, studentID, attemptID int64) (*ExamAttempt, error)
	resultFn func(ctx context.Context, attemptID, studentID int64) (*AttemptResultResponse, error)
}

func (m *mockExamService) SubmitAttempt(ctx context.Context, studentID, attemptID int64) (*ExamAttempt, error) {
	return m.submitFn(ctx, studentID, attemptID)
}

func (m *mockExamService) GetAttemptResult(ctx context.Context, attemptID, studentID int64) (*AttemptResultResponse, error) {
	return m.resultFn(ctx, attemptID, studentID)
}

func withAuthUser(ctx context.Context, userID int64) context.Context {
	tokenAuth := jwtauth.New("HS256", []byte("test-secret"), nil)
	token, _, _ := tokenAuth.Encode(map[string]any{
		"user_id": float64(userID),
	})
	return jwtauth.NewContext(ctx, token, nil)
}

func TestSubmitAttemptHandler_StatusCodes(t *testing.T) {
	tests := []struct {
		name           string
		serviceErr     error
		expectedStatus int
	}{
		{
			name:           "unknown attempt returns 404",
			serviceErr:     ErrAttemptNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "wrong owner returns 403",
			serviceErr:     ErrForbiddenAttempt,
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "already closed returns 409",
			serviceErr:     ErrAttemptAlreadyClosed,
			expectedStatus: http.StatusConflict,
		},
		{
			name:           "repeat submit returns success (204)",
			serviceErr:     nil,
			expectedStatus: http.StatusNoContent,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockExamService{
				submitFn: func(ctx context.Context, studentID, attemptID int64) (*ExamAttempt, error) {
					if tc.serviceErr != nil {
						return nil, tc.serviceErr
					}
					return &ExamAttempt{
						ID:     attemptID,
						Status: "submitted",
					}, nil
				},
			}

			h := NewExamHandler(svc)

			req := httptest.NewRequest(http.MethodPost, "/attempts/100/submit", nil)

			// Inject Chi URL param {id} = "100"
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", "100")
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			// Inject authenticated studentID into context (adjust to match your middleware helper)
			req = req.WithContext(withAuthUser(req.Context(), 42))

			rec := httptest.NewRecorder()
			h.SubmitAttempt(rec, req)

			if rec.Code != tc.expectedStatus {
				t.Errorf("expected status %d, got %d (body: %s)", tc.expectedStatus, rec.Code, rec.Body.String())
			}
			if tc.expectedStatus == http.StatusNoContent && rec.Body.Len() != 0 {
				t.Errorf("expected empty body for 204, got %q", rec.Body.String())
			}
		})
	}
}

func TestSubmitAttemptHandler_UnauthorizedWithoutToken(t *testing.T) {
	h := NewExamHandler(&mockExamService{
		submitFn: func(context.Context, int64, int64) (*ExamAttempt, error) {
			t.Fatal("service should not be called without authentication")
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/attempts/100/submit", nil)
	rec := httptest.NewRecorder()
	h.SubmitAttempt(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rec.Code)
	}
}

func TestSubmitAttemptHandler_InvalidAttemptID(t *testing.T) {
	h := NewExamHandler(&mockExamService{
		submitFn: func(context.Context, int64, int64) (*ExamAttempt, error) {
			t.Fatal("service should not be called for invalid id")
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/attempts/not-a-number/submit", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-a-number")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req = req.WithContext(withAuthUser(req.Context(), 42))

	rec := httptest.NewRecorder()
	h.SubmitAttempt(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}
