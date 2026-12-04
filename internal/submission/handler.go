package submission

import (
	"encoding/json"
	"errors"
	"flashquest/internal/appcontext"
	"flashquest/internal/classroom"
	"flashquest/pkg/apiresp"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// CreateSubmission godoc
// @Summary Create a new submission
// @Description Creates a submission with answers. Set activity_id to submit against an active classroom activity.
// @Tags Submissions
// @Accept json
// @Produce json
// @Param submission body CreateSubmissionRequest true "Submission with user answers"
// @Success 200 {object} Response "Successfully created submission"
// @Failure 400 {string} string "Invalid JSON body or request format"
// @Failure 409 {object} apiresp.ErrorResponse "The user already submitted to this activity"
// @Failure 404 {string} string "Question set not found"
// @Failure 500 {string} string "Internal server error"
// @Security BearerAuth
// @Router /submissions [post]
func (h *Handler) CreateSubmission(w http.ResponseWriter, r *http.Request) {
	var req CreateSubmissionRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	userID, ok := appcontext.GetUserID(r.Context())
	if !ok {
		apiresp.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "User ID not found in context")
		return
	}
	req.UserID = userID

	submission, err := h.service.CreateSubmissionPayload(req)
	if err != nil {
		if errors.Is(err, ErrQuestionSetNotFound) {
			http.Error(w, "Question set not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, ErrActivityForbidden) {
			apiresp.WriteError(w, http.StatusForbidden, "FORBIDDEN", err.Error())
			return
		}
		if errors.Is(err, ErrActivityNotFound) {
			apiresp.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		if errors.Is(err, ErrInvalidActivitySubmission) {
			apiresp.WriteError(w, http.StatusBadRequest, "INVALID_ACTIVITY_SUBMISSION", err.Error())
			return
		}
		if errors.Is(err, ErrInvalidSubmission) {
			apiresp.WriteError(w, http.StatusBadRequest, "INVALID_SUBMISSION", err.Error())
			return
		}
		if errors.Is(err, ErrDuplicateActivitySubmission) {
			apiresp.WriteError(w, http.StatusConflict, "CONFLICT", err.Error())
			return
		}
		http.Error(w, fmt.Sprintf("Error creating submission: %v", err), http.StatusInternalServerError)
		return
	}

	writeJSON(w, submission, http.StatusOK)
}

// GetUserSubmissions godoc
// @Summary Get user submissions
// @Description Get all submissions from authenticated user, optionally filtered by question set
// @Tags Submissions
// @Accept json
// @Produce json
// @Param question_set_id query integer false "Filter by question set ID"
// @Param page query integer false "Page number (default: 1)"
// @Param perPage query integer false "Items per page (default: 10, max: 100)"
// @Success 200 {object} ListResponse "Successfully retrieved submissions"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal server error"
// @Security BearerAuth
// @Router /submissions [get]
func (h *Handler) GetUserSubmissions(w http.ResponseWriter, r *http.Request) {
	userID, ok := appcontext.GetUserID(r.Context())
	if !ok {
		apiresp.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "User ID not found in context")
		return
	}

	// Parse query parameters
	queryParams := r.URL.Query()

	var questionSetID *uint
	if qsID := queryParams.Get("question_set_id"); qsID != "" {
		id, err := strconv.ParseUint(qsID, 10, 32)
		if err != nil {
			http.Error(w, "Invalid question_set_id", http.StatusBadRequest)
			return
		}
		qsIDUint := uint(id)
		questionSetID = &qsIDUint
	}

	// Pagination
	page := 1
	pageSize := 10
	if p := queryParams.Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if ps := queryParams.Get("perPage"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 && parsed <= 100 {
			pageSize = parsed
		}
	}

	submissions, total, err := h.service.GetSubmissionsByUserID(userID, questionSetID, page, pageSize)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error fetching submissions: %v", err), http.StatusInternalServerError)
		return
	}

	response := ListResponse{
		Data: submissions,
		Pagination: PaginationResponse{
			Total:       total,
			PerPage:     pageSize,
			CurrentPage: page,
			LastPage:    int(math.Ceil(float64(total) / float64(pageSize))),
		},
	}

	writeJSON(w, response, http.StatusOK)
}

// GetSubmission godoc
// @Summary Get a specific submission
// @Description Get a specific submission with optional includes for user and answers
// @Tags Submissions
// @Accept json
// @Produce json
// @Param id path integer true "Submission ID"
// @Param include query string false "Comma-separated includes (user, answers)"
// @Success 200 {object} Response "Successfully retrieved submission"
// @Failure 401 {string} string "Unauthorized"
// @Failure 403 {object} apiresp.ErrorResponse "Submission is not owned by the user or accessible through a classroom"
// @Failure 404 {string} string "Submission not found"
// @Failure 500 {string} string "Internal server error"
// @Security BearerAuth
// @Router /submissions/{id} [get]
func (h *Handler) GetSubmission(w http.ResponseWriter, r *http.Request) {
	userID, ok := appcontext.GetUserID(r.Context())
	if !ok {
		apiresp.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "User ID not found in context")
		return
	}

	submissionID := mux.Vars(r)["id"]
	if submissionID == "" {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "ID parameter is required")
		return
	}

	id, err := strconv.ParseUint(submissionID, 10, 32)
	if err != nil {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid submission ID")
		return
	}

	includes := r.URL.Query().Get("include")

	role, _ := appcontext.GetRole(r.Context())
	submission, err := h.service.GetSubmissionByID(userID, role, uint(id), includes)
	if err != nil {
		if errors.Is(err, ErrSubmissionForbidden) {
			apiresp.WriteError(w, http.StatusForbidden, "FORBIDDEN", "Unauthorized")
			return
		}
		apiresp.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Submission not found")
		return
	}

	writeJSON(w, submission, http.StatusOK)
}

