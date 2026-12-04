package domain

import (
	"encoding/json"
	"time"
)

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

func (r Role) Valid() bool { return r == RoleAdmin || r == RoleMember }

type User struct {
	ID         string     `json:"id"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	AvatarURL  string     `json:"avatarUrl,omitempty"`
	Role       Role       `json:"role"`
	CreatedAt  time.Time  `json:"createdAt"`
	DisabledAt *time.Time `json:"disabledAt,omitempty"`
}

func (u *User) IsAdmin() bool { return u != nil && u.Role == RoleAdmin }
func (u *User) Active() bool  { return u != nil && u.DisabledAt == nil }

type Identity struct {
	Provider string
	Subject  string
	UserID   string
}

type Invite struct {
	Email     string    `json:"email"`
	Role      Role      `json:"role"`
	InvitedBy string    `json:"invitedBy"`
	CreatedAt time.Time `json:"createdAt"`
}

type AccessLevel string

const (
	AccessPrivate        AccessLevel = "private"
	AccessPublic         AccessLevel = "public"
	AccessPublicPassword AccessLevel = "public_password"
	AccessInternalView   AccessLevel = "internal_view"
	AccessInternalWrite  AccessLevel = "internal_write"
)

func (a AccessLevel) Valid() bool {
	switch a {
	case AccessPrivate, AccessPublic, AccessPublicPassword, AccessInternalView, AccessInternalWrite:
		return true
	}
	return false
}

func (a AccessLevel) IsPublic() bool { return a == AccessPublic || a == AccessPublicPassword }

type Artifact struct {
	ID           string      `json:"id"`
	Slug         string      `json:"slug"`
	Title        string      `json:"title"`
	Description  string      `json:"description"`
	Tags         []string    `json:"tags"`
	Kind         string      `json:"kind"`
	OwnerID      string      `json:"ownerId"`
	Access       AccessLevel `json:"access"`
	PasswordHash string      `json:"-"`
	// PasswordSealed is the password encrypted with the instance secret, so admins can look it up.
	PasswordSealed   string     `json:"-"`
	CurrentVersionID string     `json:"currentVersionId,omitempty"`
	CurrentVersion   int        `json:"currentVersion"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	DeletedAt        *time.Time `json:"deletedAt,omitempty"`
}

func (a *Artifact) HasPassword() bool { return a.PasswordHash != "" }

// Tag is one of the labels admins define for finding artifacts.
type Tag struct {
	Name      string    `json:"name"`
	Artifacts int       `json:"artifacts"`
	CreatedAt time.Time `json:"createdAt"`
}

// Manifest maps a served path (no leading slash) to the sha256 of its blob.
type Manifest map[string]string

type Version struct {
	ID         string          `json:"id"`
	ArtifactID string          `json:"artifactId"`
	Number     int             `json:"number"`
	Kind       string          `json:"kind"`
	Manifest   Manifest        `json:"manifest"`
	DataConfig json.RawMessage `json:"dataConfig,omitempty"`
	Message    string          `json:"message,omitempty"`
	CreatedBy  string          `json:"createdBy"`
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
}

// Revision preserves a version's previous contents after an overwrite.
type Revision struct {
	ID         string          `json:"id"`
	VersionID  string          `json:"versionId"`
	Kind       string          `json:"kind"`
	Manifest   Manifest        `json:"manifest"`
	DataConfig json.RawMessage `json:"dataConfig,omitempty"`
	ReplacedBy string          `json:"replacedBy"`
	ReplacedAt time.Time       `json:"replacedAt"`
}

type APIKey struct {
	ID         string     `json:"id"`
	UserID     string     `json:"userId"`
	Label      string     `json:"label"`
	Prefix     string     `json:"prefix"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
	ExpiresAt  *time.Time `json:"expiresAt,omitempty"`
}

type AuditEntry struct {
	ID         int64           `json:"id"`
	At         time.Time       `json:"at"`
	ActorID    string          `json:"actorId,omitempty"`
	ActorEmail string          `json:"actorEmail,omitempty"`
	Action     string          `json:"action"`
	TargetType string          `json:"targetType,omitempty"`
	TargetID   string          `json:"targetId,omitempty"`
	Detail     json.RawMessage `json:"detail,omitempty"`
}
