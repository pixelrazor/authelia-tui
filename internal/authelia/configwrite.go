package authelia

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"go.yaml.in/yaml/v4"
)

// ConfigFileStore performs mutex-guarded, comment-preserving [yaml.Node]
// updates to Authelia's configuration.yml using atomic 0600 writes.
type ConfigFileStore struct {
	mu   sync.Mutex
	path string
}

// NewConfigFileStore creates a [ConfigFileStore] targeting path.
func NewConfigFileStore(path string) *ConfigFileStore {
	return &ConfigFileStore{path: path}
}

// Path returns the configured configuration.yml path.
func (s *ConfigFileStore) Path() string {
	return s.path
}

// CreateRule appends a validated [AccessRule] under access_control.rules while
// preserving sibling sections and YAML comments.
func (s *ConfigFileStore) CreateRule(ctx context.Context, rule AccessRule) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ValidateAccessRule(rule); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readDocLocked()
	if err != nil {
		return err
	}
	rulesSeq := ensureNestedSequence(docRootMap(doc), "access_control", "rules")
	node, err := marshalToYAMLNode(rule)
	if err != nil {
		return err
	}
	rulesSeq.Content = append(rulesSeq.Content, node)
	return s.writeDocLocked(doc)
}

// UpdateRule replaces the rule identified by rule.ID ("rule-N") in place.
func (s *ConfigFileStore) UpdateRule(ctx context.Context, rule AccessRule) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ValidateAccessRule(rule); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readDocLocked()
	if err != nil {
		return err
	}
	rulesSeq := ensureNestedSequence(docRootMap(doc), "access_control", "rules")
	idx, err := ruleIndexFromID(rule.ID, len(rulesSeq.Content))
	if err != nil {
		return err
	}
	node, err := marshalToYAMLNode(rule)
	if err != nil {
		return err
	}
	rulesSeq.Content[idx] = node
	return s.writeDocLocked(doc)
}

// DeleteRule removes the rule identified by id ("rule-N").
func (s *ConfigFileStore) DeleteRule(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readDocLocked()
	if err != nil {
		return err
	}
	rulesSeq := ensureNestedSequence(docRootMap(doc), "access_control", "rules")
	idx, err := ruleIndexFromID(id, len(rulesSeq.Content))
	if err != nil {
		return err
	}
	rulesSeq.Content = append(rulesSeq.Content[:idx], rulesSeq.Content[idx+1:]...)
	return s.writeDocLocked(doc)
}

// MoveRule moves the rule identified by id up (delta < 0) or down (delta > 0).
func (s *ConfigFileStore) MoveRule(ctx context.Context, id string, delta int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readDocLocked()
	if err != nil {
		return err
	}
	rulesSeq := ensureNestedSequence(docRootMap(doc), "access_control", "rules")
	idx, err := ruleIndexFromID(id, len(rulesSeq.Content))
	if err != nil {
		return err
	}
	target := idx + delta
	if target < 0 || target >= len(rulesSeq.Content) {
		return nil
	}
	rulesSeq.Content[idx], rulesSeq.Content[target] = rulesSeq.Content[target], rulesSeq.Content[idx]
	return s.writeDocLocked(doc)
}

func (s *ConfigFileStore) readDocLocked() (*yaml.Node, error) {
	if s.path == "" {
		return nil, errors.New("config file path must not be empty")
	}
	// #nosec G304 -- path is explicitly configured by the user.
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &yaml.Node{
				Kind:    yaml.DocumentNode,
				Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}},
			}, nil
		}
		return nil, fmt.Errorf("read config file %q: %w", s.path, err)
	}
	if bytes.Contains(data, []byte("{{")) && bytes.Contains(data, []byte("}}")) {
		return nil, fmt.Errorf("parse config %q: file uses Authelia Go template syntax ({{ ... }}); in-place YAML writes are disabled to avoid corrupting templates", s.path)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse config file %q: %w", s.path, err)
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return &yaml.Node{
			Kind:    yaml.DocumentNode,
			Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}},
		}, nil
	}
	if doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("configuration.yml root must be a YAML mapping")
	}
	return &doc, nil
}

func (s *ConfigFileStore) writeDocLocked(doc *yaml.Node) error {
	data, err := yaml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("marshal config file: %w", err)
	}
	return writeFileAtomic0600(s.path, data)
}

func docRootMap(doc *yaml.Node) *yaml.Node {
	return doc.Content[0]
}

func ensureMapChild(parent *yaml.Node, key string, kind yaml.Kind, tag string) *yaml.Node {
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == key {
			child := parent.Content[i+1]
			if child.Kind == kind {
				return child
			}
			replacement := &yaml.Node{Kind: kind, Tag: tag}
			parent.Content[i+1] = replacement
			return replacement
		}
	}
	keyNode := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}
	valNode := &yaml.Node{Kind: kind, Tag: tag}
	parent.Content = append(parent.Content, keyNode, valNode)
	return valNode
}

