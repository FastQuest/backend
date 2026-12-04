package submission

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"flashquest/internal/answer"
	"flashquest/internal/classroom"
	"flashquest/internal/questionoption"
	"flashquest/internal/questionset"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type stubRepository struct {
	submission               *Submission
	answers                  []answer.Answer
	err                      error
	classroomSubmissionCalls int
	activityResults          *ActivityResults
	activityResultsCalls     int
}

func (r *stubRepository) CreateSubmission(submission *Submission) (*Submission, error) {
	if r.err != nil {
		return nil, r.err
	}
	submission.ID = 17
	r.submission = submission
	return submission, nil
}

func (r *stubRepository) CreateSubmissionWithAnswers(submission *Submission, answers []answer.Answer) (*Submission, error) {
	if r.err != nil {
		return nil, r.err
	}
	submission.ID = 17
	r.submission = submission
	for i := range answers {
		answers[i].SubmissionID = submission.ID
	}
	r.answers = answers
	return submission, nil
}

func (r *stubRepository) GetSubmissionsByUserID(uint, *uint, int, int) ([]Submission, int64, error) {
	return nil, 0, nil
}

func (r *stubRepository) GetSubmissionsByClassroomID(uint, *uint, int, int) ([]Submission, int64, error) {
	r.classroomSubmissionCalls++
	return nil, 0, nil
}

func (r *stubRepository) GetSubmissionByID(uint, string) (*Submission, error) {
	return r.submission, nil
}

func (r *stubRepository) GetActivityResults(uint, uint) (*ActivityResults, error) {
	r.activityResultsCalls++
	return r.activityResults, r.err
}

type stubQuestionOptionService struct {
	options   []questionoption.Response
	err       error
	callCount int
}

func (s *stubQuestionOptionService) CreateQuestionOptions(string, []questionoption.CreateRequest) (questionoption.CreateResult, error) {
	return questionoption.CreateResult{}, nil
}

func (*stubQuestionOptionService) GetQuestionOptionsByQuestionID(string) ([]questionoption.Response, error) {
	return nil, nil
}

func (s *stubQuestionOptionService) GetQuestionOptionsByIDs([]uint) ([]questionoption.Response, error) {
	s.callCount++
	return s.options, s.err
}

type stubQuestionSetService struct {
	questionset.Service
	err         error
	requests    []string
	questionIDs []int
}

type stubActivityService struct {
	classroom.Service
	context    *classroom.SubmissionContext
	err        error
	calls      int
	managerErr error
}

func (s *stubActivityService) GetSubmissionContext(uint, uint) (*classroom.SubmissionContext, error) {
	s.calls++
	return s.context, s.err
}

func (s *stubActivityService) CanManageActivity(uint, string, uint) error {
	return s.managerErr
}

func (s *stubActivityService) CanManageClassroom(uint, string, uint) error {
	return s.managerErr
}

func (s *stubQuestionSetService) GetQuestionSet(id string, _ []string) (questionset.Response, error) {
	s.requests = append(s.requests, id)
	return questionset.Response{}, s.err
}

func (s *stubQuestionSetService) GetQuestionIDsFromSet(string) ([]int, error) {
	return s.questionIDs, nil
}

func TestCreateSubmissionStoresSubmissionAndAnswersAtomically(t *testing.T) {
	repo := &stubRepository{}
	optionService := &stubQuestionOptionService{
		options: []questionoption.Response{
			{ID: 8, QuestionID: 12, IsCorrect: true},
			{ID: 9, QuestionID: 11, IsCorrect: false},
		},
	}
	questionSetService := &stubQuestionSetService{questionIDs: []int{11, 12}}
	service := NewService(repo, optionService, questionSetService, nil)

	req := CreateSubmissionRequest{QuestionSetID: 4, UserID: 3}
	req.Answers = []AnswerRequest{
		{QuestionID: 11, OptionID: 9},
		{QuestionID: 12, OptionID: 8},
	}

	created, err := service.CreateSubmissionPayload(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if created.ID != 17 || created.CorrectCount != 1 || created.AnswersCount != 2 {
		t.Fatalf("unexpected submission: %+v", created)
	}
	if !reflect.DeepEqual(questionSetService.requests, []string{"4"}) {
		t.Fatalf("expected question set validation for ID 4, got %v", questionSetService.requests)
	}

	want := []answer.CreateAnswerRequest{
		{SubmissionID: 17, QuestionID: 11, QuestionOptionID: 9, IsCorrect: false},
		{SubmissionID: 17, QuestionID: 12, QuestionOptionID: 8, IsCorrect: true},
	}
	gotAnswers := make([]answer.CreateAnswerRequest, len(repo.answers))
	for i, item := range repo.answers {
		gotAnswers[i] = answer.CreateAnswerRequest{
			SubmissionID: item.SubmissionID, QuestionID: item.QuestionID,
			QuestionOptionID: item.QuestionOptionID, IsCorrect: item.IsCorrect,
		}
	}
	if !reflect.DeepEqual(gotAnswers, want) {
		t.Fatalf("expected answers %+v, got %+v", want, gotAnswers)
	}
}

func TestCreateSubmissionReturnsQuestionOptionLookupError(t *testing.T) {
	repoErr := errors.New("options query failed")
	optionService := &stubQuestionOptionService{err: repoErr}
	repository := &stubRepository{}
	service := NewService(repository, optionService, &stubQuestionSetService{questionIDs: []int{1}}, nil)

	_, err := service.CreateSubmissionPayload(CreateSubmissionRequest{})
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected lookup error %v, got %v", repoErr, err)
	}
	if repository.submission != nil {
		t.Fatal("expected submission not to be persisted")
	}
}

