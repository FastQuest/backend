package classroom

import (
	"errors"
	"time"
)

var (
	ErrNotFound                = errors.New("classroom or activity not found")
	ErrForbidden               = errors.New("forbidden")
	ErrInvalidRequest          = errors.New("invalid request")
	ErrDuplicateParticipant    = errors.New("user is already a participant")
	ErrDuplicateCollaborator   = errors.New("user is already a collaborator")
	ErrInvitationNotFound      = errors.New("invitation not found")
	ErrInvitationExpired       = errors.New("invitation has expired")
	ErrInvitationRevoked       = errors.New("invitation has been revoked")
	ErrInvitationAccepted      = errors.New("invitation has already been accepted")
	ErrInvitationEmailMismatch = errors.New("invitation email does not match authenticated account")
	ErrQuestionSetEmpty        = errors.New("question set has no questions")
	ErrInvalidQuestionSet      = errors.New("question set not found or has no valid questions")
	ErrQuestionSetForbidden    = errors.New("question set is private")
	ErrInactiveClassroom       = errors.New("classroom is not active")
	ErrInactiveActivity        = errors.New("activity is not active")
	ErrNotActiveParticipant    = errors.New("user is not an active participant")
	ErrInvalidStatus           = errors.New("invalid classroom status")
)

type Repository interface {
	CreateClassroom(classroom *Classroom) error
	ListClassroomsForUser(userID uint) ([]Classroom, error)
	UpdateClassroomStatus(classroomID uint, status string) error
	AddParticipant(classroomID, userID uint) (*Participant, error)
	RemoveParticipant(classroomID, userID uint) error
	ListParticipants(classroomID uint) ([]Participant, error)
	ListParticipantsWithDetails(classroomID uint) ([]ParticipantWithDetails, error)
	CreateInvitation(invitation *Invitation) error
	ListInvitations(classroomID uint) ([]Invitation, error)
	FindInvitationByTokenHash(tokenHash string) (*Invitation, *Classroom, error)
	AcceptInvitation(invitationID, userID uint, now time.Time) (*Participant, error)
	AcceptInvitationByTokenHash(tokenHash string, userID uint, now time.Time) (*Participant, error)
	RevokeInvitation(classroomID, invitationID uint, now time.Time) error
	AddCollaborator(classroomID, userID uint) (*Collaborator, error)
	ListCollaborators(classroomID uint) ([]Collaborator, error)
	RemoveCollaborator(classroomID, userID uint) error
	IsCollaborator(classroomID, userID uint) (bool, error)
	CreateActivity(classroomID, questionSetID, createdBy uint, title string, deadlineAt *time.Time, allowPrivateQuestionSet bool) (*Activity, error)
	ListActivitiesForUser(classroomID, userID uint, allowAdmin bool) ([]Activity, error)
	GetSubmissionContext(activityID, userID uint) (*SubmissionContext, error)
	GetActivityClassroomID(activityID uint) (uint, error)
	UpdateActivityStatus(classroomID, activityID uint, status string) error
}

type Service interface {
	CreateClassroom(userID uint, name string) (ClassroomResponse, error)
	ListClassrooms(userID uint) ([]ClassroomResponse, error)
	UpdateClassroomStatus(actorID uint, role string, classroomID uint, status string) error
	AddParticipant(actorID uint, role string, classroomID, userID uint) (ParticipantResponse, error)
	RemoveParticipant(actorID uint, role string, classroomID, userID uint) error
	ListParticipants(actorID uint, role string, classroomID uint, includeName, includeEmail bool) ([]ParticipantResponse, error)
	CreateInvitation(actorID uint, role string, classroomID uint, userID *uint, email string) (InvitationResponse, error)
	ListInvitations(actorID uint, role string, classroomID uint) ([]InvitationResponse, error)
	GetInvitationByToken(token string) (InvitationPreviewResponse, error)
	AcceptInvitation(userID, invitationID uint) (ParticipantResponse, error)
	AcceptInvitationByToken(userID uint, token string) (ParticipantResponse, error)
	RevokeInvitation(actorID uint, role string, classroomID, invitationID uint) error
	AddCollaborator(actorID uint, role string, classroomID, userID uint) (CollaboratorResponse, error)
	ListCollaborators(actorID uint, role string, classroomID uint) ([]CollaboratorResponse, error)
	RemoveCollaborator(actorID uint, role string, classroomID, userID uint) error
	CanManageClassroom(actorID uint, role string, classroomID uint) error
	CanManageActivity(actorID uint, role string, activityID uint) error
	CreateActivity(actorID uint, role string, classroomID, questionSetID uint, title string, deadlineAt *time.Time) (ActivityResponse, error)
	UpdateActivityStatus(actorID uint, role string, classroomID, activityID uint, status string) error
	ListActivities(userID uint, role string, classroomID uint) ([]ActivityDetailResponse, error)
	GetSubmissionContext(activityID, userID uint) (*SubmissionContext, error)
}
