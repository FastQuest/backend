package classroom

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"flashquest/internal/appcontext"
	"flashquest/pkg/apiresp"

	"github.com/gorilla/mux"
)

type Handler struct{ service Service }

func NewHandler(service Service) *Handler { return &Handler{service: service} }

// CreateClassroom creates a classroom for the authenticated user.
// @Summary Create a classroom
// @Description Creates a private, active classroom with the authenticated user as its owner.
// @Tags Classrooms
// @Accept json
// @Produce json
// @Param classroom body CreateClassroomRequest true "Classroom name"
// @Success 201 {object} ClassroomResponse
// @Failure 400 {object} apiresp.ErrorResponse "Invalid JSON body or classroom name"
// @Failure 401 {object} apiresp.ErrorResponse "Unauthenticated"
// @Failure 500 {object} apiresp.ErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /classrooms [post]
func (h *Handler) CreateClassroom(w http.ResponseWriter, r *http.Request) {
	var request CreateClassroomRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON body")
		return
	}
	userID, _, ok := authContext(w, r)
	if !ok {
		return
	}
	response, err := h.service.CreateClassroom(userID, request.Name)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusCreated)
}

// ListClassrooms lists classrooms created by or actively joined by the authenticated user.
// @Summary List the user's classrooms
// @Tags Classrooms
// @Produce json
// @Success 200 {array} ClassroomResponse
// @Failure 401 {object} apiresp.ErrorResponse "Unauthenticated"
// @Failure 500 {object} apiresp.ErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /classrooms [get]
func (h *Handler) ListClassrooms(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := authContext(w, r)
	if !ok {
		return
	}
	response, err := h.service.ListClassrooms(userID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusOK)
}

// UpdateClassroomStatus activates or archives a classroom.
// @Summary Update classroom status
// @Tags Classrooms
// @Accept json
// @Param id path int true "Classroom ID"
// @Param status body UpdateClassroomStatusRequest true "New classroom status (active or archived)"
// @Success 204 "Classroom status updated"
// @Failure 400 {object} apiresp.ErrorResponse "Invalid JSON body, classroom ID, or status"
// @Failure 401 {object} apiresp.ErrorResponse "Unauthenticated"
// @Failure 403 {object} apiresp.ErrorResponse "Only the classroom owner, a collaborator, or an admin can update its status"
// @Failure 404 {object} apiresp.ErrorResponse "Classroom not found"
// @Failure 500 {object} apiresp.ErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /classrooms/{id}/status [put]
func (h *Handler) UpdateClassroomStatus(w http.ResponseWriter, r *http.Request) {
	var request UpdateClassroomStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON body")
		return
	}
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.service.UpdateClassroomStatus(userID, role, classroomID, request.Status); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AddParticipant adds a user as an active participant in a classroom.
// @Summary Add a classroom participant
// @Tags Classrooms
// @Accept json
// @Produce json
// @Param id path int true "Classroom ID"
// @Param participant body AddParticipantRequest true "User to add"
// @Success 201 {object} ParticipantResponse
// @Failure 400 {object} apiresp.ErrorResponse "Invalid JSON body, classroom ID, or user ID"
// @Failure 401 {object} apiresp.ErrorResponse "Unauthenticated"
// @Failure 403 {object} apiresp.ErrorResponse "Only the classroom owner, a collaborator, or an admin can add participants, and the classroom must be active"
// @Failure 404 {object} apiresp.ErrorResponse "Classroom not found"
// @Failure 409 {object} apiresp.ErrorResponse "User is already a participant"
// @Failure 500 {object} apiresp.ErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /classrooms/{id}/participants [post]
func (h *Handler) AddParticipant(w http.ResponseWriter, r *http.Request) {
	var request AddParticipantRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON body")
		return
	}
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	response, err := h.service.AddParticipant(userID, role, classroomID, request.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusCreated)
}

