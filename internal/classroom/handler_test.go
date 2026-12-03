package classroom

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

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
