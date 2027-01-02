package tui

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
)

// Backend defines the uniform async contract implemented by both
// [DemoBackend] and [LiveBackend] so CRUD handlers never branch on demo mode.
type Backend interface {
	Snapshot(ctx context.Context) (authelia.Snapshot, error)

	CreateUser(ctx context.Context, user authelia.User) error
	UpdateUser(ctx context.Context, user authelia.User) error
	DeleteUser(ctx context.Context, username string) error
	SetUserGroups(ctx context.Context, username string, groups []string) error
	SetUserPassword(ctx context.Context, username, newPassword, scheme string) error
	SendPasswordReset(ctx context.Context, username string) error

	CreateGroup(ctx context.Context, group authelia.Group) error
	DeleteGroup(ctx context.Context, name string) error
	SetGroupMembers(ctx context.Context, name string, members []string) error

	CreateRule(ctx context.Context, rule authelia.AccessRule) error
	UpdateRule(ctx context.Context, rule authelia.AccessRule) error
	DeleteRule(ctx context.Context, id string) error
	MoveRule(ctx context.Context, id string, delta int) error
	CheckPolicy(ctx context.Context, req authelia.PolicyCheckRequest) (authelia.PolicyCheckResult, error)

	CreateOIDCClient(ctx context.Context, client authelia.OIDCClient) error
	UpdateOIDCClient(ctx context.Context, client authelia.OIDCClient) error
	DeleteOIDCClient(ctx context.Context, clientID string) error
	RotateOIDCClientSecret(ctx context.Context, clientID string) (string, error)
	SetOIDCClientScopes(ctx context.Context, clientID string, scopes []string) error
	SetOIDCClientGrants(ctx context.Context, clientID string, grants []string) error

	RevokeSession(ctx context.Context, id string) error
	RevokeUserSessions(ctx context.Context, username string) error
	DeleteTOTP(ctx context.Context, username string) error
	RenameWebAuthn(ctx context.Context, id, description string) error
	DeleteWebAuthn(ctx context.Context, id string) error
	RegenerateRecoveryCodes(ctx context.Context, username string) (authelia.RecoveryCodesStatus, []string, error)
	AddBan(ctx context.Context, ban authelia.RegulationBan) error
	RevokeBan(ctx context.Context, id string) error
	UnlinkExternalIdentity(ctx context.Context, id string) error
	UpdateSelfProfile(ctx context.Context, preferred2FA, locale string) error
	ChangeOwnPassword(ctx context.Context, oldPass, newPass string) error
	RegisterTOTP(ctx context.Context, username string) (string, error)
	SelectDuoDevice(ctx context.Context, device string) error
	SignOutAllOwnSessions(ctx context.Context) error

	ValidateConfig(ctx context.Context) ([]authelia.ValidationIssue, error)
	CheckHealth(ctx context.Context) (authelia.HealthStatus, error)
}

// DemoBackend is a thread-safe, mutex-guarded in-memory [Backend] seeded with
// [demoSnapshot] for zero-setup exploration and deterministic unit testing.
type DemoBackend struct {
	mu      sync.RWMutex
	snap    authelia.Snapshot
	nextSeq int
}

// NewDemoBackend returns a new [DemoBackend] loaded with realistic demo data.
func NewDemoBackend() *DemoBackend {
	return &DemoBackend{
		snap:    demoSnapshot(),
		nextSeq: 100,
	}
}

func cloneSnapshot(s authelia.Snapshot) authelia.Snapshot {
	out := s
	out.Users = make([]authelia.User, len(s.Users))
	for i, u := range s.Users {
		u.Groups = slices.Clone(u.Groups)
		out.Users[i] = u
	}
	out.Groups = make([]authelia.Group, len(s.Groups))
	for i, g := range s.Groups {
		g.Members = slices.Clone(g.Members)
		out.Groups[i] = g
	}
	out.Rules = make([]authelia.AccessRule, len(s.Rules))
	for i, r := range s.Rules {
		r.Domains = slices.Clone(r.Domains)
		r.Subjects = slices.Clone(r.Subjects)
		r.Networks = slices.Clone(r.Networks)
		r.Resources = slices.Clone(r.Resources)
		r.Methods = slices.Clone(r.Methods)
		r.Query = slices.Clone(r.Query)
		out.Rules[i] = r
	}
	out.OIDCClients = make([]authelia.OIDCClient, len(s.OIDCClients))
	for i, c := range s.OIDCClients {
		c.RedirectURIs = slices.Clone(c.RedirectURIs)
		c.Scopes = slices.Clone(c.Scopes)
		c.GrantTypes = slices.Clone(c.GrantTypes)
		out.OIDCClients[i] = c
	}
	out.Sessions = slices.Clone(s.Sessions)
	out.TOTPConfigs = slices.Clone(s.TOTPConfigs)
	out.WebAuthn = slices.Clone(s.WebAuthn)
	out.RecoveryCodes = slices.Clone(s.RecoveryCodes)
	out.ExternalLinks = slices.Clone(s.ExternalLinks)
	out.RegulationBans = slices.Clone(s.RegulationBans)
	out.ConfigSections = make([]authelia.ConfigSection, len(s.ConfigSections))
	for i, sec := range s.ConfigSections {
		sec.Fields = slices.Clone(sec.Fields)
		out.ConfigSections[i] = sec
	}
	out.Health.Providers = slices.Clone(s.Health.Providers)
	out.LastValidation = slices.Clone(s.LastValidation)
	return out
}

// Snapshot returns a deep copy of the current in-memory state.
func (d *DemoBackend) Snapshot(_ context.Context) (authelia.Snapshot, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return cloneSnapshot(d.snap), nil
}

