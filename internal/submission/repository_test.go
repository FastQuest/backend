package submission

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"flashquest/internal/answer"
	"flashquest/internal/classroom"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestGormRepositoryPreloadsSubmissionIncludes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}

	if err := db.AutoMigrate(&User{}, &Submission{}, &Answer{}); err != nil {
		t.Fatalf("migrate submission models: %v", err)
	}

	user := User{Name: "Learner", Email: "learner@example.com"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	record := Submission{
		UserID:        user.ID,
		QuestionSetID: 8,
		CorrectCount:  1,
		AnswersCount:  1,
	}
	repository := NewRepository(db)
	created, err := repository.CreateSubmission(&record)
	if err != nil {
		t.Fatalf("create submission: %v", err)
	}
	if err := db.Create(&Answer{
		SubmissionID:     created.ID,
		QuestionID:       12,
		QuestionOptionID: 34,
		IsCorrect:        true,
	}).Error; err != nil {
		t.Fatalf("create submission answer: %v", err)
	}

	got, err := repository.GetSubmissionByID(created.ID, "user, answers")
	if err != nil {
		t.Fatalf("get submission with includes: %v", err)
	}
	if got.User == nil || got.User.Name != "Learner" {
		t.Fatalf("expected included user, got %#v", got.User)
	}
	if len(got.Answers) != 1 || got.Answers[0].QuestionOptionID != 34 {
		t.Fatalf("expected included answer, got %#v", got.Answers)
	}

	submissions, total, err := repository.GetSubmissionsByUserID(user.ID, nil, 1, 10)
	if err != nil {
		t.Fatalf("list submissions by user: %v", err)
	}
	if total != 1 || len(submissions) != 1 || submissions[0].ID != created.ID {
		t.Fatalf("unexpected submission list: total=%d submissions=%#v", total, submissions)
	}
}