func TestCreateSubmissionRejectsMissingQuestionOption(t *testing.T) {
	repository := &stubRepository{}
	service := NewService(repository, &stubQuestionOptionService{}, &stubQuestionSetService{questionIDs: []int{1}}, nil)

	req := CreateSubmissionRequest{}
	req.Answers = []AnswerRequest{{QuestionID: 1, OptionID: 2}}

	if _, err := service.CreateSubmissionPayload(req); err == nil {
		t.Fatal("expected an error for an unknown question option")
	}
	if repository.submission != nil {
		t.Fatal("expected submission not to be persisted")
	}
}

func TestCreateSubmissionRejectsDuplicateQuestionAnswers(t *testing.T) {
	repository := &stubRepository{}
	options := &stubQuestionOptionService{options: []questionoption.Response{
		{ID: 2, QuestionID: 1, IsCorrect: true},
	}}
	service := NewService(repository, options, &stubQuestionSetService{questionIDs: []int{1}}, nil)
	_, err := service.CreateSubmissionPayload(CreateSubmissionRequest{
		QuestionSetID: 3,
		Answers: []AnswerRequest{
			{QuestionID: 1, OptionID: 2},
			{QuestionID: 1, OptionID: 2},
		},
	})
	if !errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("expected duplicate question to be rejected, got %v", err)
	}
	if repository.submission != nil {
		t.Fatal("expected invalid submission not to be persisted")
	}
}

func TestCreateSubmissionReturnsPersistenceError(t *testing.T) {
	answerErr := errors.New("submission transaction failed")
	optionService := &stubQuestionOptionService{
		options: []questionoption.Response{{ID: 2, QuestionID: 1, IsCorrect: true}},
	}
	repository := &stubRepository{err: answerErr}
	service := NewService(repository, optionService, &stubQuestionSetService{questionIDs: []int{1}}, nil)

	req := CreateSubmissionRequest{}
	req.Answers = []AnswerRequest{{QuestionID: 1, OptionID: 2}}

	if _, err := service.CreateSubmissionPayload(req); !errors.Is(err, answerErr) {
		t.Fatalf("expected persistence error %v, got %v", answerErr, err)
	}
}

func TestCreateSubmissionRejectsMissingQuestionSet(t *testing.T) {
	repository := &stubRepository{}
	optionService := &stubQuestionOptionService{}
	questionSetService := &stubQuestionSetService{err: questionset.ErrNotFound}
	service := NewService(repository, optionService, questionSetService, nil)

	_, err := service.CreateSubmissionPayload(CreateSubmissionRequest{QuestionSetID: 99})
	if !errors.Is(err, ErrQuestionSetNotFound) {
		t.Fatalf("expected ErrQuestionSetNotFound, got %v", err)
	}
}