// CreateUser adds a user to the in-memory store.
func (d *DemoBackend) CreateUser(_ context.Context, user authelia.User) error {
	if err := authelia.ValidateUsername(user.Username); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, existing := range d.snap.Users {
		if existing.Username == user.Username {
			return fmt.Errorf("user %q already exists", user.Username)
		}
	}
	user.Groups = slices.Clone(user.Groups)
	d.snap.Users = append(d.snap.Users, user)
	d.syncGroupMembersFromUserLocked(user.Username, user.Groups)
	return nil
}

// UpdateUser replaces mutable fields of an existing user.
func (d *DemoBackend) UpdateUser(_ context.Context, user authelia.User) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, existing := range d.snap.Users {
		if existing.Username == user.Username {
			existing.DisplayName = user.DisplayName
			existing.Email = user.Email
			existing.Disabled = user.Disabled
			if user.Preferred2FA != "" {
				existing.Preferred2FA = user.Preferred2FA
			}
			if user.Locale != "" {
				existing.Locale = user.Locale
			}
			d.snap.Users[i] = existing
			return nil
		}
	}
	return fmt.Errorf("user %q not found", user.Username)
}

// DeleteUser removes a user and scrubs references from groups and sessions.
func (d *DemoBackend) DeleteUser(_ context.Context, username string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.Users, func(u authelia.User) bool { return u.Username == username })
	if idx < 0 {
		return fmt.Errorf("user %q not found", username)
	}
	d.snap.Users = slices.Delete(d.snap.Users, idx, idx+1)
	d.syncGroupMembersFromUserLocked(username, nil)
	d.snap.Sessions = slices.DeleteFunc(d.snap.Sessions, func(s authelia.SessionRecord) bool { return s.Username == username })
	return nil
}

// SetUserGroups replaces a user's group memberships and updates [Group.Members].
func (d *DemoBackend) SetUserGroups(_ context.Context, username string, groups []string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.Users, func(u authelia.User) bool { return u.Username == username })
	if idx < 0 {
		return fmt.Errorf("user %q not found", username)
	}
	clean := dedupeSorted(groups)
	d.snap.Users[idx].Groups = clean
	d.syncGroupMembersFromUserLocked(username, clean)
	return nil
}

// SetUserPassword updates password metadata on DemoBackend without storing or
// logging the plaintext password.
func (d *DemoBackend) SetUserPassword(_ context.Context, username, newPassword, scheme string) error {
	if len(newPassword) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	if scheme == "" {
		scheme = "argon2id"
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.Users, func(u authelia.User) bool { return u.Username == username })
	if idx < 0 {
		return fmt.Errorf("user %q not found", username)
	}
	d.snap.Users[idx].PasswordSet = true
	d.snap.Users[idx].PasswordScheme = scheme
	return nil
}

// SendPasswordReset validates username exists in DemoBackend.
func (d *DemoBackend) SendPasswordReset(_ context.Context, username string) error {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if !slices.ContainsFunc(d.snap.Users, func(u authelia.User) bool { return u.Username == username }) {
		return fmt.Errorf("user %q not found", username)
	}
	return nil
}

func (d *DemoBackend) syncGroupMembersFromUserLocked(username string, groups []string) {
	want := make(map[string]bool, len(groups))
	for _, g := range groups {
		want[g] = true
	}
	for i := range d.snap.Groups {
		g := &d.snap.Groups[i]
		has := slices.Contains(g.Members, username)
		if want[g.Name] && !has {
			g.Members = append(g.Members, username)
			slices.Sort(g.Members)
		} else if !want[g.Name] && has {
			g.Members = slices.DeleteFunc(g.Members, func(m string) bool { return m == username })
		}
	}
}

// CreateGroup adds a new group.
func (d *DemoBackend) CreateGroup(_ context.Context, group authelia.Group) error {
	if err := authelia.ValidateGroupName(group.Name); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, g := range d.snap.Groups {
		if g.Name == group.Name {
			return fmt.Errorf("group %q already exists", group.Name)
		}
	}
	group.Members = dedupeSorted(group.Members)
	d.snap.Groups = append(d.snap.Groups, group)
	return nil
}

// DeleteGroup removes a non-builtin group and strips it from users.
func (d *DemoBackend) DeleteGroup(_ context.Context, name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.Groups, func(g authelia.Group) bool { return g.Name == name })
	if idx < 0 {
		return fmt.Errorf("group %q not found", name)
	}
	if d.snap.Groups[idx].Builtin {
		return fmt.Errorf("cannot delete built-in group %q", name)
	}
	d.snap.Groups = slices.Delete(d.snap.Groups, idx, idx+1)
	for i := range d.snap.Users {
		d.snap.Users[i].Groups = slices.DeleteFunc(d.snap.Users[i].Groups, func(g string) bool { return g == name })
	}
	return nil
}

// SetGroupMembers updates a group's member list and keeps [User.Groups] synced.
func (d *DemoBackend) SetGroupMembers(_ context.Context, name string, members []string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.Groups, func(g authelia.Group) bool { return g.Name == name })
	if idx < 0 {
		return fmt.Errorf("group %q not found", name)
	}
	clean := dedupeSorted(members)
	d.snap.Groups[idx].Members = clean
	want := make(map[string]bool, len(clean))
	for _, u := range clean {
		want[u] = true
	}
	for i := range d.snap.Users {
		u := &d.snap.Users[i]
		has := slices.Contains(u.Groups, name)
		if want[u.Username] && !has {
			u.Groups = append(u.Groups, name)
			slices.Sort(u.Groups)
		} else if !want[u.Username] && has {
			u.Groups = slices.DeleteFunc(u.Groups, func(g string) bool { return g == name })
		}
	}
	return nil
}