// RemoveParticipant revokes a user's access to the classroom without deleting its history.
// @Summary Remove a classroom participant
// @Tags Classrooms
// @Param id path int true "Classroom ID"
// @Param userID path int true "Participant user ID"
// @Success 204 "Participant removed"
// @Failure 400 {object} apiresp.ErrorResponse "Invalid classroom or participant ID"
// @Failure 403 {object} apiresp.ErrorResponse "Only classroom managers can remove participants"
// @Failure 404 {object} apiresp.ErrorResponse "Active participant not found"
// @Security BearerAuth
// @Router /classrooms/{id}/participants/{userID} [delete]
func (h *Handler) RemoveParticipant(w http.ResponseWriter, r *http.Request) {
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	participantID, ok := pathID(w, r, "userID")
	if !ok {
		return
	}
	if err := h.service.RemoveParticipant(userID, role, classroomID, participantID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListParticipants lists participants in a classroom.
// @Summary List classroom participants
// @Tags Classrooms
// @Produce json
// @Param id path int true "Classroom ID"
// @Param include query string false "Optional fields to include (name,email)"
// @Success 200 {array} ParticipantResponse
// @Failure 400 {object} apiresp.ErrorResponse "Invalid classroom ID"
// @Failure 401 {object} apiresp.ErrorResponse "Unauthenticated"
// @Failure 403 {object} apiresp.ErrorResponse "Only classroom managers can list participants"
// @Failure 404 {object} apiresp.ErrorResponse "Classroom not found"
// @Failure 500 {object} apiresp.ErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /classrooms/{id}/participants [get]
func (h *Handler) ListParticipants(w http.ResponseWriter, r *http.Request) {
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	includeName := false
	includeEmail := false
	for _, include := range strings.Split(r.URL.Query().Get("include"), ",") {
		switch strings.TrimSpace(include) {
		case "name":
			includeName = true
		case "email":
			includeEmail = true
		}
	}
	response, err := h.service.ListParticipants(userID, role, classroomID, includeName, includeEmail)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusOK)
}

// CreateInvitation creates a time-limited invitation and returns its one-time link token.
// @Summary Invite a user to a classroom
// @Description The optional email restricts acceptance to an account with that email. The returned token can be shared as an invitation link.
// @Tags Classrooms
// @Accept json
// @Produce json
// @Param id path int true "Classroom ID"
// @Param invitation body CreateInvitationRequest true "Optional invited account ID or email"
// @Success 201 {object} InvitationResponse
// @Failure 400 {object} apiresp.ErrorResponse "Invalid request or email"
// @Failure 401 {object} apiresp.ErrorResponse "Unauthenticated"
// @Failure 403 {object} apiresp.ErrorResponse "Only classroom managers can invite users"
// @Security BearerAuth
// @Router /classrooms/{id}/invitations [post]
func (h *Handler) CreateInvitation(w http.ResponseWriter, r *http.Request) {
	var request CreateInvitationRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON body")
		return
	}
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	response, err := h.service.CreateInvitation(userID, role, classroomID, request.UserID, request.Email)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusCreated)
}

// ListInvitations lists classroom invitations and their current status.
// @Summary List classroom invitations
// @Tags Classrooms
// @Produce json
// @Param id path int true "Classroom ID"
// @Success 200 {array} InvitationResponse
// @Failure 401 {object} apiresp.ErrorResponse "Unauthenticated"
// @Failure 403 {object} apiresp.ErrorResponse "Only classroom managers can list invitations"
// @Security BearerAuth
// @Router /classrooms/{id}/invitations [get]
func (h *Handler) ListInvitations(w http.ResponseWriter, r *http.Request) {
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	response, err := h.service.ListInvitations(userID, role, classroomID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusOK)
}

// GetInvitationPreview returns the classroom details for a valid invitation link.
// @Summary Preview a classroom invitation
// @Tags Classrooms
// @Produce json
// @Param token path string true "Invitation link token"
// @Success 200 {object} InvitationPreviewResponse
// @Failure 404 {object} apiresp.ErrorResponse "Invitation not found"
// @Failure 410 {object} apiresp.ErrorResponse "Invitation expired or revoked"
// @Router /classroom-invitations/{token} [get]
func (h *Handler) GetInvitationPreview(w http.ResponseWriter, r *http.Request) {
	token := mux.Vars(r)["token"]
	response, err := h.service.GetInvitationByToken(token)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusOK)
}

