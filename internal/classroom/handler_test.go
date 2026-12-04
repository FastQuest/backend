package classroom

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"flashquest/internal/appcontext"
	"github.com/gorilla/mux"
)

type participantListServiceStub struct {
	Service
	includeName  bool
	includeEmail bool
}

func (s *participantListServiceStub) ListParticipants(_ uint, _ string, _ uint, includeName, includeEmail bool) ([]ParticipantResponse, error) {
	s.includeName = includeName
	s.includeEmail = includeEmail
	response := ParticipantResponse{UserID: 8, Status: StatusActive}
	if includeName {
		response.Name = "Ana"
	}
	if includeEmail {
		response.Email = "ana@example.com"
	}
	return []ParticipantResponse{response}, nil
}

type invitationHandlerServiceStub struct {
	Service
	createdUserID *uint
	createdEmail  string
	acceptedToken string
}

type activityCreateHandlerServiceStub struct {
	Service
	deadlineAt *time.Time
}

func (s *activityCreateHandlerServiceStub) CreateActivity(_ uint, _ string, classroomID, questionSetID uint, title string, deadlineAt *time.Time) (ActivityResponse, error) {
	s.deadlineAt = deadlineAt
	return ActivityResponse{
		ClassroomID: classroomID, QuestionSetID: questionSetID, Title: title, DeadlineAt: deadlineAt,
	}, nil
}

func (s *invitationHandlerServiceStub) CreateInvitation(_ uint, _ string, classroomID uint, userID *uint, email string) (InvitationResponse, error) {
	s.createdUserID = userID
	s.createdEmail = email
	return InvitationResponse{
		ID: 19, ClassroomID: classroomID, Email: email, Token: "opaque-token",
		Status: InvitationStatusPending, ExpiresAt: time.Now().Add(time.Hour),
	}, nil
}

func (s *invitationHandlerServiceStub) GetInvitationByToken(token string) (InvitationPreviewResponse, error) {
	return InvitationPreviewResponse{
		ID: 19, ClassroomID: 8, ClassroomName: "Biology",
		ExpiresAt: time.Now().Add(time.Hour), Status: InvitationStatusPending,
	}, nil
}

func (s *invitationHandlerServiceStub) AcceptInvitationByToken(userID uint, token string) (ParticipantResponse, error) {
	s.acceptedToken = token
	return ParticipantResponse{UserID: userID, Status: StatusActive}, nil
}

func TestListParticipantsIncludeNameQueryOption(t *testing.T) {
	for _, testCase := range []struct {
		name           string
		query          string
		includeName    bool
		includeEmail   bool
		wantName       string
		wantEmailValue string
	}{
		{name: "default omits details", wantName: "", wantEmailValue: ""},
		{name: "include name", query: "?include=name", includeName: true, wantName: "Ana"},
		{name: "include email", query: "?include=email", includeEmail: true, wantEmailValue: "ana@example.com"},
		{name: "include name and email", query: "?include=name,email", includeName: true, includeEmail: true, wantName: "Ana", wantEmailValue: "ana@example.com"},
		{name: "comma separated include", query: "?include=user,name,email", includeName: true, includeEmail: true, wantName: "Ana", wantEmailValue: "ana@example.com"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			service := &participantListServiceStub{}
			handler := NewHandler(service)
			ctx := appcontext.WithUserID(context.Background(), 1)
			ctx = appcontext.WithRole(ctx, "Professor")
			request := httptest.NewRequest(http.MethodGet, "/classrooms/12/participants"+testCase.query, nil).WithContext(ctx)
			request = mux.SetURLVars(request, map[string]string{"id": "12"})
			recorder := httptest.NewRecorder()

			handler.ListParticipants(recorder, request)
			if recorder.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d: %s", recorder.Code, recorder.Body.String())
			}
			if service.includeName != testCase.includeName || service.includeEmail != testCase.includeEmail {
				t.Fatalf("expected includeName=%t includeEmail=%t, got %t %t", testCase.includeName, testCase.includeEmail, service.includeName, service.includeEmail)
			}

			var response []ParticipantResponse
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if len(response) != 1 || response[0].Name != testCase.wantName || response[0].Email != testCase.wantEmailValue {
				t.Fatalf("unexpected participant response: %#v", response)
			}
		})
	}
}