// GetClassroomSubmissions returns activity submissions to a classroom manager.
// @Summary List classroom submissions
// @Tags Submissions
// @Produce json
// @Param id path integer true "Classroom ID"
// @Param activity_id query integer false "Filter by activity ID"
// @Param page query integer false "Page number (default: 1)"
// @Param perPage query integer false "Items per page (default: 10, max: 100)"
// @Success 200 {object} ListResponse
// @Failure 403 {object} apiresp.ErrorResponse "Only the classroom owner, collaborator, or an admin can view results"
// @Security BearerAuth
// @Router /classrooms/{id}/submissions [get]
func (h *Handler) GetClassroomSubmissions(w http.ResponseWriter, r *http.Request) {
	userID, ok := appcontext.GetUserID(r.Context())
	if !ok {
		apiresp.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "User ID not found in context")
		return
	}
	role, _ := appcontext.GetRole(r.Context())

	classroomID, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 32)
	if err != nil || classroomID == 0 {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid classroom ID")
		return
	}

	queryParams := r.URL.Query()
	var activityID *uint
	if value := queryParams.Get("activity_id"); value != "" {
		parsed, err := strconv.ParseUint(value, 10, 32)
		if err != nil || parsed == 0 {
			apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid activity_id")
			return
		}
		parsedID := uint(parsed)
		activityID = &parsedID
	}

	page := 1
	pageSize := 10
	if value := queryParams.Get("page"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if value := queryParams.Get("perPage"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 && parsed <= 100 {
			pageSize = parsed
		}
	}

	submissions, total, err := h.service.GetClassroomSubmissions(userID, role, uint(classroomID), activityID, page, pageSize)
	if err != nil {
		switch {
		case errors.Is(err, classroom.ErrForbidden):
			apiresp.WriteError(w, http.StatusForbidden, "FORBIDDEN", "Only classroom managers can view results")
		case errors.Is(err, classroom.ErrNotFound):
			apiresp.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Classroom not found")
		default:
			apiresp.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Request failed")
		}
		return
	}

	writeJSON(w, ListResponse{
		Data: submissions,
		Pagination: PaginationResponse{
			Total:       total,
			PerPage:     pageSize,
			CurrentPage: page,
			LastPage:    int(math.Ceil(float64(total) / float64(pageSize))),
		},
	}, http.StatusOK)
}

// GetActivityResults returns submitted and pending participant results for an activity.
// @Summary List classroom activity results
// @Description Labels submissions as on_time, late, or no_deadline; active participants without a submission are pending.
// @Tags Submissions
// @Produce json
// @Param id path integer true "Classroom ID"
// @Param activityID path integer true "Activity ID"
// @Success 200 {object} ActivityResultsResponse
// @Failure 400 {object} apiresp.ErrorResponse "Invalid classroom or activity ID"
// @Failure 401 {object} apiresp.ErrorResponse "Unauthenticated"
// @Failure 403 {object} apiresp.ErrorResponse "Only classroom managers can view results"
// @Failure 404 {object} apiresp.ErrorResponse "Activity not found in classroom"
// @Failure 500 {object} apiresp.ErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /classrooms/{id}/activities/{activityID}/results [get]
func (h *Handler) GetActivityResults(w http.ResponseWriter, r *http.Request) {
	userID, ok := appcontext.GetUserID(r.Context())
	if !ok {
		apiresp.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "User ID not found in context")
		return
	}
	role, _ := appcontext.GetRole(r.Context())
	classroomID, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 32)
	if err != nil || classroomID == 0 {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid classroom ID")
		return
	}
	activityID, err := strconv.ParseUint(mux.Vars(r)["activityID"], 10, 32)
	if err != nil || activityID == 0 {
		apiresp.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid activity ID")
		return
	}
	response, err := h.service.GetActivityResults(userID, role, uint(classroomID), uint(activityID))
	if err != nil {
		switch {
		case errors.Is(err, classroom.ErrForbidden):
			apiresp.WriteError(w, http.StatusForbidden, "FORBIDDEN", "Only classroom managers can view results")
		case errors.Is(err, ErrActivityNotFound):
			apiresp.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Activity not found in classroom")
		default:
			apiresp.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Request failed")
		}
		return
	}
	writeJSON(w, response, http.StatusOK)
}

func writeJSON(w http.ResponseWriter, payload any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
	}
}