func TestActivitySubmissionUsesFrozenAnswerKeyAndRequiresParticipantContext(t *testing.T) {
	repository := &stubRepository{}
	activityService := &stubActivityService{
		context: &classroom.SubmissionContext{
			ActivityID: 7, QuestionSetID: 4,
			Questions: []classroom.SnapshotQuestion{{
				ID: 11, Options: map[uint]bool{92: true, 93: false},
			}},
		},
	}
	service := NewService(repository, &stubQuestionOptionService{}, &stubQuestionSetService{}, activityService)
	activityID := uint(7)
	result, err := service.CreateSubmissionPayload(CreateSubmissionRequest{
		ActivityID: &activityID,
		UserID:     20,
		Answers:    []AnswerRequest{{QuestionID: 11, OptionID: 92}},
	})
	if err != nil {
		t.Fatalf("create activity submission: %v", err)
	}
	if result.ActivityID == nil || *result.ActivityID != activityID || result.QuestionSetID != 4 || result.CorrectCount != 1 {
		t.Fatalf("unexpected activity submission: %+v", result)
	}
	if len(repository.answers) != 1 || !repository.answers[0].IsCorrect {
		t.Fatalf("expected answer to be graded against the saved version: %#v", repository.answers)
	}

	repository.submission = nil
	_, err = service.CreateSubmissionPayload(CreateSubmissionRequest{
		ActivityID: &activityID, UserID: 20,
		Answers: []AnswerRequest{{QuestionID: 12, OptionID: 92}},
	})
	if !errors.Is(err, ErrInvalidActivitySubmission) {
		t.Fatalf("expected answer outside activity version to be rejected, got %v", err)
	}
	if repository.submission != nil {
		t.Fatal("expected invalid activity answer not to be persisted")
	}
}

func TestActivitySubmissionRejectsInactiveOrUnauthorizedParticipant(t *testing.T) {
	activityID := uint(7)
	activityService := &stubActivityService{err: classroom.ErrNotActiveParticipant}
	repository := &stubRepository{}
	service := NewService(repository, &stubQuestionOptionService{}, &stubQuestionSetService{}, activityService)

	_, err := service.CreateSubmissionPayload(CreateSubmissionRequest{
		ActivityID: &activityID, UserID: 20,
	})
	if !errors.Is(err, ErrActivityForbidden) {
		t.Fatalf("expected participant authorization failure, got %v", err)
	}
	if repository.submission != nil {
		t.Fatal("expected unauthorized activity submission not to be persisted")
	}
}

func TestClosedActivitySubmissionIsRejected(t *testing.T) {
	activityID := uint(7)
	activityService := &stubActivityService{err: classroom.ErrInactiveActivity}
	repository := &stubRepository{}
	service := NewService(repository, &stubQuestionOptionService{}, &stubQuestionSetService{}, activityService)
	_, err := service.CreateSubmissionPayload(CreateSubmissionRequest{
		ActivityID: &activityID,
		UserID:     20,
	})
	if !errors.Is(err, ErrActivityForbidden) {
		t.Fatalf("closed activity should reject submissions, got %v", err)
	}
	if repository.submission != nil {
		t.Fatal("closed activity submission must not be persisted")
	}
}

func TestSubmissionDetailsAllowOwnerAndClassManagersOnly(t *testing.T) {
	activityID := uint(7)
	repository := &stubRepository{submission: &Submission{
		ID: 19, UserID: 20, ActivityID: &activityID,
	}}
	activityService := &stubActivityService{}
	service := NewService(repository, &stubQuestionOptionService{}, &stubQuestionSetService{}, activityService)

	if _, err := service.GetSubmissionByID(20, "Aluno", 19, ""); err != nil {
		t.Fatalf("submission owner should be allowed: %v", err)
	}
	if _, err := service.GetSubmissionByID(30, "Aluno", 19, ""); err != nil {
		t.Fatalf("class manager should be allowed: %v", err)
	}

	activityService.managerErr = classroom.ErrForbidden
	if _, err := service.GetSubmissionByID(30, "Aluno", 19, ""); !errors.Is(err, ErrSubmissionForbidden) {
		t.Fatalf("expected unrelated user to be denied, got %v", err)
	}

	repository.submission.ActivityID = nil
	if _, err := service.GetSubmissionByID(30, "Aluno", 19, ""); !errors.Is(err, ErrSubmissionForbidden) {
		t.Fatalf("expected unrelated user to be denied an independent submission, got %v", err)
	}
}

func TestClassroomResultsRequireManagerAccess(t *testing.T) {
	repository := &stubRepository{}
	activityService := &stubActivityService{}
	service := NewService(repository, &stubQuestionOptionService{}, &stubQuestionSetService{}, activityService)

	if _, _, err := service.GetClassroomSubmissions(4, "Aluno", 12, nil, 1, 10); err != nil {
		t.Fatalf("class manager should be able to list classroom results: %v", err)
	}
	if repository.classroomSubmissionCalls != 1 {
		t.Fatalf("expected authorized results query, got %d calls", repository.classroomSubmissionCalls)
	}

	activityService.managerErr = classroom.ErrForbidden
	if _, _, err := service.GetClassroomSubmissions(5, "Aluno", 12, nil, 1, 10); !errors.Is(err, classroom.ErrForbidden) {
		t.Fatalf("expected unrelated user to be denied classroom results, got %v", err)
	}
	if repository.classroomSubmissionCalls != 1 {
		t.Fatalf("unauthorized result request must not query submissions, got %d calls", repository.classroomSubmissionCalls)
	}
}

