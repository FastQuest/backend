package classroom

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type gormRepository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

func (r *gormRepository) CreateClassroom(classroom *Classroom) error {
	return r.db.Create(classroom).Error
}

func (r *gormRepository) ListClassroomsForUser(userID uint) ([]Classroom, error) {
	var classrooms []Classroom
	err := r.db.Model(&Classroom{}).
		Joins("LEFT JOIN classroom_participant cp ON cp.classroom_id = classroom.id AND cp.user_id = ? AND cp.status = ?", userID, StatusActive).
		Joins("LEFT JOIN classroom_collaborator cc ON cc.classroom_id = classroom.id AND cc.user_id = ? AND cc.status = ?", userID, StatusActive).
		Where("classroom.creator_id = ? OR cp.id IS NOT NULL OR cc.id IS NOT NULL", userID).
		Distinct("classroom.*").
		Order("classroom.created_at DESC").
		Find(&classrooms).Error
	return classrooms, err
}

func (r *gormRepository) UpdateClassroomStatus(classroomID uint, status string) error {
	result := r.db.Model(&Classroom{}).Where("id = ?", classroomID).Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormRepository) AddParticipant(classroomID, userID uint) (*Participant, error) {
	var participant Participant
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var classroom Classroom
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&classroom, classroomID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if classroom.Status != StatusActive {
			return ErrInactiveClassroom
		}
		err := tx.Where("classroom_id = ? AND user_id = ?", classroomID, userID).First(&participant).Error
		if err == nil {
			if participant.Status == StatusActive {
				return ErrDuplicateParticipant
			}
			participant.Status = StatusActive
			return tx.Save(&participant).Error
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		participant = Participant{ClassroomID: classroomID, UserID: userID, Status: StatusActive}
		return tx.Create(&participant).Error
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicateParticipant
		}
		return nil, err
	}
	return &participant, nil
}

func (r *gormRepository) RemoveParticipant(classroomID, userID uint) error {
	result := r.db.Model(&Participant{}).
		Where("classroom_id = ? AND user_id = ? AND status = ?", classroomID, userID, StatusActive).
		Update("status", StatusInactive)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormRepository) ListParticipants(classroomID uint) ([]Participant, error) {
	var participants []Participant
	err := r.db.Where("classroom_id = ?", classroomID).Order("created_at ASC").Find(&participants).Error
	return participants, err
}

func (r *gormRepository) ListParticipantsWithDetails(classroomID uint) ([]ParticipantWithDetails, error) {
	var participants []ParticipantWithDetails
	err := r.db.Table("classroom_participant").
		Select("classroom_participant.user_id, classroom_participant.status, classroom_participant.created_at, users.name, users.email").
		Joins("JOIN users ON users.id = classroom_participant.user_id").
		Where("classroom_participant.classroom_id = ?", classroomID).
		Order("classroom_participant.created_at ASC").
		Scan(&participants).Error
	return participants, err
}

func (r *gormRepository) CreateInvitation(invitation *Invitation) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var classroom Classroom
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&classroom, invitation.ClassroomID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if classroom.Status != StatusActive {
			return ErrInactiveClassroom
		}
		return tx.Create(invitation).Error
	})
}

func (r *gormRepository) ListInvitations(classroomID uint) ([]Invitation, error) {
	var invitations []Invitation
	err := r.db.Where("classroom_id = ?", classroomID).
		Order("created_at DESC").Find(&invitations).Error
	return invitations, err
}

func (r *gormRepository) FindInvitationByTokenHash(tokenHash string) (*Invitation, *Classroom, error) {
	var invitation Invitation
	if err := r.db.Where("token_hash = ?", tokenHash).First(&invitation).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrInvitationNotFound
		}
		return nil, nil, err
	}
	var classroom Classroom
	if err := r.db.First(&classroom, invitation.ClassroomID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrNotFound
		}
		return nil, nil, err
	}
	return &invitation, &classroom, nil
}

func (r *gormRepository) AcceptInvitation(invitationID, userID uint, now time.Time) (*Participant, error) {
	return r.acceptInvitation(invitationID, "", userID, now)
}

func (r *gormRepository) AcceptInvitationByTokenHash(tokenHash string, userID uint, now time.Time) (*Participant, error) {
	return r.acceptInvitation(0, tokenHash, userID, now)
}

