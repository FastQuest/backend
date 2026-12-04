package classroom

import "time"

const (
	StatusActive   = "active"
	StatusInactive = "inactive"
	StatusArchived = "archived"
)

type Classroom struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"not null"`
	CreatorID uint   `gorm:"not null"`
	IsPrivate bool   `gorm:"not null;default:true"`
	Status    string `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Classroom) TableName() string { return "classroom" }

type Participant struct {
	ID          uint   `gorm:"primaryKey"`
	ClassroomID uint   `gorm:"not null"`
	UserID      uint   `gorm:"not null"`
	Status      string `gorm:"not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Participant) TableName() string { return "classroom_participant" }

type ParticipantWithDetails struct {
	UserID    uint
	Status    string
	CreatedAt time.Time
	Name      string
	Email     string
}

type Invitation struct {
	ID          uint `gorm:"primaryKey"`
	ClassroomID uint `gorm:"not null"`
	UserID      *uint
	Email       *string
	TokenHash   *string   `gorm:"uniqueIndex"`
	ExpiresAt   time.Time `gorm:"not null"`
	AcceptedAt  *time.Time
	RevokedAt   *time.Time
	CreatedAt   time.Time
}

func (Invitation) TableName() string { return "classroom_invitation" }

type Collaborator struct {
	ID          uint   `gorm:"primaryKey"`
	ClassroomID uint   `gorm:"not null"`
	UserID      uint   `gorm:"not null"`
	Status      string `gorm:"not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Collaborator) TableName() string { return "classroom_collaborator" }

type QuestionSetVersion struct {
	ID            uint `gorm:"primaryKey"`
	QuestionSetID uint `gorm:"not null"`
	VersionNumber int  `gorm:"not null"`
	CreatedBy     uint `gorm:"not null"`
	CreatedAt     time.Time
	Questions     []VersionQuestion `gorm:"foreignKey:VersionID"`
}

func (QuestionSetVersion) TableName() string { return "question_set_version" }

type VersionQuestion struct {
	ID               uint            `gorm:"primaryKey"`
	VersionID        uint            `gorm:"not null"`
	SourceQuestionID uint            `gorm:"not null"`
	Position         int             `gorm:"not null"`
	Statement        string          `gorm:"not null"`
	Options          []VersionOption `gorm:"foreignKey:VersionQuestionID"`
}

func (VersionQuestion) TableName() string { return "question_set_version_question" }

type VersionOption struct {
	ID                uint   `gorm:"primaryKey"`
	VersionQuestionID uint   `gorm:"not null"`
	SourceOptionID    uint   `gorm:"not null"`
	Position          int    `gorm:"not null"`
	Text              string `gorm:"not null"`
	IsCorrect         bool   `gorm:"not null"`
}

func (VersionOption) TableName() string { return "question_set_version_option" }

type Activity struct {
	ID          uint   `gorm:"primaryKey"`
	ClassroomID uint   `gorm:"not null"`
	VersionID   uint   `gorm:"not null"`
	Title       string `gorm:"not null"`
	Status      string `gorm:"not null"`
	DeadlineAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     QuestionSetVersion `gorm:"foreignKey:VersionID"`
}

func (Activity) TableName() string { return "classroom_activity" }