func TestActivityResultsClassifyDeadlineAndPendingParticipants(t *testing.T) {
	deadline := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	repository := &stubRepository{activityResults: &ActivityResults{
		ActivityID: 8, DeadlineAt: &deadline,
		Participants: []ActivityParticipantResult{
			{
				UserID: 1, Name: "On time", Submissions: []ActivitySubmissionResult{
					{ID: 11, SubmittedAt: deadline, CorrectCount: 3, AnswersCount: 4},
				},
			},
			{
				UserID: 2, Name: "Late", Submissions: []ActivitySubmissionResult{
					{ID: 12, SubmittedAt: deadline.Add(time.Second), CorrectCount: 2, AnswersCount: 4},
				},
			},
			{UserID: 3, Name: "Pending", Submissions: []ActivitySubmissionResult{}},
		},
	}}
	activityService := &stubActivityService{}
	service := NewService(repository, &stubQuestionOptionService{}, &stubQuestionSetService{}, activityService)

	results, err := service.GetActivityResults(5, "Professor", 7, 8)
	if err != nil {
		t.Fatalf("get activity results: %v", err)
	}
	if results.ActivityID != 8 || results.DeadlineAt == nil || !results.DeadlineAt.Equal(deadline) {
		t.Fatalf("unexpected activity result envelope: %+v", results)
	}
	if len(results.Participants) != 3 ||
		results.Participants[0].Submissions[0].Status != ActivitySubmissionStatusOnTime ||
		results.Participants[1].Submissions[0].Status != ActivitySubmissionStatusLate ||
		results.Participants[2].Status != ActivityParticipantStatusPending {
		t.Fatalf("unexpected deadline and pending classifications: %#v", results.Participants)
	}

	activityService.managerErr = classroom.ErrForbidden
	if _, err := service.GetActivityResults(6, "Aluno", 7, 8); !errors.Is(err, classroom.ErrForbidden) {
		t.Fatalf("non-manager should not view activity results: %v", err)
	}
	if repository.activityResultsCalls != 1 {
		t.Fatalf("unauthorized result request must not query repository, got %d calls", repository.activityResultsCalls)
	}
}

func TestActivityResultsWithoutDeadlineDoNotMarkSubmissionsLate(t *testing.T) {
	repository := &stubRepository{activityResults: &ActivityResults{
		ActivityID: 9,
		Participants: []ActivityParticipantResult{
			{
				UserID: 1, Submissions: []ActivitySubmissionResult{
					{ID: 13, SubmittedAt: time.Now().UTC()},
				},
			},
			{UserID: 2},
		},
	}}
	service := NewService(repository, &stubQuestionOptionService{}, &stubQuestionSetService{}, &stubActivityService{})

	results, err := service.GetActivityResults(5, "Professor", 7, 9)
	if err != nil {
		t.Fatalf("get results without deadline: %v", err)
	}
	if results.Participants[0].Submissions[0].Status != ActivitySubmissionStatusNoDeadline ||
		results.Participants[1].Status != ActivityParticipantStatusPending {
		t.Fatalf("no-deadline activity should remain available and pending participants visible: %#v", results.Participants)
	}
}

type testClassroomActivity struct {
	ID          uint `gorm:"primaryKey"`
	ClassroomID uint
	Status      string
	DeadlineAt  *time.Time
	UpdatedAt   time.Time
}

func (testClassroomActivity) TableName() string { return "classroom_activity" }