// CreateRule appends a validated access control rule.
func (d *DemoBackend) CreateRule(_ context.Context, rule authelia.AccessRule) error {
	if err := authelia.ValidateAccessRule(rule); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if rule.ID == "" {
		d.nextSeq++
		rule.ID = fmt.Sprintf("rule-%d", d.nextSeq)
	}
	d.snap.Rules = append(d.snap.Rules, rule)
	return nil
}

// UpdateRule updates an existing access control rule in place.
func (d *DemoBackend) UpdateRule(_ context.Context, rule authelia.AccessRule) error {
	if err := authelia.ValidateAccessRule(rule); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.Rules, func(r authelia.AccessRule) bool { return r.ID == rule.ID })
	if idx < 0 {
		return fmt.Errorf("rule %q not found", rule.ID)
	}
	d.snap.Rules[idx] = rule
	return nil
}

// DeleteRule removes an access control rule by ID.
func (d *DemoBackend) DeleteRule(_ context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.Rules, func(r authelia.AccessRule) bool { return r.ID == id })
	if idx < 0 {
		return fmt.Errorf("rule %q not found", id)
	}
	d.snap.Rules = slices.Delete(d.snap.Rules, idx, idx+1)
	return nil
}

// MoveRule reorders a rule up (delta < 0) or down (delta > 0).
func (d *DemoBackend) MoveRule(_ context.Context, id string, delta int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.Rules, func(r authelia.AccessRule) bool { return r.ID == id })
	if idx < 0 {
		return fmt.Errorf("rule %q not found", id)
	}
	target := idx + delta
	if target < 0 || target >= len(d.snap.Rules) {
		return nil
	}
	d.snap.Rules[idx], d.snap.Rules[target] = d.snap.Rules[target], d.snap.Rules[idx]
	return nil
}

// CheckPolicy evaluates req against the current rule set.
func (d *DemoBackend) CheckPolicy(_ context.Context, req authelia.PolicyCheckRequest) (authelia.PolicyCheckResult, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if len(req.Groups) == 0 && req.Username != "" {
		for _, u := range d.snap.Users {
			if u.Username == req.Username {
				req.Groups = slices.Clone(u.Groups)
				break
			}
		}
	}
	return authelia.EvaluatePolicy(d.snap.Server.DefaultPolicy, d.snap.Rules, req), nil
}

// CreateOIDCClient registers a validated OIDC client.
func (d *DemoBackend) CreateOIDCClient(_ context.Context, client authelia.OIDCClient) error {
	if err := authelia.ValidateOIDCClient(client); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, existing := range d.snap.OIDCClients {
		if existing.ClientID == client.ClientID {
			return fmt.Errorf("oidc client %q already exists", client.ClientID)
		}
	}
	d.snap.OIDCClients = append(d.snap.OIDCClients, client)
	return nil
}

// UpdateOIDCClient modifies an existing OIDC client.
func (d *DemoBackend) UpdateOIDCClient(_ context.Context, client authelia.OIDCClient) error {
	if err := authelia.ValidateOIDCClient(client); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.OIDCClients, func(c authelia.OIDCClient) bool { return c.ClientID == client.ClientID })
	if idx < 0 {
		return fmt.Errorf("oidc client %q not found", client.ClientID)
	}
	d.snap.OIDCClients[idx] = client
	return nil
}

// DeleteOIDCClient removes an OIDC client by ID.
func (d *DemoBackend) DeleteOIDCClient(_ context.Context, clientID string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.OIDCClients, func(c authelia.OIDCClient) bool { return c.ClientID == clientID })
	if idx < 0 {
		return fmt.Errorf("oidc client %q not found", clientID)
	}
	d.snap.OIDCClients = slices.Delete(d.snap.OIDCClients, idx, idx+1)
	return nil
}

// RotateOIDCClientSecret generates a one-time secret for a confidential client.
func (d *DemoBackend) RotateOIDCClientSecret(_ context.Context, clientID string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.OIDCClients, func(c authelia.OIDCClient) bool { return c.ClientID == clientID })
	if idx < 0 {
		return "", fmt.Errorf("oidc client %q not found", clientID)
	}
	if d.snap.OIDCClients[idx].Public {
		return "", fmt.Errorf("public client %q cannot have a client_secret", clientID)
	}
	plain, _, err := authelia.GenerateClientSecret(32)
	if err != nil {
		return "", err
	}
	d.snap.OIDCClients[idx].HasSecret = true
	return plain, nil
}

// SetOIDCClientScopes updates scopes for clientID.
func (d *DemoBackend) SetOIDCClientScopes(_ context.Context, clientID string, scopes []string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.OIDCClients, func(c authelia.OIDCClient) bool { return c.ClientID == clientID })
	if idx < 0 {
		return fmt.Errorf("oidc client %q not found", clientID)
	}
	d.snap.OIDCClients[idx].Scopes = dedupeSorted(scopes)
	return nil
}

// SetOIDCClientGrants updates grant_types for clientID.
func (d *DemoBackend) SetOIDCClientGrants(_ context.Context, clientID string, grants []string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	idx := slices.IndexFunc(d.snap.OIDCClients, func(c authelia.OIDCClient) bool { return c.ClientID == clientID })
	if idx < 0 {
		return fmt.Errorf("oidc client %q not found", clientID)
	}
	d.snap.OIDCClients[idx].GrantTypes = dedupeSorted(grants)
	return nil
}

