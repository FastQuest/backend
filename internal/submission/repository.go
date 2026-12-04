package submission

import (
	"errors"
	"sort"
	"strings"
	"time"

	"flashquest/internal/answer"
	"flashquest/internal/classroom"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) CreateSubmission(submission *Submission) (*Submission, error) {
	return r.CreateSubmissionWithAnswers(submission, nil)
}

func (r *gormRepository) CreateSubmissionWithAnswers(submission *Submission, answers []answer.Answer) (*Submission, error) {
	if r.db == nil {
		return nil, errors.New("database connection not established")
	}
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if submission.ActivityID != nil {
			var activity struct {
				ID uint
			}
			if err := tx.Table("classroom_activity").
				Clauses(clause.Locking{Strength: "UPDATE"}).
				Select("id").
				First(&activity, *submission.ActivityID).Error; err != nil {
				return err
			}
			var existing int64
			if err := tx.Model(&Submission{}).
				Where("user_id = ? AND activity_id = ?", submission.UserID, *submission.ActivityID).
				Count(&existing).Error; err != nil {
				return err
			}
			if existing > 0 {
				return ErrDuplicateActivitySubmission
			}
			submission.ActivitySubmissionLocked = true
		}
		if err := tx.Create(submission).Error; err != nil {
			return err
		}
		for i := range answers {
			answers[i].SubmissionID = submission.ID
		}
		if len(answers) > 0 {
			if err := tx.Create(&answers).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrDuplicateActivitySubmission) ||
			(submission.ActivitySubmissionLocked && isUniqueViolation(err)) {
			return nil, ErrDuplicateActivitySubmission
		}
		return nil, err
	}
	return submission, nil
}

func (r *gormRepository) GetSubmissionsByUserID(userID uint, questionSetID *uint, page, pageSize int) ([]Submission, int64, error) {
	if r.db == nil {
		return nil, 0, errors.New("database connection not established")
	}

	var submissions []Submission
	var total int64
	query := r.db.Where("user_id = ?", userID)
	if questionSetID != nil {
		query = query.Where("question_set_id = ?", *questionSetID)
	}
	if err := query.Model(&Submission{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&submissions).Error; err != nil {
		return nil, 0, err
	}
	return submissions, total, nil
}

func (r *gormRepository) GetSubmissionsByClassroomID(classroomID uint, activityID *uint, page, pageSize int) ([]Submission, int64, error) {
	if r.db == nil {
		return nil, 0, errors.New("database connection not established")
	}

	query := r.db.Model(&Submission{}).
		Joins("JOIN classroom_activity ON classroom_activity.id = submission.activity_id").
		Where("classroom_activity.classroom_id = ?", classroomID)
	if activityID != nil {
		query = query.Where("submission.activity_id = ?", *activityID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var submissions []Submission
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("submission.created_at DESC").Find(&submissions).Error; err != nil {
		return nil, 0, err
	}
	return submissions, total, nil
}

func (r *gormRepository) GetActivityResults(classroomID, activityID uint) (*ActivityResults, error) {
	if r.db == nil {
		return nil, errors.New("database connection not established")
	}
	var activity struct {
		ID         uint
		DeadlineAt *time.Time
	}
	if err := r.db.Table("classroom_activity").
		Select("id, deadline_at").
		Where("id = ? AND classroom_id = ?", activityID, classroomID).
		First(&activity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrActivityNotFound
		}
		return nil, err
	}

	type submissionRow struct {
		ID           uint
		UserID       uint
		Name         string
		Email        string
		CorrectCount int
		AnswersCount int
		SubmittedAt  time.Time
	}
	var submissions []submissionRow
	if err := r.db.Table("submission").
		Select("submission.id, submission.user_id, users.name, users.email, submission.correct_count, submission.answers_count, submission.created_at AS submitted_at").
		Joins("JOIN users ON users.id = submission.user_id").
		Where("submission.activity_id = ? AND submission.deleted_at IS NULL", activityID).
		Order("submission.created_at ASC, submission.id ASC").
		Scan(&submissions).Error; err != nil {
		return nil, err
	}

	participantsByUserID := make(map[uint]*ActivityParticipantResult, len(submissions))
	for _, submission := range submissions {
		result, exists := participantsByUserID[submission.UserID]
		if !exists {
			result = &ActivityParticipantResult{
				UserID: submission.UserID, Name: submission.Name, Email: submission.Email,
				Submissions: make([]ActivitySubmissionResult, 0, 1),
			}
			participantsByUserID[submission.UserID] = result
		}
		result.Submissions = append(result.Submissions, ActivitySubmissionResult{
			ID: submission.ID, CorrectCount: submission.CorrectCount,
			AnswersCount: submission.AnswersCount, SubmittedAt: submission.SubmittedAt,
		})
	}

	type participantRow struct {
		UserID uint
		Name   string
		Email  string
	}
	var activeParticipants []participantRow
	if err := r.db.Table("classroom_participant").
		Select("classroom_participant.user_id, users.name, users.email").
		Joins("JOIN users ON users.id = classroom_participant.user_id").
		Where("classroom_participant.classroom_id = ? AND classroom_participant.status = ?",
			classroomID, classroom.StatusActive).
		Scan(&activeParticipants).Error; err != nil {
		return nil, err
	}
	for _, participant := range activeParticipants {
		if _, hasSubmission := participantsByUserID[participant.UserID]; hasSubmission {
			continue
		}
		participantsByUserID[participant.UserID] = &ActivityParticipantResult{
			UserID: participant.UserID, Name: participant.Name, Email: participant.Email,
			Submissions: []ActivitySubmissionResult{},
		}
	}

	participants := make([]ActivityParticipantResult, 0, len(participantsByUserID))
	for _, participant := range participantsByUserID {
		participants = append(participants, *participant)
	}
	sort.Slice(participants, func(i, j int) bool {
		if participants[i].Name == participants[j].Name {
			return participants[i].UserID < participants[j].UserID
		}
		return participants[i].Name < participants[j].Name
	})
	return &ActivityResults{
		ActivityID: activity.ID, DeadlineAt: activity.DeadlineAt,
		Participants: participants,
	}, nil
}

func (r *gormRepository) GetSubmissionByID(submissionID uint, includes string) (*Submission, error) {
	if r.db == nil {
		return nil, errors.New("database connection not established")
	}

	var submission Submission
	query := r.db.Where("id = ?", submissionID)
	for _, include := range strings.Split(includes, ",") {
		switch strings.TrimSpace(include) {
		case "user":
			query = query.Preload("User")
		case "answers":
			query = query.Preload("Answers")
		}
	}
	if err := query.First(&submission).Error; err != nil {
		return nil, err
	}
	return &submission, nil
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return errors.Is(err, gorm.ErrDuplicatedKey) ||
		strings.Contains(message, "unique constraint") ||
		strings.Contains(message, "duplicate key")
}