func TestClassroomSubmissionAccessIsIsolatedByMembership(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}
	if err := db.AutoMigrate(
		&User{}, &Submission{}, &classroom.Classroom{}, &classroom.Participant{},
		&classroom.Collaborator{}, &testClassroomActivity{},
	); err != nil {
		t.Fatalf("migrate test models: %v", err)
	}

	for _, id := range []uint{1, 2, 3, 4, 5, 6, 8} {
		if err := db.Create(&User{ID: id, Name: "Learner", Email: "learner@example.com"}).Error; err != nil {
			t.Fatalf("create user %d: %v", id, err)
		}
	}
	classA := classroom.Classroom{ID: 1, Name: "A", CreatorID: 1, Status: classroom.StatusActive}
	classB := classroom.Classroom{ID: 2, Name: "B", CreatorID: 2, Status: classroom.StatusActive}
	if err := db.Create(&classA).Error; err != nil {
		t.Fatalf("create classroom A: %v", err)
	}
	if err := db.Create(&classB).Error; err != nil {
		t.Fatalf("create classroom B: %v", err)
	}
	if err := db.Create(&classroom.Collaborator{ClassroomID: 1, UserID: 3, Status: classroom.StatusActive}).Error; err != nil {
		t.Fatalf("add collaborator to classroom A: %v", err)
	}
	if err := db.Create(&classroom.Participant{ClassroomID: 1, UserID: 4, Status: classroom.StatusActive}).Error; err != nil {
		t.Fatalf("add participant to classroom A: %v", err)
	}
	if err := db.Create(&classroom.Collaborator{ClassroomID: 2, UserID: 6, Status: classroom.StatusActive}).Error; err != nil {
		t.Fatalf("add collaborator to classroom B: %v", err)
	}
	if err := db.Create(&testClassroomActivity{ID: 11, ClassroomID: 1}).Error; err != nil {
		t.Fatalf("create activity A: %v", err)
	}
	if err := db.Create(&testClassroomActivity{ID: 22, ClassroomID: 2}).Error; err != nil {
		t.Fatalf("create activity B: %v", err)
	}

	for _, record := range []Submission{
		{ID: 101, UserID: 4, QuestionSetID: 10, ActivityID: uintPointer(11)},
		{ID: 102, UserID: 8, QuestionSetID: 10, ActivityID: uintPointer(11)},
		{ID: 201, UserID: 6, QuestionSetID: 20, ActivityID: uintPointer(22)},
		{ID: 301, UserID: 4, QuestionSetID: 10},
	} {
		if err := db.Create(&record).Error; err != nil {
			t.Fatalf("create submission %d: %v", record.ID, err)
		}
	}

	classroomService := classroom.NewService(classroom.NewRepository(db), db)
	service := NewService(NewRepository(db), nil, nil, classroomService)
	for _, actor := range []uint{1, 3} {
		results, total, err := service.GetClassroomSubmissions(actor, "Aluno", 1, nil, 1, 10)
		if err != nil || total != 2 || len(results) != 2 {
			t.Fatalf("creator/collaborator %d should see only classroom A results: total=%d results=%#v err=%v", actor, total, results, err)
		}
	}
	if err := classroomService.UpdateActivityStatus(2, "Professor", 2, 11, classroom.StatusInactive); !errors.Is(err, classroom.ErrNotFound) {
		t.Fatalf("classroom B owner must not close classroom A activity: %v", err)
	}
	for _, actor := range []uint{4, 5, 2, 6} {
		if _, _, err := service.GetClassroomSubmissions(actor, "Aluno", 1, nil, 1, 10); !errors.Is(err, classroom.ErrForbidden) {
			t.Fatalf("participant/nonmember/other-class manager %d should not see classroom A: %v", actor, err)
		}
	}
	results, total, err := service.GetClassroomSubmissions(2, "Professor", 2, nil, 1, 10)
	if err != nil || total != 1 || len(results) != 1 || results[0].ID != 201 {
		t.Fatalf("classroom B results must not include submissions from A: total=%d results=%#v err=%v", total, results, err)
	}

	if _, err := service.GetSubmissionByID(4, "Aluno", 101, ""); err != nil {
		t.Fatalf("participant should see own submission: %v", err)
	}
	for _, actor := range []uint{4, 2, 6, 5} {
		if _, err := service.GetSubmissionByID(actor, "Aluno", 102, ""); !errors.Is(err, ErrSubmissionForbidden) {
			t.Fatalf("participant/nonmember/other-class manager %d should not see submission 102: %v", actor, err)
		}
	}
	for _, actor := range []uint{1, 3} {
		if _, err := service.GetSubmissionByID(actor, "Aluno", 102, ""); err != nil {
			t.Fatalf("classroom A manager %d should see linked submission: %v", actor, err)
		}
	}

	oldSubmissions, oldTotal, err := service.GetSubmissionsByUserID(4, nil, 1, 10)
	if err != nil || oldTotal != 2 || len(oldSubmissions) != 2 {
		t.Fatalf("legacy and activity submissions should remain available to their owner: total=%d data=%#v err=%v", oldTotal, oldSubmissions, err)
	}
	if oldSubmissions[0].ActivityID != nil && oldSubmissions[1].ActivityID != nil {
		t.Fatal("expected the pre-existing independent submission to retain a null activity_id")
	}
}