// RevokeSession removes an active session record.
func (d *DemoBackend) RevokeSession(_ context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.snap.Sessions = slices.DeleteFunc(d.snap.Sessions, func(s authelia.SessionRecord) bool { return s.ID == id })
	return nil
}

// RevokeUserSessions logs out all sessions belonging to username.
func (d *DemoBackend) RevokeUserSessions(_ context.Context, username string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.snap.Sessions = slices.DeleteFunc(d.snap.Sessions, func(s authelia.SessionRecord) bool { return s.Username == username })
	return nil
}

// DeleteTOTP removes a user's TOTP registration.
func (d *DemoBackend) DeleteTOTP(_ context.Context, username string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.snap.TOTPConfigs = slices.DeleteFunc(d.snap.TOTPConfigs, func(t authelia.TOTPConfig) bool { return t.Username == username })
	for i := range d.snap.Users {
		if d.snap.Users[i].Username == username {
			d.snap.Users[i].HasTOTP = false
		}
	}
	return nil
}

// RenameWebAuthn updates a security key's description.
func (d *DemoBackend) RenameWebAuthn(_ context.Context, id, description string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := range d.snap.WebAuthn {
		if d.snap.WebAuthn[i].ID == id {
			d.snap.WebAuthn[i].Description = strings.TrimSpace(description)
			return nil
		}
	}
	return fmt.Errorf("webauthn credential %q not found", id)
}

// DeleteWebAuthn revokes a security key or passkey.
func (d *DemoBackend) DeleteWebAuthn(_ context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var owner string
	d.snap.WebAuthn = slices.DeleteFunc(d.snap.WebAuthn, func(w authelia.WebAuthnCredential) bool {
		if w.ID == id {
			owner = w.Username
			return true
		}
		return false
	})
	if owner != "" {
		for i := range d.snap.Users {
			if d.snap.Users[i].Username == owner && d.snap.Users[i].WebAuthnCount > 0 {
				d.snap.Users[i].WebAuthnCount--
			}
		}
	}
	return nil
}