// AcceptInvitation accepts an invitation for the authenticated account.
// @Summary Accept a classroom invitation
// @Tags Classrooms
// @Produce json
// @Param token path string true "Invitation token (numeric legacy invitation IDs remain supported)"
// @Success 200 {object} ParticipantResponse
// @Failure 403 {object} apiresp.ErrorResponse "Invitation belongs to another user"
// @Failure 410 {object} apiresp.ErrorResponse "Invitation is expired or revoked"
// @Security BearerAuth
// @Router /classroom-invitations/{token}/accept [post]
func (h *Handler) AcceptInvitation(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := authContext(w, r)
	if !ok {
		return
	}
	invitationPathValue := mux.Vars(r)["token"]
	invitationID, parseErr := strconv.ParseUint(invitationPathValue, 10, 32)
	var response ParticipantResponse
	var err error
	if parseErr == nil && invitationID > 0 {
		response, err = h.service.AcceptInvitation(userID, uint(invitationID))
	} else {
		response, err = h.service.AcceptInvitationByToken(userID, invitationPathValue)
	}
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusOK)
}

// RevokeInvitation revokes a pending classroom invitation.
// @Summary Revoke a classroom invitation
// @Tags Classrooms
// @Param id path int true "Classroom ID"
// @Param invitationID path int true "Invitation ID"
// @Success 204 "Invitation revoked"
// @Failure 403 {object} apiresp.ErrorResponse "Only classroom managers can revoke invitations"
// @Failure 404 {object} apiresp.ErrorResponse "Pending invitation not found"
// @Security BearerAuth
// @Router /classrooms/{id}/invitations/{invitationID} [delete]
func (h *Handler) RevokeInvitation(w http.ResponseWriter, r *http.Request) {
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	invitationID, ok := pathID(w, r, "invitationID")
	if !ok {
		return
	}
	if err := h.service.RevokeInvitation(userID, role, classroomID, invitationID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AddCollaborator grants a user classroom management access.
// @Summary Add a classroom collaborator
// @Tags Classrooms
// @Accept json
// @Produce json
// @Param id path int true "Classroom ID"
// @Param collaborator body AddCollaboratorRequest true "User to add as collaborator"
// @Success 201 {object} CollaboratorResponse
// @Failure 403 {object} apiresp.ErrorResponse "Only the classroom owner or an admin can manage collaborators"
// @Failure 409 {object} apiresp.ErrorResponse "User is already a collaborator"
// @Security BearerAuth
// @Router /classrooms/{id}/collaborators [post]
func (h *Handler) AddCollaborator(w http.ResponseWriter, r *http.Request) {
	var request AddCollaboratorRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON body")
		return
	}
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	response, err := h.service.AddCollaborator(userID, role, classroomID, request.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusCreated)
}

// ListCollaborators lists active collaborators in a classroom.
// @Summary List classroom collaborators
// @Tags Classrooms
// @Produce json
// @Param id path int true "Classroom ID"
// @Success 200 {array} CollaboratorResponse
// @Failure 403 {object} apiresp.ErrorResponse "Only classroom managers can list collaborators"
// @Security BearerAuth
// @Router /classrooms/{id}/collaborators [get]
func (h *Handler) ListCollaborators(w http.ResponseWriter, r *http.Request) {
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	response, err := h.service.ListCollaborators(userID, role, classroomID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusOK)
}

// RemoveCollaborator revokes a user's classroom management access.
// @Summary Remove a classroom collaborator
// @Tags Classrooms
// @Param id path int true "Classroom ID"
// @Param userID path int true "Collaborator user ID"
// @Success 204 "Collaborator removed"
// @Failure 403 {object} apiresp.ErrorResponse "Only the classroom owner or an admin can manage collaborators"
// @Failure 404 {object} apiresp.ErrorResponse "Collaborator not found"
// @Security BearerAuth
// @Router /classrooms/{id}/collaborators/{userID} [delete]
func (h *Handler) RemoveCollaborator(w http.ResponseWriter, r *http.Request) {
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	collaboratorID, ok := pathID(w, r, "userID")
	if !ok {
		return
	}
	if err := h.service.RemoveCollaborator(userID, role, classroomID, collaboratorID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// CreateActivity creates an activity from a question set and saves an immutable snapshot.
// @Summary Create a classroom activity
// @Tags Classrooms
// @Accept json
// @Produce json
// @Param id path int true "Classroom ID"
// @Param activity body CreateActivityRequest true "Activity title, question set, and optional deadline_at"
// @Success 201 {object} ActivityResponse
// @Failure 400 {object} apiresp.ErrorResponse "Invalid JSON body, classroom ID, title, or question set ID"
// @Failure 401 {object} apiresp.ErrorResponse "Unauthenticated"
// @Failure 403 {object} apiresp.ErrorResponse "Only classroom managers can create activities; classroom or question set is inactive or inaccessible"
// @Failure 404 {object} apiresp.ErrorResponse "Classroom or usable question set not found"
// @Failure 500 {object} apiresp.ErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /classrooms/{id}/activities [post]
func (h *Handler) CreateActivity(w http.ResponseWriter, r *http.Request) {
	var request CreateActivityRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON body")
		return
	}
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	response, err := h.service.CreateActivity(userID, role, classroomID, request.QuestionSetID, request.Title, request.DeadlineAt)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusCreated)
}

// UpdateActivityStatus closes or reopens an activity.
// @Summary Update classroom activity status
// @Tags Classrooms
// @Accept json
// @Param id path int true "Classroom ID"
// @Param activityID path int true "Activity ID"
// @Param status body UpdateActivityStatusRequest true "Activity status (active or inactive)"
// @Success 204 "Activity status updated"
// @Failure 403 {object} apiresp.ErrorResponse "Only classroom managers can update activity status"
// @Failure 404 {object} apiresp.ErrorResponse "Activity not found in classroom"
// @Security BearerAuth
// @Router /classrooms/{id}/activities/{activityID}/status [put]
func (h *Handler) UpdateActivityStatus(w http.ResponseWriter, r *http.Request) {
	var request UpdateActivityStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON body")
		return
	}
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	activityID, ok := pathID(w, r, "activityID")
	if !ok {
		return
	}
	if err := h.service.UpdateActivityStatus(userID, role, classroomID, activityID, request.Status); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListActivities lists classroom activities with their snapshotted questions and options.
// @Summary List classroom activities
// @Tags Classrooms
// @Produce json
// @Param id path int true "Classroom ID"
// @Success 200 {array} ActivityDetailResponse
// @Failure 400 {object} apiresp.ErrorResponse "Invalid classroom ID"
// @Failure 401 {object} apiresp.ErrorResponse "Unauthenticated"
// @Failure 500 {object} apiresp.ErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /classrooms/{id}/activities [get]
func (h *Handler) ListActivities(w http.ResponseWriter, r *http.Request) {
	userID, role, ok := authContext(w, r)
	if !ok {
		return
	}
	classroomID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	response, err := h.service.ListActivities(userID, role, classroomID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, response, http.StatusOK)
}

func authContext(w http.ResponseWriter, r *http.Request) (uint, string, bool) {
	userID, ok := appcontext.GetUserID(r.Context())
	if !ok {
		apiresp.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "User ID not found in context")
		return 0, "", false
	}
	role, _ := appcontext.GetRole(r.Context())
	return userID, role, true
}

