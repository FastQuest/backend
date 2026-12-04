package classroom

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	tokensec "flashquest/pkg/security/token"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type testQuestionSet struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint
	IsPrivate bool
}

func (testQuestionSet) TableName() string { return "question_set" }

type testQuestionSetQuestion struct {
	ID            uint `gorm:"primaryKey"`
	QuestionSetID uint
	QuestionID    uint
	Position      int
}

func (testQuestionSetQuestion) TableName() string { return "question_set_question" }

type testQuestion struct {
	ID        uint `gorm:"primaryKey"`
	Statement string
}

func (testQuestion) TableName() string { return "question" }

type testQuestionOption struct {
	ID         uint `gorm:"primaryKey"`
	QuestionID uint `gorm:"column:id_question"`
	Text       string
	IsCorrect  bool
}

func (testQuestionOption) TableName() string { return "question_option" }

type testUser struct {
	ID    uint `gorm:"primaryKey"`
	Name  string
	Email string
}

func (testUser) TableName() string { return "users" }

type testLegacyClassroom struct {
	ID        uint `gorm:"primaryKey"`
	Name      string
	CreatorID uint
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (testLegacyClassroom) TableName() string { return "classroom" }

type testLegacySubmission struct {
	ID            uint `gorm:"primaryKey"`
	UserID        uint
	QuestionSetID uint
	ActivityID    *uint
	CorrectCount  int
	AnswersCount  int
}

func (testLegacySubmission) TableName() string { return "submission" }

type testLegacyAnswer struct {
	ID               uint `gorm:"primaryKey"`
	SubmissionID     uint
	QuestionID       uint
	QuestionOptionID uint
	IsCorrect        bool
}

func (testLegacyAnswer) TableName() string { return "answer" }

func openClassroomTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}
	if err := db.AutoMigrate(
		&testUser{}, &Classroom{}, &Participant{}, &Invitation{}, &Collaborator{}, &QuestionSetVersion{},
		&VersionQuestion{}, &VersionOption{}, &Activity{}, &testQuestionSet{},
		&testQuestionSetQuestion{}, &testQuestion{}, &testQuestionOption{},
		&testLegacySubmission{}, &testLegacyAnswer{},
	); err != nil {
		t.Fatalf("migrate test models: %v", err)
	}
	return db
}

func TestClassroomContextMigrationsCreateCollaborationAndInvitationTables(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}
	if err := db.AutoMigrate(&testUser{}, &testLegacyClassroom{}); err != nil {
		t.Fatalf("migrate legacy classroom prerequisites: %v", err)
	}
	user := testUser{Name: "Migration owner", Email: "owner@example.com"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create legacy owner: %v", err)
	}
	legacyClassroom := testLegacyClassroom{Name: "Existing classroom", CreatorID: user.ID, Status: StatusActive}
	if err := db.Create(&legacyClassroom).Error; err != nil {
		t.Fatalf("create legacy classroom: %v", err)
	}
	for _, path := range []string{
		"../../migrations/20261206143000_classroom_collaborators.sql",
		"../../migrations/20261206143200_classroom_invitations.sql",
		"../../migrations/20261207100000_classroom_private_by_default.sql",
		"../../migrations/20261207110000_classroom_invitation_links.sql",
	} {
		migration, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read migration %s: %v", path, err)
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
			if strings.Contains(statement, "ALTER COLUMN user_id DROP NOT NULL") {
				if err := makeInvitationRecipientNullableSQLite(db); err != nil {
					t.Fatalf("make invitation recipient optional in SQLite: %v", err)
				}
				continue
			}
			if err := db.Exec(statement).Error; err != nil {
				t.Fatalf("apply migration %s statement %q: %v", path, statement, err)
			}
		}
	}
	for _, table := range []string{"classroom_collaborator", "classroom_invitation"} {
		if !db.Migrator().HasTable(table) {
			t.Fatalf("expected migration to create %s", table)
		}
	}
	runtimeUser := testUser{}
	if err := db.Create(&runtimeUser).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	classroom := Classroom{Name: "Migration test", CreatorID: runtimeUser.ID, Status: StatusActive}
	if err := db.Create(&classroom).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}
	targetUserID := runtimeUser.ID
	invitation := Invitation{ID: 9, ClassroomID: classroom.ID, UserID: &targetUserID, ExpiresAt: time.Now().Add(time.Hour)}
	if err := NewRepository(db).CreateInvitation(&invitation); err != nil {
		t.Fatalf("persist invitation using migrated schema: %v", err)
	}
	var count int64
	if err := db.Model(&Invitation{}).Where("id = ?", invitation.ID).Count(&count).Error; err != nil {
		t.Fatalf("check migrated invitation: %v", err)
	}
	if count != 1 {
		t.Fatal("expected invitation to persist using migrated schema")
	}
	inviteEmail := "student@sempreceub.com"
	linkTokenHash := tokensec.Hash("migration-link-token")
	linkInvitation := Invitation{
		ClassroomID: classroom.ID, Email: &inviteEmail, TokenHash: &linkTokenHash,
		ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := NewRepository(db).CreateInvitation(&linkInvitation); err != nil {
		t.Fatalf("persist email-only invitation using migrated schema: %v", err)
	}
	var migratedClassroom Classroom
	if err := db.First(&migratedClassroom, legacyClassroom.ID).Error; err != nil {
		t.Fatalf("load legacy classroom after migration: %v", err)
	}
	if !migratedClassroom.IsPrivate {
		t.Fatal("existing classrooms should be private after migration")
	}
}

