package authelia

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func (c *Client) adminBaseURL() string {
	if a := c.AdminURL(); a != "" {
		return a
	}
	return c.BaseURL()
}

func (c *Client) doAdminJSON(ctx context.Context, method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode admin request: %w", err)
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.adminBaseURL()+path, reader)
	if err != nil {
		return fmt.Errorf("build admin request %s %s: %w", method, path, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if csrf := c.getCSRFToken(); csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("admin request %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("read admin response %s %s: %w", method, path, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("admin %s %s returned status %d", method, path, resp.StatusCode)
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	var env struct {
		Status string          `json:"status"`
		Data   json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err == nil && len(env.Data) > 0 {
		return json.Unmarshal(env.Data, out)
	}
	return json.Unmarshal(raw, out)
}

// AdminListUsers fetches users from GET /api/admin/users.
func (c *Client) AdminListUsers(ctx context.Context) ([]User, error) {
	var users []User
	if err := c.doAdminJSON(ctx, http.MethodGet, "/api/admin/users", nil, &users); err != nil {
		return nil, err
	}
	return users, nil
}

// AdminCreateUser creates a user via POST /api/admin/users.
func (c *Client) AdminCreateUser(ctx context.Context, user User, password string) error {
	payload := map[string]any{
		"username":    user.Username,
		"displayname": user.DisplayName,
		"email":       user.Email,
		"groups":      user.Groups,
		"disabled":    user.Disabled,
	}
	if password != "" {
		payload["password"] = password
	}
	return c.doAdminJSON(ctx, http.MethodPost, "/api/admin/users", payload, nil)
}

// AdminDeleteUser deletes username via DELETE /api/admin/users/{username}.
func (c *Client) AdminDeleteUser(ctx context.Context, username string) error {
	return c.doAdminJSON(ctx, http.MethodDelete, "/api/admin/users/"+url.PathEscape(username), nil, nil)
}

// AdminChangePassword sets a user's password via POST /api/admin/users/{username}/password/change.
func (c *Client) AdminChangePassword(ctx context.Context, username, newPassword string) error {
	return c.doAdminJSON(ctx, http.MethodPost, "/api/admin/users/"+url.PathEscape(username)+"/password/change", map[string]string{
		"new_password": newPassword,
	}, nil)
}

// AdminResetPassword initiates an email password reset via POST /api/admin/users/{username}/password/reset.
func (c *Client) AdminResetPassword(ctx context.Context, username string) error {
	return c.doAdminJSON(ctx, http.MethodPost, "/api/admin/users/"+url.PathEscape(username)+"/password/reset", nil, nil)
}

// AdminLogoutUser revokes all active sessions for username via POST /api/admin/users/{username}/sessions/logout.
func (c *Client) AdminLogoutUser(ctx context.Context, username string) error {
	return c.doAdminJSON(ctx, http.MethodPost, "/api/admin/users/"+url.PathEscape(username)+"/sessions/logout", nil, nil)
}

// AdminListGroups fetches groups from GET /api/admin/groups.
func (c *Client) AdminListGroups(ctx context.Context) ([]Group, error) {
	var raw []string
	if err := c.doAdminJSON(ctx, http.MethodGet, "/api/admin/groups", nil, &raw); err != nil {
		return nil, err
	}
	out := make([]Group, 0, len(raw))
	for _, name := range raw {
		out = append(out, Group{Name: name, Builtin: name == "authelia-admin"})
	}
	return out, nil
}

// AdminCreateGroup creates a group via POST /api/admin/groups.
func (c *Client) AdminCreateGroup(ctx context.Context, name string) error {
	return c.doAdminJSON(ctx, http.MethodPost, "/api/admin/groups", map[string]string{
		"name": strings.TrimSpace(name),
	}, nil)
}

// AdminDeleteGroup deletes a group via DELETE /api/admin/groups/{group}.
func (c *Client) AdminDeleteGroup(ctx context.Context, name string) error {
	return c.doAdminJSON(ctx, http.MethodDelete, "/api/admin/groups/"+url.PathEscape(name), nil, nil)
}

// AdminUserFields retrieves field metadata from GET /api/admin/user-fields.
func (c *Client) AdminUserFields(ctx context.Context) (map[string]any, error) {
	var meta map[string]any
	if err := c.doAdminJSON(ctx, http.MethodGet, "/api/admin/user-fields", nil, &meta); err != nil {
		return nil, err
	}
	return meta, nil
}