func TestCreateActivityAcceptsOptionalDeadline(t *testing.T) {
	for _, testCase := range []struct {
		name         string
		body         string
		wantDeadline string
	}{
		{
			name:         "with deadline",
			body:         `{"title":"Quiz","question_set_id":5,"deadline_at":"2026-12-10T23:59:00-03:00"}`,
			wantDeadline: "2026-12-10T23:59:00-03:00",
		},
		{name: "without deadline", body: `{"title":"Quiz","question_set_id":5}`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			service := &activityCreateHandlerServiceStub{}
			handler := NewHandler(service)
			ctx := appcontext.WithUserID(context.Background(), 1)
			ctx = appcontext.WithRole(ctx, "Professor")
			request := httptest.NewRequest(http.MethodPost, "/classrooms/8/activities", strings.NewReader(testCase.body)).WithContext(ctx)
			request = mux.SetURLVars(request, map[string]string{"id": "8"})
			recorder := httptest.NewRecorder()

			handler.CreateActivity(recorder, request)
			if recorder.Code != http.StatusCreated {
				t.Fatalf("expected status 201, got %d: %s", recorder.Code, recorder.Body.String())
			}
			if testCase.wantDeadline == "" {
				if service.deadlineAt != nil {
					t.Fatalf("expected no deadline, got %v", service.deadlineAt)
				}
				return
			}
			expectedDeadline, err := time.Parse(time.RFC3339, testCase.wantDeadline)
			if err != nil {
				t.Fatalf("parse expected deadline: %v", err)
			}
			if service.deadlineAt == nil || !service.deadlineAt.Equal(expectedDeadline) {
				t.Fatalf("expected deadline %v, got %v", expectedDeadline, service.deadlineAt)
			}
		})
	}
}

func TestInvitationLinkHandlersCreatePreviewAndAccept(t *testing.T) {
	service := &invitationHandlerServiceStub{}
	handler := NewHandler(service)

	createContext := appcontext.WithUserID(context.Background(), 1)
	createContext = appcontext.WithRole(createContext, "Professor")
	createRequest := httptest.NewRequest(http.MethodPost, "/classrooms/8/invitations", strings.NewReader(`{"email":"new@sempreceub.com"}`)).WithContext(createContext)
	createRequest = mux.SetURLVars(createRequest, map[string]string{"id": "8"})
	createRecorder := httptest.NewRecorder()
	handler.CreateInvitation(createRecorder, createRequest)
	if createRecorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", createRecorder.Code, createRecorder.Body.String())
	}
	if service.createdUserID != nil || service.createdEmail != "new@sempreceub.com" {
		t.Fatalf("unexpected invitation recipient forwarded to service: user=%v email=%q", service.createdUserID, service.createdEmail)
	}
	var created InvitationResponse
	if err := json.Unmarshal(createRecorder.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created invitation: %v", err)
	}
	if created.Token != "opaque-token" || created.Status != InvitationStatusPending {
		t.Fatalf("unexpected create response: %+v", created)
	}

	previewRequest := httptest.NewRequest(http.MethodGet, "/classroom-invitations/opaque-token", nil)
	previewRequest = mux.SetURLVars(previewRequest, map[string]string{"token": "opaque-token"})
	previewRecorder := httptest.NewRecorder()
	handler.GetInvitationPreview(previewRecorder, previewRequest)
	if previewRecorder.Code != http.StatusOK {
		t.Fatalf("expected public preview 200, got %d: %s", previewRecorder.Code, previewRecorder.Body.String())
	}
	var preview InvitationPreviewResponse
	if err := json.Unmarshal(previewRecorder.Body.Bytes(), &preview); err != nil {
		t.Fatalf("decode invitation preview: %v", err)
	}
	if preview.ClassroomName != "Biology" || preview.Status != InvitationStatusPending {
		t.Fatalf("unexpected invitation preview: %+v", preview)
	}

	acceptContext := appcontext.WithUserID(context.Background(), 44)
	acceptRequest := httptest.NewRequest(http.MethodPost, "/classroom-invitations/opaque-token/accept", nil).WithContext(acceptContext)
	acceptRequest = mux.SetURLVars(acceptRequest, map[string]string{"token": "opaque-token"})
	acceptRecorder := httptest.NewRecorder()
	handler.AcceptInvitation(acceptRecorder, acceptRequest)
	if acceptRecorder.Code != http.StatusOK || service.acceptedToken != "opaque-token" {
		t.Fatalf("expected token acceptance for authenticated user, got status %d and token %q: %s", acceptRecorder.Code, service.acceptedToken, acceptRecorder.Body.String())
	}
}