func (r *gormRepository) acceptInvitation(invitationID uint, tokenHash string, userID uint, now time.Time) (*Participant, error) {
	var participant Participant
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var invitation Invitation
		query := tx.Clauses(clause.Locking{Strength: "UPDATE"})
		if tokenHash != "" {
			query = query.Where("token_hash = ?", tokenHash)
		} else {
			query = query.Where("id = ?", invitationID)
		}
		if err := query.First(&invitation).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvitationNotFound
			}
			return err
		}
		if invitation.RevokedAt != nil {
			return ErrInvitationRevoked
		}
		if invitation.AcceptedAt != nil {
			return ErrInvitationAccepted
		}
		if !invitation.ExpiresAt.After(now) {
			return ErrInvitationExpired
		}
		if invitation.UserID != nil && *invitation.UserID != userID {
			return ErrForbidden
		}
		if invitation.Email != nil {
			var accountEmail string
			result := tx.Table("users").Select("email").Where("id = ?", userID).Scan(&accountEmail)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 || !strings.EqualFold(strings.TrimSpace(accountEmail), strings.TrimSpace(*invitation.Email)) {
				return ErrInvitationEmailMismatch
			}
		}
		var classroom Classroom
		if err := tx.First(&classroom, invitation.ClassroomID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if classroom.Status != StatusActive {
			return ErrInactiveClassroom
		}
		err := tx.Where("classroom_id = ? AND user_id = ?", invitation.ClassroomID, userID).
			First(&participant).Error
		if err == nil {
			if participant.Status == StatusActive {
				return ErrDuplicateParticipant
			}
			participant.Status = StatusActive
			if err := tx.Save(&participant).Error; err != nil {
				return err
			}
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			participant = Participant{ClassroomID: invitation.ClassroomID, UserID: userID, Status: StatusActive}
			if err := tx.Create(&participant).Error; err != nil {
				if isUniqueViolation(err) {
					return ErrDuplicateParticipant
				}
				return err
			}
		} else {
			return err
		}
		invitation.AcceptedAt = &now
		return tx.Save(&invitation).Error
	})
	if err != nil {
		return nil, err
	}
	return &participant, nil
}

func (r *gormRepository) RevokeInvitation(classroomID, invitationID uint, now time.Time) error {
	result := r.db.Model(&Invitation{}).
		Where("classroom_id = ? AND id = ? AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > ?",
			classroomID, invitationID, now).
		Update("revoked_at", now)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrInvitationNotFound
	}
	return nil
}

func (r *gormRepository) AddCollaborator(classroomID, userID uint) (*Collaborator, error) {
	var collaborator Collaborator
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var classroom Classroom
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&classroom, classroomID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if classroom.Status != StatusActive {
			return ErrInactiveClassroom
		}

		err := tx.Where("classroom_id = ? AND user_id = ?", classroomID, userID).First(&collaborator).Error
		if err == nil {
			if collaborator.Status == StatusActive {
				return ErrDuplicateCollaborator
			}
			collaborator.Status = StatusActive
			return tx.Save(&collaborator).Error
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		collaborator = Collaborator{ClassroomID: classroomID, UserID: userID, Status: StatusActive}
		return tx.Create(&collaborator).Error
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicateCollaborator
		}
		return nil, err
	}
	return &collaborator, nil
}

func (r *gormRepository) ListCollaborators(classroomID uint) ([]Collaborator, error) {
	var collaborators []Collaborator
	err := r.db.Where("classroom_id = ? AND status = ?", classroomID, StatusActive).
		Order("created_at ASC").Find(&collaborators).Error
	return collaborators, err
}

func (r *gormRepository) RemoveCollaborator(classroomID, userID uint) error {
	result := r.db.Model(&Collaborator{}).
		Where("classroom_id = ? AND user_id = ? AND status = ?", classroomID, userID, StatusActive).
		Update("status", StatusInactive)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormRepository) IsCollaborator(classroomID, userID uint) (bool, error) {
	var count int64
	err := r.db.Model(&Collaborator{}).
		Where("classroom_id = ? AND user_id = ? AND status = ?", classroomID, userID, StatusActive).
		Count(&count).Error
	return count > 0, err
}

func (r *gormRepository) CreateActivity(classroomID, questionSetID, createdBy uint, title string, deadlineAt *time.Time, allowPrivateQuestionSet bool) (*Activity, error) {
	var activity Activity
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var classroom Classroom
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&classroom, classroomID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if classroom.Status != StatusActive {
			return ErrInactiveClassroom
		}
		var questionSet struct {
			ID        uint
			UserID    uint
			IsPrivate bool
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("question_set").Select("id, user_id, is_private").First(&questionSet, questionSetID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvalidQuestionSet
			}
			return err
		}
		if questionSet.IsPrivate && questionSet.UserID != createdBy && !allowPrivateQuestionSet {
			return ErrQuestionSetForbidden
		}

		type sourceQuestion struct {
			QuestionID uint
			Statement  string
		}
		var questions []sourceQuestion
		if err := tx.Table("question_set_question qsq").
			Select("q.id AS question_id, q.statement").
			Joins("JOIN question q ON q.id = qsq.question_id").
			Where("qsq.question_set_id = ?", questionSetID).
			Order("qsq.position ASC, q.id ASC").
			Scan(&questions).Error; err != nil {
			return err
		}
		if len(questions) == 0 {
			return ErrQuestionSetEmpty
		}

		var versionNumber int
		if err := tx.Model(&QuestionSetVersion{}).
			Where("question_set_id = ?", questionSetID).
			Select("COALESCE(MAX(version_number), 0)").
			Scan(&versionNumber).Error; err != nil {
			return err
		}
		version := QuestionSetVersion{QuestionSetID: questionSetID, VersionNumber: versionNumber + 1, CreatedBy: createdBy}
		if err := tx.Create(&version).Error; err != nil {
			return err
		}

		seenQuestionIDs := make(map[uint]struct{}, len(questions))
		for i, source := range questions {
			if _, duplicate := seenQuestionIDs[source.QuestionID]; duplicate {
				return ErrInvalidQuestionSet
			}
			seenQuestionIDs[source.QuestionID] = struct{}{}
			versionQuestion := VersionQuestion{
				VersionID: version.ID, SourceQuestionID: source.QuestionID,
				Position: i + 1, Statement: source.Statement,
			}
			if err := tx.Create(&versionQuestion).Error; err != nil {
				return err
			}
			type sourceOption struct {
				ID        uint
				Text      string
				IsCorrect bool
			}
			var options []sourceOption
			if err := tx.Table("question_option").
				Select("id, text, is_correct").
				Where("id_question = ?", source.QuestionID).
				Order("id ASC").Scan(&options).Error; err != nil {
				return err
			}
			if len(options) == 0 {
				return ErrInvalidQuestionSet
			}
			for i, option := range options {
				versionOption := VersionOption{
					VersionQuestionID: versionQuestion.ID, SourceOptionID: option.ID,
					Position: i + 1, Text: option.Text, IsCorrect: option.IsCorrect,
				}
				if err := tx.Create(&versionOption).Error; err != nil {
					return err
				}
			}
		}

		activity = Activity{
			ClassroomID: classroomID, VersionID: version.ID,
			Title: title, Status: StatusActive, DeadlineAt: deadlineAt,
		}
		if err := tx.Create(&activity).Error; err != nil {
			return err
		}
		activity.Version.QuestionSetID = questionSetID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &activity, nil
}