func TestGetActivityResultsIncludesOnlyLinkedSubmissionsAndPendingActiveParticipants(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}
	if err := db.AutoMigrate(
		&User{}, &Submission{}, &classroom.Classroom{}, &classroom.Participant{},
		&classroom.QuestionSetVersion{}, &classroom.Activity{},
	); err != nil {
		t.Fatalf("migrate activity result models: %v", err)
	}

	users := []User{
		{ID: 1, Name: "Owner", Email: "owner@example.com"},
		{ID: 2, Name: "On time", Email: "ontime@example.com"},
		{ID: 3, Name: "Pending", Email: "pending@example.com"},
		{ID: 4, Name: "Removed historical", Email: "removed@example.com"},
		{ID: 5, Name: "Removed without result", Email: "absent@example.com"},
	}
	for i := range users {
		if err := db.Create(&users[i]).Error; err != nil {
			t.Fatalf("create user: %v", err)
		}
	}
	class := classroom.Classroom{ID: 7, Name: "Biology", CreatorID: users[0].ID, Status: classroom.StatusActive}
	if err := db.Create(&class).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}
	version := classroom.QuestionSetVersion{ID: 1, QuestionSetID: 12, VersionNumber: 1, CreatedBy: users[0].ID}
	if err := db.Create(&version).Error; err != nil {
		t.Fatalf("create question-set version: %v", err)
	}
	deadline := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	activity := classroom.Activity{ID: 9, ClassroomID: class.ID, VersionID: 1, Title: "Quiz", Status: classroom.StatusActive, DeadlineAt: &deadline}
	if err := db.Create(&activity).Error; err != nil {
		t.Fatalf("create activity: %v", err)
	}
	participants := []classroom.Participant{
		{ClassroomID: class.ID, UserID: users[1].ID, Status: classroom.StatusActive},
		{ClassroomID: class.ID, UserID: users[2].ID, Status: classroom.StatusActive},
		{ClassroomID: class.ID, UserID: users[3].ID, Status: classroom.StatusInactive},
		{ClassroomID: class.ID, UserID: users[4].ID, Status: classroom.StatusInactive},
	}
	for i := range participants {
		if err := db.Create(&participants[i]).Error; err != nil {
			t.Fatalf("create participant: %v", err)
		}
	}
	activityID := activity.ID
	onTime := Submission{
		UserID: users[1].ID, QuestionSetID: 12, ActivityID: &activityID,
		ActivitySubmissionLocked: true, CorrectCount: 3, AnswersCount: 4,
		CreatedAt: deadline,
	}
	lateRemoved := Submission{
		UserID: users[3].ID, QuestionSetID: 12, ActivityID: &activityID,
		ActivitySubmissionLocked: true, CorrectCount: 1, AnswersCount: 4,
		CreatedAt: deadline.Add(time.Second),
	}
	independent := Submission{
		UserID: users[2].ID, QuestionSetID: 12, CorrectCount: 4, AnswersCount: 4,
	}
	for _, submission := range []*Submission{&onTime, &lateRemoved, &independent} {
		if err := db.Create(submission).Error; err != nil {
			t.Fatalf("create submission: %v", err)
		}
	}

	results, err := NewRepository(db).GetActivityResults(class.ID, activity.ID)
	if err != nil {
		t.Fatalf("get activity results: %v", err)
	}
	if results.DeadlineAt == nil || !results.DeadlineAt.Equal(deadline) {
		t.Fatalf("expected activity deadline, got %v", results.DeadlineAt)
	}
	if len(results.Participants) != 3 {
		t.Fatalf("expected active participants and historical submitter only, got %#v", results.Participants)
	}
	byUser := make(map[uint]ActivityParticipantResult, len(results.Participants))
	for _, participant := range results.Participants {
		byUser[participant.UserID] = participant
	}
	if len(byUser[users[1].ID].Submissions) != 1 || byUser[users[1].ID].Submissions[0].ID != onTime.ID {
		t.Fatalf("activity result should contain the linked submission: %#v", byUser[users[1].ID])
	}
	if len(byUser[users[2].ID].Submissions) != 0 {
		t.Fatalf("independent list submission must not satisfy the activity: %#v", byUser[users[2].ID])
	}
	if _, exists := byUser[users[4].ID]; exists {
		t.Fatal("inactive participant without submission should not be listed as pending")
	}
	if len(byUser[users[3].ID].Submissions) != 1 || byUser[users[3].ID].Submissions[0].ID != lateRemoved.ID {
		t.Fatalf("historical submission should remain visible after participant removal: %#v", byUser[users[3].ID])
	}
}

func TestCreateSubmissionWithAnswersRollsBackTogether(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}
	if err := db.AutoMigrate(&User{}, &Submission{}, &Answer{}); err != nil {
		t.Fatalf("migrate submission models: %v", err)
	}
	user := User{Name: "Learner", Email: "learner@example.com"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := db.Exec(`CREATE TRIGGER reject_answer BEFORE INSERT ON answer BEGIN SELECT RAISE(FAIL, 'answer rejected'); END`).Error; err != nil {
		t.Fatalf("create answer trigger: %v", err)
	}

	submission := &Submission{UserID: user.ID, QuestionSetID: 8, AnswersCount: 1}
	_, err = NewRepository(db).CreateSubmissionWithAnswers(submission, []answer.Answer{{
		QuestionID: 12, QuestionOptionID: 34, IsCorrect: true,
	}})
	if err == nil {
		t.Fatal("expected answer persistence to fail")
	}
	var count int64
	if err := db.Model(&Submission{}).Count(&count).Error; err != nil {
		t.Fatalf("count submissions: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected submission to roll back with failed answer, got %d rows", count)
	}
}

