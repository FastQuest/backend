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
	includeName bool
}

func (s *participantListServiceStub) ListParticipants(_ uint, _ string, _ uint, includeName bool) ([]ParticipantResponse, error) {
	s.includeName = includeName
	response := ParticipantResponse{UserID: 8, Status: StatusActive}
	if includeName {
		response.Name = "Ana"
	}
	return []ParticipantResponse{response}, nil
}

func TestListParticipantsIncludeNameQueryOption(t *testing.T) {
	for _, testCase := range []struct {
		name        string
		query       string
		wantInclude bool
		wantName    string
	}{
		{name: "default omits name", wantName: ""},
		{name: "include name", query: "?include=name", wantInclude: true, wantName: "Ana"},
		{name: "comma separated include", query: "?include=user,name", wantInclude: true, wantName: "Ana"},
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
			if service.includeName != testCase.wantInclude {
				t.Fatalf("expected includeName=%t, got %t", testCase.wantInclude, service.includeName)
			}

			var response []ParticipantResponse
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if len(response) != 1 || response[0].Name != testCase.wantName {
				t.Fatalf("unexpected participant response: %#v", response)
			}
		})
	}
}