// RegenerateRecoveryCodes resets recovery code inventory to 8 fresh random codes.
func (d *DemoBackend) RegenerateRecoveryCodes(_ context.Context, username string) (authelia.RecoveryCodesStatus, []string, error) {
	codes := make([]string, 8)
	var buf [4]byte
	for i := range codes {
		if _, err := rand.Read(buf[:]); err != nil {
			return authelia.RecoveryCodesStatus{}, nil, fmt.Errorf("generate recovery code: %w", err)
		}
		raw := strings.ToUpper(hex.EncodeToString(buf[:]))
		codes[i] = raw[:4] + "-" + raw[4:]
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	status := authelia.RecoveryCodesStatus{
		Username:    username,
		Total:       len(codes),
		Remaining:   len(codes),
		GeneratedAt: time.Now().UTC(),
	}
	idx := slices.IndexFunc(d.snap.RecoveryCodes, func(r authelia.RecoveryCodesStatus) bool { return r.Username == username })
	if idx >= 0 {
		d.snap.RecoveryCodes[idx] = status
	} else {
		d.snap.RecoveryCodes = append(d.snap.RecoveryCodes, status)
	}
	return status, codes, nil
}

// AddBan records a manual regulation ban.
func (d *DemoBackend) AddBan(_ context.Context, ban authelia.RegulationBan) error {
	if strings.TrimSpace(ban.Target) == "" {
		return errors.New("ban target must not be empty")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.nextSeq++
	ban.ID = fmt.Sprintf("ban-%d", d.nextSeq)
	ban.CreatedAt = time.Now().UTC()
	if ban.Source == "" {
		ban.Source = "admin"
	}
	d.snap.RegulationBans = append(d.snap.RegulationBans, ban)
	return nil
}

// RevokeBan deletes a regulation ban by ID.
func (d *DemoBackend) RevokeBan(_ context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.snap.RegulationBans = slices.DeleteFunc(d.snap.RegulationBans, func(b authelia.RegulationBan) bool { return b.ID == id })
	return nil
}

// UnlinkExternalIdentity removes an external OIDC link by ID.
func (d *DemoBackend) UnlinkExternalIdentity(_ context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.snap.ExternalLinks = slices.DeleteFunc(d.snap.ExternalLinks, func(l authelia.ExternalIdentityLink) bool { return l.ID == id })
	return nil
}

// UpdateSelfProfile updates preferred 2FA method and locale for the active user.
func (d *DemoBackend) UpdateSelfProfile(_ context.Context, preferred2FA, locale string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if preferred2FA != "" {
		d.snap.CurrentUser.Preferred2FA = preferred2FA
	}
	if locale != "" {
		d.snap.CurrentUser.Locale = locale
	}
	for i := range d.snap.Users {
		if d.snap.Users[i].Username == d.snap.CurrentUser.Username {
			d.snap.Users[i].Preferred2FA = d.snap.CurrentUser.Preferred2FA
			d.snap.Users[i].Locale = d.snap.CurrentUser.Locale
		}
	}
	return nil
}

// ChangeOwnPassword updates password metadata for the active demo user without
// storing or logging either plaintext password.
func (d *DemoBackend) ChangeOwnPassword(_ context.Context, oldPass, newPass string) error {
	if strings.TrimSpace(oldPass) == "" {
		return errors.New("current password is required")
	}
	if len(newPass) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := range d.snap.Users {
		if d.snap.Users[i].Username == d.snap.CurrentUser.Username {
			d.snap.Users[i].PasswordSet = true
		}
	}
	return nil
}

// RegisterTOTP generates a fresh random TOTP enrollment URI for username.
func (d *DemoBackend) RegisterTOTP(_ context.Context, username string) (string, error) {
	if err := authelia.ValidateUsername(username); err != nil {
		return "", err
	}
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate totp secret: %w", err)
	}
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
	uri := fmt.Sprintf("otpauth://totp/Authelia:%s?secret=%s&issuer=Authelia&algorithm=SHA1&digits=6&period=30", username, secret)

	d.mu.Lock()
	defer d.mu.Unlock()
	cfg := authelia.TOTPConfig{
		Username:  username,
		Issuer:    "Authelia",
		Algorithm: "SHA1",
		Digits:    6,
		Period:    30,
		CreatedAt: time.Now().UTC(),
	}
	idx := slices.IndexFunc(d.snap.TOTPConfigs, func(t authelia.TOTPConfig) bool { return t.Username == username })
	if idx >= 0 {
		d.snap.TOTPConfigs[idx] = cfg
	} else {
		d.snap.TOTPConfigs = append(d.snap.TOTPConfigs, cfg)
	}
	for i := range d.snap.Users {
		if d.snap.Users[i].Username == username {
			d.snap.Users[i].HasTOTP = true
		}
	}
	return uri, nil
}

// SelectDuoDevice updates the preferred Duo Push device for the active user.
func (d *DemoBackend) SelectDuoDevice(_ context.Context, device string) error {
	device = strings.TrimSpace(device)
	if device == "" {
		return errors.New("duo device must not be empty")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.snap.CurrentUser.DuoDeviceSelected = device
	return nil
}

// SignOutAllOwnSessions revokes all active sessions owned by the current user.
func (d *DemoBackend) SignOutAllOwnSessions(_ context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	user := d.snap.CurrentUser.Username
	d.snap.Sessions = slices.DeleteFunc(d.snap.Sessions, func(s authelia.SessionRecord) bool {
		return s.Username == user
	})
	return nil
}

// ValidateConfig runs structural validation against the in-memory snapshot.
func (d *DemoBackend) ValidateConfig(_ context.Context) ([]authelia.ValidationIssue, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	issues := authelia.ValidateSnapshot(d.snap)
	d.snap.LastValidation = issues
	return slices.Clone(issues), nil
}

// CheckHealth refreshes the health timestamp in demo mode.
func (d *DemoBackend) CheckHealth(_ context.Context) (authelia.HealthStatus, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.snap.Health.CheckedAt = time.Now().UTC()
	out := d.snap.Health
	out.Providers = slices.Clone(out.Providers)
	return out, nil
}

func dedupeSorted(vals []string) []string {
	if len(vals) == 0 {
		return nil
	}
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	slices.Sort(out)
	return out
}

// LiveBackend connects the TUI to a real Authelia server and/or local YAML
// configuration files.
type LiveBackend struct {
	mu          sync.RWMutex
	client      *authelia.Client
	configPath  string
	usersFile   string
	usersStore  *authelia.UsersFileStore
	configStore *authelia.ConfigFileStore
	cli         *authelia.CLIRunner
}

func (l *LiveBackend) getUsersStore() *authelia.UsersFileStore {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.usersStore
}

func (l *LiveBackend) setUsersStoreIfUnset(path string) *authelia.UsersFileStore {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.usersStore == nil && path != "" {
		l.usersFile = path
		l.usersStore = authelia.NewUsersFileStore(path)
	}
	return l.usersStore
}

// NewLiveBackend constructs a [LiveBackend] backed by client and optional YAML paths.
func NewLiveBackend(client *authelia.Client, configPath, usersFile string) *LiveBackend {
	var usersStore *authelia.UsersFileStore
	if usersFile != "" {
		usersStore = authelia.NewUsersFileStore(usersFile)
	}
	var configStore *authelia.ConfigFileStore
	if configPath != "" {
		configStore = authelia.NewConfigFileStore(configPath)
	}
	return &LiveBackend{
		client:      client,
		configPath:  configPath,
		usersFile:   usersFile,
		usersStore:  usersStore,
		configStore: configStore,
		cli:         authelia.NewCLIRunner(""),
	}
}

// SetCLI configures the authelia binary path used for optional CLI validation
// and policy checks.
func (l *LiveBackend) SetCLI(bin string) {
	l.cli = authelia.NewCLIRunner(bin)
}

// Snapshot reads live health/state, self-service metadata, CLI storage info, and
// any configured YAML files.
func (l *LiveBackend) Snapshot(ctx context.Context) (authelia.Snapshot, error) {
	snap := authelia.Snapshot{
		Server: authelia.ServerInfo{
			DefaultPolicy: "deny",
		},
	}
	if l.client != nil {
		snap.Server.URL = l.client.BaseURL()
		snap.Server.AdminURL = l.client.AdminURL()
		if h, err := l.client.CheckHealthVerbose(ctx); err == nil {
			snap.Health = h
		}
		if pcfg, err := l.client.GetConfiguration(ctx); err == nil {
			snap.Server.PasswordChangeOff = pcfg.PasswordChangeDisabled
			snap.Server.PasswordResetOff = pcfg.PasswordResetDisabled
			snap.Server.RecoveryCodesOff = pcfg.RecoveryCodesDisabled
		}
		if info, err := l.client.GetUserInfo(ctx); err == nil {
			snap.CurrentUser.DisplayName = info.DisplayName
			if len(info.Emails) > 0 {
				snap.CurrentUser.Email = info.Emails[0]
			}
			snap.CurrentUser.Preferred2FA = info.Method
		}
		if totp, err := l.client.GetTOTP(ctx); err == nil && totp.Username != "" {
			snap.TOTPConfigs = []authelia.TOTPConfig{totp}
		}
		if creds, err := l.client.ListWebAuthnCredentials(ctx); err == nil {
			snap.WebAuthn = creds
		}
		if rc, err := l.client.GetRecoveryCodesStatus(ctx); err == nil && rc.Total > 0 {
			snap.RecoveryCodes = []authelia.RecoveryCodesStatus{rc}
		}
		if links, err := l.client.ListExternalIdentityLinks(ctx); err == nil {
			snap.ExternalLinks = links
		}
	}
	if l.configPath != "" {
		sum, err := authelia.LoadConfigSummary(ctx, l.configPath)
		if err != nil {
			return snap, err
		}
		snap.Server.DefaultPolicy = sum.DefaultPolicy
		snap.Rules = sum.Rules
		snap.OIDCClients = sum.OIDCClients
		snap.ConfigSections = sum.Sections
		if sum.UsersFilePath != "" {
			l.setUsersStoreIfUnset(sum.UsersFilePath)
		}
		if l.cli != nil && l.cli.Available() {
			cliCtx, cliCancel := context.WithTimeout(ctx, 3*time.Second)
			if bans, err := l.cli.BansList(cliCtx, l.configPath); err == nil {
				snap.RegulationBans = bans
			}
			if schema, err := l.cli.SchemaInfo(cliCtx, l.configPath); err == nil {
				snap.Server.SchemaVersion = schema
				snap.Server.AuthLogEntriesCount = authelia.ParseAuthLogCount(schema)
			}
			cliCancel()
		}
	}
	if us := l.getUsersStore(); us != nil {
		users, err := us.ListUsers(ctx)
		if err != nil {
			return snap, err
		}
		groups, err := us.ListGroups(ctx)
		if err != nil {
			return snap, err
		}
		snap.Users = users
		snap.Groups = groups
	} else if l.client != nil {
		if users, err := l.client.AdminListUsers(ctx); err == nil {
			snap.Users = users
			snap.Server.AdminAPIEnabled = true
			snap.Server.UserMgmtEnabled = true
		}
		if groups, err := l.client.AdminListGroups(ctx); err == nil {
			snap.Groups = groups
			snap.Server.GroupMgmtEnabled = true
		}
	}
	return snap, nil
}

// CreateUser writes a new user via [UsersFileStore] or the Admin API.
func (l *LiveBackend) CreateUser(ctx context.Context, user authelia.User) error {
	if us := l.getUsersStore(); us != nil {
		return us.CreateUser(ctx, user)
	}
	if l.client != nil {
		return l.client.AdminCreateUser(ctx, user, "")
	}
	return errors.New("configure users_file or admin server url to create users")
}

// UpdateUser updates metadata via [UsersFileStore] preserving existing digests.
func (l *LiveBackend) UpdateUser(ctx context.Context, user authelia.User) error {
	if us := l.getUsersStore(); us != nil {
		return us.UpdateUser(ctx, user)
	}
	return errors.New("users_file is required to update user metadata")
}

// DeleteUser removes username via [UsersFileStore] or the Admin API.
func (l *LiveBackend) DeleteUser(ctx context.Context, username string) error {
	if us := l.getUsersStore(); us != nil {
		return us.DeleteUser(ctx, username)
	}
	if l.client != nil {
		return l.client.AdminDeleteUser(ctx, username)
	}
	return errors.New("configure users_file or admin server url to delete users")
}

// SetUserGroups updates group memberships in [UsersFileStore].
func (l *LiveBackend) SetUserGroups(ctx context.Context, username string, groups []string) error {
	if us := l.getUsersStore(); us != nil {
		return us.SetUserGroups(ctx, username, groups)
	}
	return errors.New("users_file is required to update group memberships")
}

// SetUserPassword hashes and stores a password via [UsersFileStore] or Admin API.
func (l *LiveBackend) SetUserPassword(ctx context.Context, username, newPassword, scheme string) error {
	if us := l.getUsersStore(); us != nil {
		return us.SetPassword(ctx, username, newPassword, scheme)
	}
	if l.client != nil {
		return l.client.AdminChangePassword(ctx, username, newPassword)
	}
	return errors.New("configure users_file or admin server url to set passwords")
}

// SendPasswordReset triggers an email password reset via the Admin API.
func (l *LiveBackend) SendPasswordReset(ctx context.Context, username string) error {
	if l.client != nil {
		return l.client.AdminResetPassword(ctx, username)
	}
	return errors.New("live server url with admin API is required to send password resets")
}

// CreateGroup creates a group via the Admin API when connected.
func (l *LiveBackend) CreateGroup(ctx context.Context, group authelia.Group) error {
	if l.client != nil {
		return l.client.AdminCreateGroup(ctx, group.Name)
	}
	return errors.New("file backend groups are derived from user memberships — assign the group to a user")
}

// DeleteGroup removes a group via [UsersFileStore] or the Admin API.
func (l *LiveBackend) DeleteGroup(ctx context.Context, name string) error {
	if us := l.getUsersStore(); us != nil {
		return us.DeleteGroup(ctx, name)
	}
	if l.client != nil {
		return l.client.AdminDeleteGroup(ctx, name)
	}
	return errors.New("configure users_file or admin server url to delete groups")
}

// SetGroupMembers syncs membership in [UsersFileStore].
func (l *LiveBackend) SetGroupMembers(ctx context.Context, name string, members []string) error {
	if us := l.getUsersStore(); us != nil {
		return us.SetGroupMembers(ctx, name, members)
	}
	return errors.New("users_file is required to update group members")
}

// CreateRule appends a rule to configuration.yml via [ConfigFileStore].
func (l *LiveBackend) CreateRule(ctx context.Context, rule authelia.AccessRule) error {
	if l.configStore == nil {
		return errors.New("config_path is required to create access rules")
	}
	return l.configStore.CreateRule(ctx, rule)
}

// UpdateRule replaces an existing rule in configuration.yml via [ConfigFileStore].
func (l *LiveBackend) UpdateRule(ctx context.Context, rule authelia.AccessRule) error {
	if l.configStore == nil {
		return errors.New("config_path is required to edit access rules")
	}
	return l.configStore.UpdateRule(ctx, rule)
}

// DeleteRule removes a rule from configuration.yml via [ConfigFileStore].
func (l *LiveBackend) DeleteRule(ctx context.Context, id string) error {
	if l.configStore == nil {
		return errors.New("config_path is required to delete access rules")
	}
	return l.configStore.DeleteRule(ctx, id)
}

// MoveRule reorders a rule in configuration.yml via [ConfigFileStore].
func (l *LiveBackend) MoveRule(ctx context.Context, id string, delta int) error {
	if l.configStore == nil {
		return errors.New("config_path is required to reorder access rules")
	}
	return l.configStore.MoveRule(ctx, id, delta)
}

// CheckPolicy evaluates req via the authelia CLI when available, falling back
// to [authelia.EvaluatePolicy] against configuration.yml.
func (l *LiveBackend) CheckPolicy(ctx context.Context, req authelia.PolicyCheckRequest) (authelia.PolicyCheckResult, error) {
	if l.configPath == "" {
		return authelia.PolicyCheckResult{}, errors.New("config_path is required for live policy checks")
	}
	if l.cli != nil && l.cli.Available() {
		if res, err := l.cli.CheckPolicy(ctx, l.configPath, req); err == nil {
			return res, nil
		}
	}
	sum, err := authelia.LoadConfigSummary(ctx, l.configPath)
	if err != nil {
		return authelia.PolicyCheckResult{}, err
	}
	return authelia.EvaluatePolicy(sum.DefaultPolicy, sum.Rules, req), nil
}

// CreateOIDCClient appends a validated OIDC client to configuration.yml.
func (l *LiveBackend) CreateOIDCClient(ctx context.Context, client authelia.OIDCClient) error {
	if l.configStore == nil {
		return errors.New("config_path is required to create OIDC clients")
	}
	return l.configStore.CreateOIDCClient(ctx, client)
}

// UpdateOIDCClient updates an OIDC client preserving its client_secret digest.
func (l *LiveBackend) UpdateOIDCClient(ctx context.Context, client authelia.OIDCClient) error {
	if l.configStore == nil {
		return errors.New("config_path is required to update OIDC clients")
	}
	return l.configStore.UpdateOIDCClient(ctx, client)
}

// DeleteOIDCClient removes an OIDC client from configuration.yml.
func (l *LiveBackend) DeleteOIDCClient(ctx context.Context, clientID string) error {
	if l.configStore == nil {
		return errors.New("config_path is required to delete OIDC clients")
	}
	return l.configStore.DeleteOIDCClient(ctx, clientID)
}

// RotateOIDCClientSecret rotates a confidential client secret in configuration.yml.
func (l *LiveBackend) RotateOIDCClientSecret(ctx context.Context, clientID string) (string, error) {
	if l.configStore == nil {
		return "", errors.New("config_path is required to rotate OIDC client secrets")
	}
	return l.configStore.RotateOIDCClientSecret(ctx, clientID)
}

// SetOIDCClientScopes updates scopes for clientID in configuration.yml.
func (l *LiveBackend) SetOIDCClientScopes(ctx context.Context, clientID string, scopes []string) error {
	if l.configStore == nil {
		return errors.New("config_path is required to update OIDC client scopes")
	}
	sum, err := authelia.LoadConfigSummary(ctx, l.configPath)
	if err != nil {
		return err
	}
	for _, c := range sum.OIDCClients {
		if c.ClientID == clientID {
			c.Scopes = slices.Clone(scopes)
			return l.configStore.UpdateOIDCClient(ctx, c)
		}
	}
	return fmt.Errorf("oidc client %q not found", clientID)
}

// SetOIDCClientGrants updates grant types for clientID in configuration.yml.
func (l *LiveBackend) SetOIDCClientGrants(ctx context.Context, clientID string, grants []string) error {
	if l.configStore == nil {
		return errors.New("config_path is required to update OIDC client grants")
	}
	sum, err := authelia.LoadConfigSummary(ctx, l.configPath)
	if err != nil {
		return err
	}
	for _, c := range sum.OIDCClients {
		if c.ClientID == clientID {
			c.GrantTypes = slices.Clone(grants)
			return l.configStore.UpdateOIDCClient(ctx, c)
		}
	}
	return fmt.Errorf("oidc client %q not found", clientID)
}

// RevokeSession revokes an active session owned by the signed-in user.
func (l *LiveBackend) RevokeSession(ctx context.Context, id string) error {
	if l.client == nil {
		return errors.New("live server url is required to revoke sessions")
	}
	return l.client.RevokeOwnSession(ctx, id)
}

// RevokeUserSessions logs out all sessions for username via the Admin API.
func (l *LiveBackend) RevokeUserSessions(ctx context.Context, username string) error {
	if l.client == nil {
		return errors.New("live server url with admin API is required to revoke user sessions")
	}
	return l.client.AdminLogoutUser(ctx, username)
}

// DeleteTOTP removes a user's TOTP config via the authelia CLI or self-service API.
func (l *LiveBackend) DeleteTOTP(ctx context.Context, username string) error {
	if l.configPath != "" && l.cli != nil && l.cli.Available() && username != "" {
		return l.cli.TOTPDelete(ctx, l.configPath, username)
	}
	if l.client != nil {
		return l.client.DeleteTOTP(ctx)
	}
	return errors.New("configure live server url or authelia CLI with config_path to delete TOTP")
}

// RenameWebAuthn updates a security key description via the self-service API.
func (l *LiveBackend) RenameWebAuthn(ctx context.Context, id, description string) error {
	if l.client == nil {
		return errors.New("live server url is required to rename WebAuthn credentials")
	}
	return l.client.RenameWebAuthnCredential(ctx, id, description)
}

// DeleteWebAuthn revokes a security key via the self-service API or CLI.
func (l *LiveBackend) DeleteWebAuthn(ctx context.Context, id string) error {
	if l.client != nil {
		return l.client.DeleteWebAuthnCredential(ctx, id)
	}
	if l.configPath != "" && l.cli != nil && l.cli.Available() {
		return l.cli.WebAuthnDelete(ctx, l.configPath, id)
	}
	return errors.New("configure live server url or authelia CLI with config_path to delete WebAuthn credentials")
}

// RegenerateRecoveryCodes replaces recovery codes via the self-service API and
// returns the one-time plaintext codes.
func (l *LiveBackend) RegenerateRecoveryCodes(ctx context.Context, _ string) (authelia.RecoveryCodesStatus, []string, error) {
	if l.client == nil {
		return authelia.RecoveryCodesStatus{}, nil, errors.New("live server url is required to regenerate recovery codes")
	}
	return l.client.GenerateRecoveryCodes(ctx)
}

// AddBan adds a regulation ban via `authelia storage bans`.
func (l *LiveBackend) AddBan(ctx context.Context, ban authelia.RegulationBan) error {
	if l.configPath == "" || l.cli == nil || !l.cli.Available() {
		return errors.New("authelia CLI and config_path are required to add regulation bans")
	}
	return l.cli.BanAdd(ctx, l.configPath, ban)
}

// RevokeBan removes a regulation ban via `authelia storage bans revoke`.
func (l *LiveBackend) RevokeBan(ctx context.Context, id string) error {
	if l.configPath == "" || l.cli == nil || !l.cli.Available() {
		return errors.New("authelia CLI and config_path are required to revoke regulation bans")
	}
	return l.cli.BanRevoke(ctx, l.configPath, id)
}

// UnlinkExternalIdentity disconnects an external OIDC identity link.
func (l *LiveBackend) UnlinkExternalIdentity(ctx context.Context, id string) error {
	if l.client == nil {
		return errors.New("live server url is required to unlink external identities")
	}
	return l.client.DeleteExternalIdentityLink(ctx, id)
}

// UpdateSelfProfile updates preferred 2FA method via the self-service API.
func (l *LiveBackend) UpdateSelfProfile(ctx context.Context, preferred2FA, _ string) error {
	if l.client == nil {
		return errors.New("live server url is required to update account preferences")
	}
	if preferred2FA == "" {
		return nil
	}
	return l.client.SetPreferred2FA(ctx, preferred2FA)
}

// ChangeOwnPassword updates the signed-in user's password via the portal API.
func (l *LiveBackend) ChangeOwnPassword(ctx context.Context, oldPass, newPass string) error {
	if l.client == nil {
		return errors.New("live server url is required to change your password")
	}
	return l.client.ChangeOwnPassword(ctx, oldPass, newPass)
}

// RegisterTOTP enrolls TOTP via `authelia storage user totp generate` or the
// self-service portal API and returns the one-time otpauth:// URI.
func (l *LiveBackend) RegisterTOTP(ctx context.Context, username string) (string, error) {
	if l.configPath != "" && l.cli != nil && l.cli.Available() && username != "" {
		return l.cli.TOTPGenerate(ctx, l.configPath, username)
	}
	if l.client != nil {
		return l.client.StartTOTPRegister(ctx)
	}
	return "", errors.New("configure live server url or authelia CLI with config_path to register TOTP")
}

// SelectDuoDevice sets the preferred Duo Push device via the self-service API.
func (l *LiveBackend) SelectDuoDevice(ctx context.Context, device string) error {
	if l.client == nil {
		return errors.New("live server url is required to select a Duo device")
	}
	return l.client.SetDuoDevice(ctx, device)
}

// SignOutAllOwnSessions revokes all active sessions for the signed-in user.
func (l *LiveBackend) SignOutAllOwnSessions(ctx context.Context) error {
	if l.client == nil {
		return errors.New("live server url is required to sign out all sessions")
	}
	return l.client.LogoutOwnSessions(ctx)
}

// ValidateConfig combines structural validation with `authelia config validate`
// when the CLI binary is available.
func (l *LiveBackend) ValidateConfig(ctx context.Context) ([]authelia.ValidationIssue, error) {
	snap, err := l.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	issues := authelia.ValidateSnapshot(snap)
	if l.configPath != "" && l.cli != nil && l.cli.Available() {
		cliIssues, cliErr := l.cli.ValidateConfig(ctx, l.configPath)
		if cliErr == nil {
			issues = append(issues, cliIssues...)
		}
	}
	return issues, nil
}

// CheckHealth probes the configured live Authelia HTTP server.
func (l *LiveBackend) CheckHealth(ctx context.Context) (authelia.HealthStatus, error) {
	if l.client == nil {
		return authelia.HealthStatus{}, errors.New("no live server URL configured")
	}
	return l.client.CheckHealthVerbose(ctx)
}