func pathID(w http.ResponseWriter, r *http.Request, name string) (uint, bool) {
	value, err := strconv.ParseUint(mux.Vars(r)[name], 10, 32)
	if err != nil || value == 0 {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid ID")
		return 0, false
	}
	return uint(value), true
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidRequest):
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	case errors.Is(err, ErrInvalidStatus):
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	case errors.Is(err, ErrForbidden):
		apiresp.WriteError(w, http.StatusForbidden, "FORBIDDEN", err.Error())
	case errors.Is(err, ErrInvitationEmailMismatch):
		apiresp.WriteError(w, http.StatusForbidden, "INVITATION_EMAIL_MISMATCH", err.Error())
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrInvalidQuestionSet), errors.Is(err, ErrQuestionSetEmpty):
		apiresp.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, ErrQuestionSetForbidden):
		apiresp.WriteError(w, http.StatusForbidden, "FORBIDDEN", err.Error())
	case errors.Is(err, ErrInvitationExpired), errors.Is(err, ErrInvitationRevoked):
		apiresp.WriteError(w, http.StatusGone, "GONE", err.Error())
	case errors.Is(err, ErrInvitationAccepted), errors.Is(err, ErrDuplicateParticipant):
		apiresp.WriteError(w, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, ErrInvitationNotFound):
		apiresp.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, ErrDuplicateCollaborator):
		apiresp.WriteError(w, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, ErrInactiveClassroom), errors.Is(err, ErrInactiveActivity), errors.Is(err, ErrNotActiveParticipant):
		apiresp.WriteError(w, http.StatusForbidden, "FORBIDDEN", err.Error())
	default:
		apiresp.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Request failed")
	}
}

func writeJSON(w http.ResponseWriter, payload any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
	}
}
