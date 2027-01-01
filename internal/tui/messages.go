package tui

import (
	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/session"
)

// SnapshotLoadedMsg delivers a fresh [authelia.Snapshot] tagged with sessionGen.
type SnapshotLoadedMsg struct {
	Gen      uint64
	Snapshot authelia.Snapshot
	Err      error
}

// MutationResultMsg reports completion of an async backend mutation.
type MutationResultMsg struct {
	Gen     uint64
	Summary string
	Err     error
	Select  string
}

// OIDCSecretRotatedMsg delivers a newly generated OIDC client secret to be
// displayed once and never persisted or logged.
type OIDCSecretRotatedMsg struct {
	Gen      uint64
	ClientID string
	Secret   string
	Err      error
}

// PolicyCheckDoneMsg delivers the outcome of an access-control simulation.
type PolicyCheckDoneMsg struct {
	Gen    uint64
	Result authelia.PolicyCheckResult
	Err    error
}

// ConfigValidatedMsg reports configuration validation findings.
type ConfigValidatedMsg struct {
	Gen    uint64
	Issues []authelia.ValidationIssue
	Err    error
}

// HealthCheckedMsg delivers refreshed health probe results.
type HealthCheckedMsg struct {
	Gen    uint64
	Health authelia.HealthStatus
	Err    error
}

// KeyringProbeResultMsg reports startup OS keyring probe availability.
type KeyringProbeResultMsg struct {
	Store     session.Store
	KeyringOK bool
	Hint      string
}

// ConnectResultMsg reports completion of a live portal connection attempt.
type ConnectResultMsg struct {
	Gen          uint64
	URL          string
	Username     string
	Backend      Backend
	Client       *authelia.Client
	Session      session.Session
	Needs2FA     bool
	Available2FA []string
	IsAdmin      bool
	Remember     bool
	Err          error
}

// PasswordResetDoneMsg reports completion of a password reset step.
type PasswordResetDoneMsg struct {
	Gen     uint64
	Step    int
	URL     string
	Summary string
	Err     error
}

// ElevationDoneMsg reports completion of an elevation OTP step.
type ElevationDoneMsg struct {
	Gen      uint64
	Elevated bool
	Summary  string
	Err      error
}

// LogoutDoneMsg signals completion of signing out.
type LogoutDoneMsg struct {
	Gen uint64
}

// TOTPEnrolledMsg delivers a newly generated otpauth:// URI to display once.
type TOTPEnrolledMsg struct {
	Gen      uint64
	Username string
	URI      string
	Err      error
}

// RecoveryCodesGeneratedMsg delivers newly generated recovery codes to display once.
type RecoveryCodesGeneratedMsg struct {
	Gen      uint64
	Username string
	Codes    []string
	Err      error
}

type themeSavedMsg struct {
	Name string
	Err  error
}

type storageSavedMsg struct {
	Policy session.Policy
	Err    error
}

type profileSavedMsg struct {
	Name   string
	Action string
	Err    error
}