func ensureNestedSequence(root *yaml.Node, keys ...string) *yaml.Node {
	cur := root
	for _, k := range keys[:len(keys)-1] {
		cur = ensureMapChild(cur, k, yaml.MappingNode, "!!map")
	}
	return ensureMapChild(cur, keys[len(keys)-1], yaml.SequenceNode, "!!seq")
}

func marshalToYAMLNode(v any) (*yaml.Node, error) {
	raw, err := yaml.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encode yaml entry: %w", err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("decode yaml entry node: %w", err)
	}
	if len(doc.Content) == 0 {
		return nil, errors.New("encoded yaml node was empty")
	}
	return doc.Content[0], nil
}

func ruleIndexFromID(id string, total int) (int, error) {
	numStr, ok := strings.CutPrefix(strings.TrimSpace(id), "rule-")
	if !ok {
		return 0, fmt.Errorf("rule %q not found", id)
	}
	n, err := strconv.Atoi(numStr)
	if err != nil || n < 1 || n > total {
		return 0, fmt.Errorf("rule %q not found", id)
	}
	return n - 1, nil
}

// CreateOIDCClient appends a validated [OIDCClient] under identity_providers.oidc.clients.
func (s *ConfigFileStore) CreateOIDCClient(ctx context.Context, client OIDCClient) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ValidateOIDCClient(client); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readDocLocked()
	if err != nil {
		return err
	}
	seq := ensureNestedSequence(docRootMap(doc), "identity_providers", "oidc", "clients")
	if findOIDCClientIndex(seq, client.ClientID) >= 0 {
		return fmt.Errorf("oidc client %q already exists", client.ClientID)
	}
	node, err := marshalToYAMLNode(client)
	if err != nil {
		return err
	}
	seq.Content = append(seq.Content, node)
	return s.writeDocLocked(doc)
}

// UpdateOIDCClient replaces mutable fields for client.ClientID while preserving
// any existing client_secret digest node.
func (s *ConfigFileStore) UpdateOIDCClient(ctx context.Context, client OIDCClient) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ValidateOIDCClient(client); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readDocLocked()
	if err != nil {
		return err
	}
	seq := ensureNestedSequence(docRootMap(doc), "identity_providers", "oidc", "clients")
	idx := findOIDCClientIndex(seq, client.ClientID)
	if idx < 0 {
		return fmt.Errorf("oidc client %q not found", client.ClientID)
	}
	existingSecret := getMapScalar(seq.Content[idx], "client_secret")
	node, err := marshalToYAMLNode(client)
	if err != nil {
		return err
	}
	if existingSecret != "" && !client.Public {
		setMapScalar(node, "client_secret", existingSecret)
	}
	seq.Content[idx] = node
	return s.writeDocLocked(doc)
}

// RotateOIDCClientSecret generates a new PBKDF2-SHA512 secret digest for a
// confidential client, writes it atomically to configuration.yml, and returns
// the plaintext secret once.
func (s *ConfigFileStore) RotateOIDCClientSecret(ctx context.Context, clientID string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	plain, digest, err := GenerateClientSecret(defaultSecretLen)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readDocLocked()
	if err != nil {
		return "", err
	}
	seq := ensureNestedSequence(docRootMap(doc), "identity_providers", "oidc", "clients")
	idx := findOIDCClientIndex(seq, clientID)
	if idx < 0 {
		return "", fmt.Errorf("oidc client %q not found", clientID)
	}
	if getMapScalar(seq.Content[idx], "public") == "true" {
		return "", fmt.Errorf("public client %q cannot have a client_secret", clientID)
	}
	setMapScalar(seq.Content[idx], "client_secret", digest)
	if err := s.writeDocLocked(doc); err != nil {
		return "", err
	}
	return plain, nil
}

// DeleteOIDCClient removes the client identified by clientID.
func (s *ConfigFileStore) DeleteOIDCClient(ctx context.Context, clientID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readDocLocked()
	if err != nil {
		return err
	}
	seq := ensureNestedSequence(docRootMap(doc), "identity_providers", "oidc", "clients")
	idx := findOIDCClientIndex(seq, clientID)
	if idx < 0 {
		return fmt.Errorf("oidc client %q not found", clientID)
	}
	seq.Content = append(seq.Content[:idx], seq.Content[idx+1:]...)
	return s.writeDocLocked(doc)
}

func findOIDCClientIndex(seq *yaml.Node, clientID string) int {
	for i, entry := range seq.Content {
		if entry.Kind == yaml.MappingNode && getMapScalar(entry, "client_id") == clientID {
			return i
		}
	}
	return -1
}

func getMapScalar(m *yaml.Node, key string) string {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key && m.Content[i+1].Kind == yaml.ScalarNode {
			return m.Content[i+1].Value
		}
	}
	return ""
}

func setMapScalar(m *yaml.Node, key, val string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: val}
			return
		}
	}
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: val},
	)
}