func TestActivitySubmissionIsUniquePerUserAndIndependentSubmissionsRemainAllowed(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}
	if err := db.AutoMigrate(&Submission{}); err != nil {
		t.Fatalf("migrate submission model: %v", err)
	}
	if err := db.Exec(`CREATE TABLE classroom_activity (id INTEGER PRIMARY KEY)`).Error; err != nil {
		t.Fatalf("create classroom activity table: %v", err)
	}
	if err := db.Exec(`INSERT INTO classroom_activity (id) VALUES (42)`).Error; err != nil {
		t.Fatalf("insert classroom activity: %v", err)
	}

	repository := NewRepository(db)
	activityID := uint(42)
	first := &Submission{UserID: 7, QuestionSetID: 9, ActivityID: &activityID}
	if _, err := repository.CreateSubmissionWithAnswers(first, nil); err != nil {
		t.Fatalf("create first activity submission: %v", err)
	}
	duplicate := &Submission{UserID: 7, QuestionSetID: 9, ActivityID: &activityID}
	if _, err := repository.CreateSubmissionWithAnswers(duplicate, nil); !errors.Is(err, ErrDuplicateActivitySubmission) {
		t.Fatalf("expected duplicate activity submission error, got %v", err)
	}

	independent := &Submission{UserID: 7, QuestionSetID: 9}
	if _, err := repository.CreateSubmissionWithAnswers(independent, nil); err != nil {
		t.Fatalf("create independent submission: %v", err)
	}
	if _, err := repository.CreateSubmissionWithAnswers(&Submission{UserID: 7, QuestionSetID: 9}, nil); err != nil {
		t.Fatalf("independent submissions should remain repeatable: %v", err)
	}
}

func TestLegacyActivitySubmissionsRemainValidAfterUniquenessEnforcement(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}
	if err := db.AutoMigrate(&Submission{}); err != nil {
		t.Fatalf("migrate submission model: %v", err)
	}
	if err := db.AutoMigrate(&testClassroomActivity{}); err != nil {
		t.Fatalf("migrate classroom activity: %v", err)
	}
	if err := db.Create(&testClassroomActivity{ID: 42}).Error; err != nil {
		t.Fatalf("create activity: %v", err)
	}
	for i := uint(1); i <= 2; i++ {
		legacy := Submission{UserID: 7, QuestionSetID: 9, ActivityID: uintPointer(42)}
		if err := db.Create(&legacy).Error; err != nil {
			t.Fatalf("insert legacy submission %d: %v", i, err)
		}
	}

	repository := NewRepository(db)
	if _, err := repository.CreateSubmissionWithAnswers(
		&Submission{UserID: 7, QuestionSetID: 9, ActivityID: uintPointer(42)}, nil,
	); !errors.Is(err, ErrDuplicateActivitySubmission) {
		t.Fatalf("new submission should be rejected when legacy submissions already exist, got %v", err)
	}
	var count int64
	if err := db.Model(&Submission{}).Where("user_id = ? AND activity_id = ?", 7, 42).Count(&count).Error; err != nil {
		t.Fatalf("count legacy submissions: %v", err)
	}
	if count != 2 {
		t.Fatalf("migration compatibility must preserve both existing records, got %d", count)
	}
}