func makeInvitationRecipientNullableSQLite(db *gorm.DB) error {
	statements := []string{
		"ALTER TABLE classroom_invitation RENAME TO classroom_invitation_legacy",
		`CREATE TABLE classroom_invitation (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			classroom_id INTEGER NOT NULL REFERENCES classroom(id) ON DELETE CASCADE,
			user_id INTEGER REFERENCES users(id),
			expires_at DATETIME NOT NULL,
			accepted_at DATETIME,
			revoked_at DATETIME,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`INSERT INTO classroom_invitation (id, classroom_id, user_id, expires_at, accepted_at, revoked_at, created_at)
			SELECT id, classroom_id, user_id, expires_at, accepted_at, revoked_at, created_at
			FROM classroom_invitation_legacy`,
		"DROP TABLE classroom_invitation_legacy",
	}
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return err
		}
	}
	return nil
}

func TestActivityDeadlineMigrationAddsNullableColumn(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}
	if err := db.Exec(`CREATE TABLE classroom_activity (id INTEGER PRIMARY KEY, title TEXT NOT NULL)`).Error; err != nil {
		t.Fatalf("create legacy activity table: %v", err)
	}
	migration, err := os.ReadFile("../../migrations/20261207120000_activity_deadline.sql")
	if err != nil {
		t.Fatalf("read activity deadline migration: %v", err)
	}
	upSection := strings.SplitN(strings.SplitN(string(migration), "-- +goose Up", 2)[1], "-- +goose Down", 2)[0]
	var migrationSQL strings.Builder
	for _, line := range strings.Split(upSection, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") || strings.TrimSpace(line) == "" {
			continue
		}
		migrationSQL.WriteString(line)
		migrationSQL.WriteByte('\n')
	}
	for _, statement := range strings.Split(migrationSQL.String(), ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("apply deadline migration statement %q: %v", statement, err)
		}
	}
	if !db.Migrator().HasColumn("classroom_activity", "deadline_at") {
		t.Fatal("expected deadline_at column to be added")
	}
	if err := db.Exec(`INSERT INTO classroom_activity (id, title) VALUES (1, 'No deadline')`).Error; err != nil {
		t.Fatalf("legacy activity should default to no deadline: %v", err)
	}
	var activity struct {
		DeadlineAt *time.Time
	}
	if err := db.Table("classroom_activity").Select("deadline_at").Where("id = ?", 1).Scan(&activity).Error; err != nil {
		t.Fatalf("read null deadline: %v", err)
	}
	if activity.DeadlineAt != nil {
		t.Fatalf("activities without a deadline must remain null, got %v", activity.DeadlineAt)
	}
}

func TestInvitationAcceptRejectsExpiredRevokedAndWrongUser(t *testing.T) {
	db := openClassroomTestDB(t)
	users := make([]testUser, 3)
	for i := range users {
		if err := db.Create(&users[i]).Error; err != nil {
			t.Fatalf("create user: %v", err)
		}
	}
	classroom := Classroom{Name: "Biology", CreatorID: users[0].ID, Status: StatusActive}
	if err := db.Create(&classroom).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}

	repository := NewRepository(db)
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	invitationUserID := users[1].ID
	expired := Invitation{ClassroomID: classroom.ID, UserID: &invitationUserID, ExpiresAt: now.Add(-time.Second)}
	if err := repository.CreateInvitation(&expired); err != nil {
		t.Fatalf("create expired invitation: %v", err)
	}
	if _, err := repository.AcceptInvitation(expired.ID, users[1].ID, now); !errors.Is(err, ErrInvitationExpired) {
		t.Fatalf("expected expired invitation rejection, got %v", err)
	}

	revoked := Invitation{ClassroomID: classroom.ID, UserID: &invitationUserID, ExpiresAt: now.Add(time.Hour)}
	if err := repository.CreateInvitation(&revoked); err != nil {
		t.Fatalf("create invitation to revoke: %v", err)
	}
	if err := repository.RevokeInvitation(classroom.ID, revoked.ID, now); err != nil {
		t.Fatalf("revoke invitation: %v", err)
	}
	if _, err := repository.AcceptInvitation(revoked.ID, users[1].ID, now); !errors.Is(err, ErrInvitationRevoked) {
		t.Fatalf("expected revoked invitation rejection, got %v", err)
	}

	valid := Invitation{ClassroomID: classroom.ID, UserID: &invitationUserID, ExpiresAt: now.Add(time.Hour)}
	if err := repository.CreateInvitation(&valid); err != nil {
		t.Fatalf("create valid invitation: %v", err)
	}
	if _, err := repository.AcceptInvitation(valid.ID, users[2].ID, now); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected invitation for another user to be rejected, got %v", err)
	}
	participant, err := repository.AcceptInvitation(valid.ID, users[1].ID, now)
	if err != nil {
		t.Fatalf("accept valid invitation: %v", err)
	}
	if participant.UserID != users[1].ID || participant.ClassroomID != classroom.ID || participant.Status != StatusActive {
		t.Fatalf("unexpected participant from invitation: %+v", participant)
	}
	if _, err := repository.AcceptInvitation(valid.ID, users[1].ID, now); !errors.Is(err, ErrInvitationAccepted) {
		t.Fatalf("expected accepted invitation to be single-use, got %v", err)
	}
}

func TestInvitationLinkPreviewAndEmailBoundAcceptance(t *testing.T) {
	db := openClassroomTestDB(t)
	users := []testUser{
		{Name: "Owner", Email: "owner@ceub.edu.br"},
		{Name: "Wrong account", Email: "other@sempreceub.com"},
		{Name: "Invited account", Email: "student@sempreceub.com"},
	}
	for i := range users {
		if err := db.Create(&users[i]).Error; err != nil {
			t.Fatalf("create user: %v", err)
		}
	}
	classroom := Classroom{Name: "Invited class", CreatorID: users[0].ID, Status: StatusActive}
	if err := db.Create(&classroom).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}
	email := users[2].Email
	rawToken := "invite-link-token"
	tokenHash := tokensec.Hash(rawToken)
	now := time.Now().UTC()
	invitation := Invitation{
		ClassroomID: classroom.ID, Email: &email, TokenHash: &tokenHash,
		ExpiresAt: now.Add(time.Hour),
	}
	repository := NewRepository(db)
	if err := repository.CreateInvitation(&invitation); err != nil {
		t.Fatalf("create email invitation: %v", err)
	}

	service := NewService(repository, db)
	preview, err := service.GetInvitationByToken(rawToken)
	if err != nil {
		t.Fatalf("preview invitation: %v", err)
	}
	if preview.ClassroomID != classroom.ID || preview.ClassroomName != classroom.Name ||
		preview.Status != InvitationStatusPending {
		t.Fatalf("unexpected invitation preview: %+v", preview)
	}

	if _, err := service.AcceptInvitationByToken(users[1].ID, rawToken); !errors.Is(err, ErrInvitationEmailMismatch) {
		t.Fatalf("account with a different email should not accept: %v", err)
	}
	var participantCount int64
	if err := db.Model(&Participant{}).Where("classroom_id = ?", classroom.ID).Count(&participantCount).Error; err != nil {
		t.Fatalf("count participants after rejected acceptance: %v", err)
	}
	if participantCount != 0 {
		t.Fatalf("email mismatch must not create membership, got %d participants", participantCount)
	}

	participant, err := service.AcceptInvitationByToken(users[2].ID, rawToken)
	if err != nil {
		t.Fatalf("invited account should accept: %v", err)
	}
	if participant.UserID != users[2].ID || participant.Status != StatusActive {
		t.Fatalf("unexpected participant from accepted invitation: %+v", participant)
	}
	if _, err := service.GetInvitationByToken(rawToken); !errors.Is(err, ErrInvitationAccepted) {
		t.Fatalf("accepted invitation should no longer preview as usable: %v", err)
	}
}

func TestInvitationLinkCanBeAcceptedByExistingAccountWithoutEmailDomainRoleCheck(t *testing.T) {
	db := openClassroomTestDB(t)
	owner := testUser{Name: "Owner", Email: "owner@ceub.edu.br"}
	existingAccount := testUser{Name: "Existing account", Email: "person@gmail.com"}
	for _, user := range []*testUser{&owner, &existingAccount} {
		if err := db.Create(user).Error; err != nil {
			t.Fatalf("create user: %v", err)
		}
	}
	classroom := Classroom{Name: "Link class", CreatorID: owner.ID, Status: StatusActive}
	if err := db.Create(&classroom).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}
	rawToken := "generic-invitation-token"
	tokenHash := tokensec.Hash(rawToken)
	invitation := Invitation{
		ClassroomID: classroom.ID, TokenHash: &tokenHash, ExpiresAt: time.Now().Add(time.Hour),
	}
	repository := NewRepository(db)
	if err := repository.CreateInvitation(&invitation); err != nil {
		t.Fatalf("create generic link invitation: %v", err)
	}
	participant, err := NewService(repository, db).AcceptInvitationByToken(existingAccount.ID, rawToken)
	if err != nil {
		t.Fatalf("existing account should accept independently of email domain: %v", err)
	}
	if participant.UserID != existingAccount.ID || participant.Status != StatusActive {
		t.Fatalf("unexpected participant from generic invite: %+v", participant)
	}
}

func TestInvitationLinkRejectsRevokedAndExpiredTokens(t *testing.T) {
	db := openClassroomTestDB(t)
	owner := testUser{Name: "Owner"}
	if err := db.Create(&owner).Error; err != nil {
		t.Fatalf("create owner: %v", err)
	}
	classroom := Classroom{Name: "Invite class", CreatorID: owner.ID, Status: StatusActive}
	if err := db.Create(&classroom).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}
	repository := NewRepository(db)
	service := NewService(repository, db)
	now := time.Now().UTC()

	revokedToken := "revoked-invitation-token"
	revokedHash := tokensec.Hash(revokedToken)
	revoked := Invitation{
		ClassroomID: classroom.ID, TokenHash: &revokedHash, ExpiresAt: now.Add(time.Hour),
	}
	if err := repository.CreateInvitation(&revoked); err != nil {
		t.Fatalf("create revocable invitation: %v", err)
	}
	if err := service.RevokeInvitation(owner.ID, "Professor", classroom.ID, revoked.ID); err != nil {
		t.Fatalf("revoke invitation: %v", err)
	}
	if _, err := service.GetInvitationByToken(revokedToken); !errors.Is(err, ErrInvitationRevoked) {
		t.Fatalf("revoked link should not preview: %v", err)
	}
	if _, err := service.AcceptInvitationByToken(owner.ID, revokedToken); !errors.Is(err, ErrInvitationRevoked) {
		t.Fatalf("revoked link should not be accepted: %v", err)
	}

	expiredToken := "expired-invitation-token"
	expiredHash := tokensec.Hash(expiredToken)
	expired := Invitation{
		ClassroomID: classroom.ID, TokenHash: &expiredHash, ExpiresAt: now.Add(-time.Second),
	}
	if err := repository.CreateInvitation(&expired); err != nil {
		t.Fatalf("create expired invitation: %v", err)
	}
	if _, err := service.GetInvitationByToken(expiredToken); !errors.Is(err, ErrInvitationExpired) {
		t.Fatalf("expired link should not preview: %v", err)
	}
	if _, err := service.AcceptInvitationByToken(owner.ID, expiredToken); !errors.Is(err, ErrInvitationExpired) {
		t.Fatalf("expired link should not be accepted: %v", err)
	}
}

func TestCreateInvitationReturnsSingleUseTokenAndListStatus(t *testing.T) {
	db := openClassroomTestDB(t)
	owner := testUser{Name: "Owner"}
	if err := db.Create(&owner).Error; err != nil {
		t.Fatalf("create owner: %v", err)
	}
	classroom := Classroom{Name: "Private class", CreatorID: owner.ID, Status: StatusActive}
	if err := db.Create(&classroom).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}
	service := NewService(NewRepository(db), db)
	created, err := service.CreateInvitation(owner.ID, "Professor", classroom.ID, nil, "  STUDENT@SEMPRECEUB.COM ")
	if err != nil {
		t.Fatalf("create email invitation: %v", err)
	}
	if created.Token == "" || created.Email != "student@sempreceub.com" ||
		created.Status != InvitationStatusPending || created.UserID != nil {
		t.Fatalf("unexpected invitation response: %+v", created)
	}
	var stored Invitation
	if err := db.First(&stored, created.ID).Error; err != nil {
		t.Fatalf("load stored invitation: %v", err)
	}
	if stored.TokenHash == nil || tokensec.VerifyHash(created.Token, *stored.TokenHash) == false {
		t.Fatal("expected only the invitation token hash to be stored")
	}
	if *stored.TokenHash == created.Token {
		t.Fatal("raw invitation token must not be stored")
	}

	genericLink, err := service.CreateInvitation(owner.ID, "Professor", classroom.ID, nil, "")
	if err != nil {
		t.Fatalf("create generic link invitation: %v", err)
	}
	if genericLink.Token == "" || genericLink.Email != "" || genericLink.Status != InvitationStatusPending {
		t.Fatalf("unexpected generic invitation response: %+v", genericLink)
	}

	listed, err := service.ListInvitations(owner.ID, "Professor", classroom.ID)
	if err != nil {
		t.Fatalf("list invitations: %v", err)
	}
	if len(listed) != 2 || listed[0].Status != InvitationStatusPending || listed[0].Token != "" {
		t.Fatalf("invitation list must report status without re-exposing token: %#v", listed)
	}

	invitedUserID := uint(55)
	if _, err := service.CreateInvitation(owner.ID, "Professor", classroom.ID, &invitedUserID, "student@sempreceub.com"); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("recipient user ID and email must not be combined: %v", err)
	}
	if _, err := service.CreateInvitation(owner.ID, "Professor", classroom.ID, nil, "not-an-email"); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("invalid recipient email should be rejected: %v", err)
	}
}

func TestCollaboratorCanManageClassroomAndOwnerControlsCollaborators(t *testing.T) {
	db := openClassroomTestDB(t)
	users := make([]testUser, 4)
	for i := range users {
		if err := db.Create(&users[i]).Error; err != nil {
			t.Fatalf("create user: %v", err)
		}
	}
	classroom := Classroom{Name: "Biology", CreatorID: users[0].ID, Status: StatusActive}
	if err := db.Create(&classroom).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}

	repository := NewRepository(db)
	service := NewService(repository, db)
	if _, err := service.AddCollaborator(users[0].ID, "Aluno", classroom.ID, users[1].ID); err != nil {
		t.Fatalf("owner adds collaborator: %v", err)
	}
	if _, err := service.AddParticipant(users[1].ID, "Aluno", classroom.ID, users[2].ID); err != nil {
		t.Fatalf("collaborator adds participant: %v", err)
	}
	participants, err := service.ListParticipants(users[1].ID, "Aluno", classroom.ID, false, false)
	if err != nil || len(participants) != 1 {
		t.Fatalf("collaborator lists participants: participants=%v err=%v", participants, err)
	}
	invitedUserID := users[3].ID
	invitation, err := service.CreateInvitation(users[1].ID, "Aluno", classroom.ID, &invitedUserID, "")
	if err != nil || invitation.UserID == nil || *invitation.UserID != users[3].ID || invitation.Token == "" {
		t.Fatalf("collaborator should invite participants: invitation=%+v err=%v", invitation, err)
	}
	if err := service.RemoveParticipant(users[1].ID, "Aluno", classroom.ID, users[2].ID); err != nil {
		t.Fatalf("collaborator should remove participants: %v", err)
	}
	participants, err = service.ListParticipants(users[1].ID, "Aluno", classroom.ID, false, false)
	if err != nil || len(participants) != 1 || participants[0].Status != StatusInactive {
		t.Fatalf("removed participant should remain visible as inactive: participants=%#v err=%v", participants, err)
	}

	if _, err := service.AddCollaborator(users[1].ID, "Aluno", classroom.ID, users[3].ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected collaborator not to grant access, got %v", err)
	}
	if err := service.RemoveCollaborator(users[0].ID, "Aluno", classroom.ID, users[1].ID); err != nil {
		t.Fatalf("owner removes collaborator: %v", err)
	}
	if err := service.UpdateClassroomStatus(users[1].ID, "Aluno", classroom.ID, StatusArchived); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected removed collaborator to lose management access, got %v", err)
	}
	if err := service.UpdateClassroomStatus(users[3].ID, "Aluno", classroom.ID, StatusArchived); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected unrelated user to be denied, got %v", err)
	}
}

func TestListParticipantsIncludesOnlyRequestedDetails(t *testing.T) {
	db := openClassroomTestDB(t)
	owner := testUser{Name: "Responsavel", Email: "owner@example.com"}
	participantUser := testUser{Name: "Ana Participante", Email: "ana@example.com"}
	for _, user := range []*testUser{&owner, &participantUser} {
		if err := db.Create(user).Error; err != nil {
			t.Fatalf("create user: %v", err)
		}
	}
	classroom := Classroom{Name: "Biology", CreatorID: owner.ID, Status: StatusActive}
	if err := db.Create(&classroom).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}
	if _, err := NewRepository(db).AddParticipant(classroom.ID, participantUser.ID); err != nil {
		t.Fatalf("add participant: %v", err)
	}

	service := NewService(NewRepository(db), db)
	withoutName, err := service.ListParticipants(owner.ID, "Professor", classroom.ID, false, false)
	if err != nil {
		t.Fatalf("list participants without names: %v", err)
	}
	if len(withoutName) != 1 || withoutName[0].Name != "" || withoutName[0].UserID != participantUser.ID {
		t.Fatalf("unexpected default participant response: %#v", withoutName)
	}

	withName, err := service.ListParticipants(owner.ID, "Professor", classroom.ID, true, false)
	if err != nil {
		t.Fatalf("list participants with names: %v", err)
	}
	if len(withName) != 1 || withName[0].Name != "Ana Participante" ||
		withName[0].Email != "" || withName[0].UserID != participantUser.ID {
		t.Fatalf("expected only participant name in response: %#v", withName)
	}

	withEmail, err := service.ListParticipants(owner.ID, "Professor", classroom.ID, false, true)
	if err != nil {
		t.Fatalf("list participants with email: %v", err)
	}
	if len(withEmail) != 1 || withEmail[0].Name != "" ||
		withEmail[0].Email != "ana@example.com" || withEmail[0].UserID != participantUser.ID {
		t.Fatalf("expected only participant email in response: %#v", withEmail)
	}
}

func TestRemoveParticipantRevokesAccessAndPreservesSubmissionHistory(t *testing.T) {
	db := openClassroomTestDB(t)
	owner := testUser{Name: "Owner", Email: "owner@example.com"}
	participantUser := testUser{Name: "Participant", Email: "participant@example.com"}
	for _, user := range []*testUser{&owner, &participantUser} {
		if err := db.Create(user).Error; err != nil {
			t.Fatalf("create user: %v", err)
		}
	}
	classroom := Classroom{Name: "Private class", CreatorID: owner.ID, Status: StatusActive, IsPrivate: true}
	if err := db.Create(&classroom).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}
	repository := NewRepository(db)
	participant, err := repository.AddParticipant(classroom.ID, participantUser.ID)
	if err != nil {
		t.Fatalf("add participant: %v", err)
	}
	version := QuestionSetVersion{QuestionSetID: 55, VersionNumber: 1, CreatedBy: owner.ID}
	if err := db.Create(&version).Error; err != nil {
		t.Fatalf("create question-set version: %v", err)
	}
	activity := Activity{ClassroomID: classroom.ID, VersionID: version.ID, Title: "Quiz", Status: StatusActive}
	if err := db.Create(&activity).Error; err != nil {
		t.Fatalf("create activity: %v", err)
	}
	submission := testLegacySubmission{
		UserID: participantUser.ID, QuestionSetID: version.QuestionSetID,
		ActivityID: &activity.ID, CorrectCount: 1, AnswersCount: 1,
	}
	if err := db.Create(&submission).Error; err != nil {
		t.Fatalf("create historical submission: %v", err)
	}
	answer := testLegacyAnswer{SubmissionID: submission.ID, QuestionID: 34, QuestionOptionID: 133, IsCorrect: true}
	if err := db.Create(&answer).Error; err != nil {
		t.Fatalf("create historical answer: %v", err)
	}

	service := NewService(repository, db)
	classrooms, err := repository.ListClassroomsForUser(owner.ID)
	if err != nil || len(classrooms) != 1 || !classrooms[0].IsPrivate {
		t.Fatalf("creator should see their private classroom: classrooms=%#v err=%v", classrooms, err)
	}
	classrooms, err = repository.ListClassroomsForUser(participantUser.ID)
	if err != nil || len(classrooms) != 1 {
		t.Fatalf("active participant should see the classroom: classrooms=%#v err=%v", classrooms, err)
	}

	if err := service.RemoveParticipant(owner.ID, "Professor", classroom.ID, participantUser.ID); err != nil {
		t.Fatalf("remove participant: %v", err)
	}
	if _, err := repository.GetSubmissionContext(activity.ID, participantUser.ID); !errors.Is(err, ErrNotActiveParticipant) {
		t.Fatalf("removed participant should lose access to activity submissions: %v", err)
	}
	activities, err := repository.ListActivitiesForUser(classroom.ID, participantUser.ID, false)
	if err != nil || len(activities) != 0 {
		t.Fatalf("removed participant should not list classroom activities: activities=%#v err=%v", activities, err)
	}
	classrooms, err = repository.ListClassroomsForUser(participantUser.ID)
	if err != nil || len(classrooms) != 0 {
		t.Fatalf("removed participant should no longer see the classroom: classrooms=%#v err=%v", classrooms, err)
	}
	var submissionCount, answerCount int64
	if err := db.Model(&testLegacySubmission{}).Where("id = ?", submission.ID).Count(&submissionCount).Error; err != nil {
		t.Fatalf("count historical submission: %v", err)
	}
	if err := db.Model(&testLegacyAnswer{}).Where("submission_id = ?", submission.ID).Count(&answerCount).Error; err != nil {
		t.Fatalf("count historical answers: %v", err)
	}
	if submissionCount != 1 || answerCount != 1 {
		t.Fatalf("removing participant must preserve submission history: submissions=%d answers=%d", submissionCount, answerCount)
	}
	participants, err := service.ListParticipants(owner.ID, "Professor", classroom.ID, true, true)
	if err != nil || len(participants) != 1 ||
		participants[0].Status != StatusInactive ||
		participants[0].Name != participantUser.Name ||
		participants[0].Email != participantUser.Email {
		t.Fatalf("participant roster should retain inactive user details: participants=%#v err=%v", participants, err)
	}
	if _, err := service.AddParticipant(owner.ID, "Professor", classroom.ID, participantUser.ID); err != nil {
		t.Fatalf("owner should be able to reactivate removed participant: %v", err)
	}
	var reactivated Participant
	if err := db.Where("classroom_id = ? AND user_id = ?", classroom.ID, participantUser.ID).First(&reactivated).Error; err != nil {
		t.Fatalf("query reactivated participant: %v", err)
	}
	if reactivated.ID != participant.ID || reactivated.Status != StatusActive {
		t.Fatalf("participant should be reactivated in place: before=%+v after=%+v", participant, reactivated)
	}
	if _, err := repository.GetSubmissionContext(activity.ID, participantUser.ID); err != nil {
		t.Fatalf("reactivated participant should regain activity access: %v", err)
	}
}

func TestCreateActivityFreezesQuestionAndOptionContent(t *testing.T) {
	db := openClassroomTestDB(t)
	user := testUser{}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	classroom := Classroom{Name: "Biology", CreatorID: user.ID, Status: StatusActive}
	if err := db.Create(&classroom).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}
	repo := NewRepository(db)
	if _, err := repo.AddParticipant(classroom.ID, user.ID); err != nil {
		t.Fatalf("add participant: %v", err)
	}
	questionSet := testQuestionSet{UserID: user.ID}
	if err := db.Create(&questionSet).Error; err != nil {
		t.Fatalf("create question set: %v", err)
	}
	question := testQuestion{Statement: "Original question"}
	if err := db.Create(&question).Error; err != nil {
		t.Fatalf("create question: %v", err)
	}
	firstQuestion := testQuestion{Statement: "Question first in the list"}
	if err := db.Create(&firstQuestion).Error; err != nil {
		t.Fatalf("create first question: %v", err)
	}
	option := testQuestionOption{QuestionID: question.ID, Text: "Original option", IsCorrect: true}
	if err := db.Create(&option).Error; err != nil {
		t.Fatalf("create question option: %v", err)
	}
	secondOption := testQuestionOption{QuestionID: question.ID, Text: "Second option", IsCorrect: false}
	if err := db.Create(&secondOption).Error; err != nil {
		t.Fatalf("create second question option: %v", err)
	}
	firstQuestionOption := testQuestionOption{QuestionID: firstQuestion.ID, Text: "First question option", IsCorrect: true}
	if err := db.Create(&firstQuestionOption).Error; err != nil {
		t.Fatalf("create first question option: %v", err)
	}
	for _, item := range []testQuestionSetQuestion{
		{QuestionSetID: questionSet.ID, QuestionID: question.ID, Position: 2},
		{QuestionSetID: questionSet.ID, QuestionID: firstQuestion.ID, Position: 1},
	} {
		if err := db.Create(&item).Error; err != nil {
			t.Fatalf("add question to set: %v", err)
		}
	}
	legacySubmission := testLegacySubmission{UserID: user.ID, QuestionSetID: questionSet.ID, CorrectCount: 1, AnswersCount: 1}
	if err := db.Create(&legacySubmission).Error; err != nil {
		t.Fatalf("create legacy submission: %v", err)
	}
	legacyAnswer := testLegacyAnswer{
		SubmissionID: legacySubmission.ID, QuestionID: question.ID,
		QuestionOptionID: option.ID, IsCorrect: true,
	}
	if err := db.Create(&legacyAnswer).Error; err != nil {
		t.Fatalf("create legacy answer: %v", err)
	}

	deadline := time.Now().UTC().Add(-time.Hour)
	activity, err := repo.CreateActivity(classroom.ID, questionSet.ID, user.ID, "Quiz", &deadline, false)
	if err != nil {
		t.Fatalf("create activity: %v", err)
	}
	if activity.DeadlineAt == nil || !activity.DeadlineAt.Equal(deadline) {
		t.Fatalf("activity should retain its optional deadline: %+v", activity.DeadlineAt)
	}
	var answerCount int64
	if err := db.Model(&testLegacyAnswer{}).Where("submission_id = ?", legacySubmission.ID).Count(&answerCount).Error; err != nil {
		t.Fatalf("count legacy answers after creating activity: %v", err)
	}
	if answerCount != 1 {
		t.Fatalf("activity snapshot must not duplicate existing answers, got %d", answerCount)
	}
	if err := db.Model(&testQuestion{}).Where("id = ?", question.ID).Update("statement", "Changed question").Error; err != nil {
		t.Fatalf("change source question: %v", err)
	}
	if err := db.Model(&testQuestionOption{}).Where("id = ?", option.ID).Updates(map[string]any{"text": "Changed option", "is_correct": false}).Error; err != nil {
		t.Fatalf("change source option: %v", err)
	}

	context, err := repo.GetSubmissionContext(activity.ID, user.ID)
	if err != nil {
		t.Fatalf("get activity submission context: %v", err)
	}
	if context.QuestionSetID != questionSet.ID || len(context.Questions) != 2 ||
		context.Questions[0].ID != firstQuestion.ID || context.Questions[1].ID != question.ID {
		t.Fatalf("unexpected snapshot: %+v", context)
	}
	correct, ok := context.Questions[1].Options[option.ID]
	if !ok || !correct {
		t.Fatalf("expected original option correctness to remain true, got options %#v", context.Questions[1].Options)
	}
	var frozenQuestion VersionQuestion
	if err := db.First(&frozenQuestion, "version_id = ? AND source_question_id = ?", activity.VersionID, question.ID).Error; err != nil {
		t.Fatalf("load frozen question: %v", err)
	}
	if frozenQuestion.Statement != "Original question" || frozenQuestion.Position != 2 {
		t.Fatalf("expected original question text, got %q", frozenQuestion.Statement)
	}
	var frozenOption VersionOption
	if err := db.First(&frozenOption, "version_question_id = ? AND source_option_id = ?", frozenQuestion.ID, option.ID).Error; err != nil {
		t.Fatalf("load frozen option: %v", err)
	}
	if frozenOption.Text != "Original option" {
		t.Fatalf("expected original option text, got %q", frozenOption.Text)
	}
	var frozenOptions []VersionOption
	if err := db.Where("version_question_id = ?", frozenQuestion.ID).Order("position ASC").Find(&frozenOptions).Error; err != nil {
		t.Fatalf("load ordered frozen options: %v", err)
	}
	if len(frozenOptions) != 2 || frozenOptions[0].SourceOptionID != option.ID ||
		frozenOptions[1].SourceOptionID != secondOption.ID || frozenOptions[0].Position != 1 || frozenOptions[1].Position != 2 {
		t.Fatalf("snapshot should preserve option ordering: %#v", frozenOptions)
	}
	activities, err := NewService(repo, db).ListActivities(user.ID, "Aluno", classroom.ID)
	if err != nil {
		t.Fatalf("list activities for participant: %v", err)
	}
	if len(activities) != 1 || len(activities[0].Questions) != 2 ||
		activities[0].Questions[0].Statement != "Question first in the list" ||
		activities[0].Questions[1].Statement != "Original question" ||
		len(activities[0].Questions[1].Options) != 2 ||
		activities[0].Questions[1].Options[0].Text != "Original option" ||
		activities[0].DeadlineAt == nil || !activities[0].DeadlineAt.Equal(deadline) {
		t.Fatalf("expected listed activity to use the frozen question, got %#v", activities)
	}
	if _, err := repo.GetSubmissionContext(activity.ID, user.ID+100); !errors.Is(err, ErrNotActiveParticipant) {
		t.Fatalf("expected nonparticipant to be rejected, got %v", err)
	}
	classroomService := NewService(repo, db)
	if err := classroomService.UpdateActivityStatus(user.ID, "Professor", classroom.ID, activity.ID, StatusInactive); err != nil {
		t.Fatalf("close activity: %v", err)
	}
	if _, err := repo.GetSubmissionContext(activity.ID, user.ID); !errors.Is(err, ErrInactiveActivity) {
		t.Fatalf("expected closed activity to reject submissions, got %v", err)
	}
	activities, err = classroomService.ListActivities(user.ID, "Aluno", classroom.ID)
	if err != nil || len(activities) != 1 || activities[0].Status != StatusInactive {
		t.Fatalf("closed activity should remain visible in history: activities=%#v err=%v", activities, err)
	}
	payload, err := json.Marshal(activities)
	if err != nil {
		t.Fatalf("marshal activity response: %v", err)
	}
	if strings.Contains(string(payload), "is_correct") {
		t.Fatalf("activity response must not expose the answer key: %s", payload)
	}
}

func TestCreateActivityRollsBackWhenListCannotBeSnapshotted(t *testing.T) {
	db := openClassroomTestDB(t)
	user := testUser{}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	classroom := Classroom{Name: "Empty", CreatorID: user.ID, Status: StatusActive}
	if err := db.Create(&classroom).Error; err != nil {
		t.Fatalf("create classroom: %v", err)
	}
	questionSet := testQuestionSet{UserID: user.ID}
	if err := db.Create(&questionSet).Error; err != nil {
		t.Fatalf("create question set: %v", err)
	}

	_, err := NewRepository(db).CreateActivity(classroom.ID, questionSet.ID, user.ID, "Empty activity", nil, false)
	if !errors.Is(err, ErrQuestionSetEmpty) {
		t.Fatalf("expected empty question set error, got %v", err)
	}
	var versions, activities int64
	if err := db.Model(&QuestionSetVersion{}).Count(&versions).Error; err != nil {
		t.Fatalf("count versions: %v", err)
	}
	if err := db.Model(&Activity{}).Count(&activities).Error; err != nil {
		t.Fatalf("count activities: %v", err)
	}
	if versions != 0 || activities != 0 {
		t.Fatalf("expected failed activity creation to roll back, got versions=%d activities=%d", versions, activities)
	}
}