func (r *gormRepository) GetSubmissionContext(activityID, userID uint) (*SubmissionContext, error) {
	var activity Activity
	err := r.db.Joins("JOIN classroom ON classroom.id = classroom_activity.classroom_id").
		Where("classroom_activity.id = ?", activityID).
		First(&activity).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if activity.Status != StatusActive {
		return nil, ErrInactiveActivity
	}
	var classroom Classroom
	if err := r.db.Select("status").First(&classroom, activity.ClassroomID).Error; err != nil {
		return nil, err
	}
	if classroom.Status != StatusActive {
		return nil, ErrInactiveClassroom
	}
	var participantCount int64
	if err := r.db.Model(&Participant{}).
		Where("classroom_id = ? AND user_id = ? AND status = ?", activity.ClassroomID, userID, StatusActive).
		Count(&participantCount).Error; err != nil {
		return nil, err
	}
	if participantCount == 0 {
		return nil, ErrNotActiveParticipant
	}
	if err := r.db.Preload("Version.Questions.Options").First(&activity, activityID).Error; err != nil {
		return nil, err
	}

	context := &SubmissionContext{
		ActivityID: activity.ID, QuestionSetID: activity.Version.QuestionSetID,
		Questions: make([]SnapshotQuestion, len(activity.Version.Questions)),
	}
	for i, question := range activity.Version.Questions {
		options := make(map[uint]bool, len(question.Options))
		for _, option := range question.Options {
			options[option.SourceOptionID] = option.IsCorrect
		}
		context.Questions[i] = SnapshotQuestion{ID: question.SourceQuestionID, Options: options}
	}
	return context, nil
}

func (r *gormRepository) GetActivityClassroomID(activityID uint) (uint, error) {
	var activity Activity
	err := r.db.Select("classroom_id").First(&activity, activityID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	return activity.ClassroomID, nil
}

func (r *gormRepository) UpdateActivityStatus(classroomID, activityID uint, status string) error {
	result := r.db.Model(&Activity{}).
		Where("classroom_id = ? AND id = ?", classroomID, activityID).
		Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormRepository) ListActivitiesForUser(classroomID, userID uint, allowAdmin bool) ([]Activity, error) {
	var activities []Activity
	err := r.db.Model(&Activity{}).
		Joins("JOIN classroom ON classroom.id = classroom_activity.classroom_id").
		Joins("LEFT JOIN classroom_participant cp ON cp.classroom_id = classroom.id AND cp.user_id = ? AND cp.status = ?", userID, StatusActive).
		Joins("LEFT JOIN classroom_collaborator cc ON cc.classroom_id = classroom.id AND cc.user_id = ? AND cc.status = ?", userID, StatusActive).
		Where("classroom_activity.classroom_id = ?", classroomID).
		Where("classroom.status = ? AND (classroom.creator_id = ? OR cp.id IS NOT NULL OR cc.id IS NOT NULL OR ?)", StatusActive, userID, allowAdmin).
		Distinct("classroom_activity.*").
		Preload("Version").
		Preload("Version.Questions", func(db *gorm.DB) *gorm.DB { return db.Order("position ASC") }).
		Preload("Version.Questions.Options", func(db *gorm.DB) *gorm.DB { return db.Order("position ASC") }).
		Order("classroom_activity.created_at DESC").
		Find(&activities).Error
	return activities, err
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(message, "unique constraint") || strings.Contains(message, "duplicate key")
}