func TestActivitySubmissionMigrationPreservesLegacySubmissionsAndAnswers(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}
	if err := db.Exec(`CREATE TABLE submission (id INTEGER PRIMARY KEY, user_id INTEGER NOT NULL, activity_id INTEGER, correct_count INTEGER NOT NULL DEFAULT 0)`).Error; err != nil {
		t.Fatalf("create legacy submission table: %v", err)
	}
	if err := db.Exec(`CREATE TABLE answer (id INTEGER PRIMARY KEY, submission_id INTEGER NOT NULL, question_id INTEGER NOT NULL, option_id INTEGER NOT NULL)`).Error; err != nil {
		t.Fatalf("create legacy answer table: %v", err)
	}
	if err := db.Exec(`INSERT INTO submission (id, user_id, activity_id) VALUES (1, 7, 42), (2, 7, 42), (3, 8, NULL)`).Error; err != nil {
		t.Fatalf("insert legacy submissions: %v", err)
	}
	if err := db.Exec(`INSERT INTO answer (id, submission_id, question_id, option_id) VALUES (1, 1, 11, 92)`).Error; err != nil {
		t.Fatalf("insert legacy answer: %v", err)
	}

	migration, err := os.ReadFile("../../migrations/20261206143100_unique_activity_submissions.sql")
	if err != nil {
		t.Fatalf("read submission migration: %v", err)
	}
	upSection := strings.SplitN(strings.SplitN(string(migration), "-- +goose Up", 2)[1], "-- +goose Down", 2)[0]
	var sql strings.Builder
	for _, line := range strings.Split(upSection, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		sql.WriteString(line)
		sql.WriteByte('\n')
	}
	for _, statement := range strings.Split(sql.String(), ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("apply migration statement %q: %v", statement, err)
		}
	}

	var submissionCount, answerCount, independentCount int64
	if err := db.Table("submission").Count(&submissionCount).Error; err != nil {
		t.Fatalf("count submissions after migration: %v", err)
	}
	if err := db.Table("answer").Count(&answerCount).Error; err != nil {
		t.Fatalf("count answers after migration: %v", err)
	}
	if err := db.Table("submission").Where("activity_id IS NULL").Count(&independentCount).Error; err != nil {
		t.Fatalf("count independent submissions after migration: %v", err)
	}
	if submissionCount != 3 || answerCount != 1 || independentCount != 1 {
		t.Fatalf("migration must preserve legacy data: submissions=%d answers=%d independent=%d", submissionCount, answerCount, independentCount)
	}
	if err := db.Exec(`INSERT INTO submission (id, user_id, activity_id, activity_submission_locked) VALUES (4, 7, 42, TRUE)`).Error; err != nil {
		t.Fatalf("legacy duplicate records must not prevent new uniqueness enforcement: %v", err)
	}
	if err := db.Exec(`INSERT INTO submission (id, user_id, activity_id, activity_submission_locked) VALUES (5, 7, 42, TRUE)`).Error; err == nil {
		t.Fatal("expected unique index to reject repeated new activity submissions")
	}
}

func TestGetSubmissionsByClassroomFiltersLinkedActivities(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}
	if err := db.AutoMigrate(&Submission{}); err != nil {
		t.Fatalf("migrate submission model: %v", err)
	}
	if err := db.Exec(`CREATE TABLE classroom_activity (id INTEGER PRIMARY KEY, classroom_id INTEGER NOT NULL)`).Error; err != nil {
		t.Fatalf("create classroom activity table: %v", err)
	}
	if err := db.Exec(`INSERT INTO classroom_activity (id, classroom_id) VALUES (10, 1), (20, 2)`).Error; err != nil {
		t.Fatalf("insert classroom activities: %v", err)
	}

	for _, record := range []Submission{
		{UserID: 1, QuestionSetID: 3, ActivityID: uintPointer(10)},
		{UserID: 2, QuestionSetID: 3, ActivityID: uintPointer(10)},
		{UserID: 3, QuestionSetID: 3, ActivityID: uintPointer(20)},
		{UserID: 4, QuestionSetID: 3},
	} {
		if err := db.Create(&record).Error; err != nil {
			t.Fatalf("create submission: %v", err)
		}
	}

	submissions, total, err := NewRepository(db).GetSubmissionsByClassroomID(1, nil, 1, 10)
	if err != nil {
		t.Fatalf("list classroom submissions: %v", err)
	}
	if total != 2 || len(submissions) != 2 {
		t.Fatalf("expected only the two submissions linked to classroom 1, got total=%d submissions=%#v", total, submissions)
	}

	activityID := uint(10)
	submissions, total, err = NewRepository(db).GetSubmissionsByClassroomID(1, &activityID, 1, 10)
	if err != nil {
		t.Fatalf("list activity submissions: %v", err)
	}
	if total != 2 || len(submissions) != 2 {
		t.Fatalf("expected activity filter to return its two submissions, got total=%d submissions=%#v", total, submissions)
	}
}

func uintPointer(value uint) *uint {
	return &value
}
