package authelia

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// EvaluatePolicy evaluates req against ordered rules using Authelia's
// first-match semantics, falling back to defaultPolicy (or "deny" if empty).
func EvaluatePolicy(defaultPolicy string, rules []AccessRule, req PolicyCheckRequest) PolicyCheckResult {
	if defaultPolicy == "" {
		defaultPolicy = "deny"
	}
	parsed, err := url.Parse(strings.TrimSpace(req.URL))
	if err != nil || parsed.Host == "" {
		return PolicyCheckResult{
			Policy:    defaultPolicy,
			RuleIndex: -1,
			Reason:    "invalid or hostless URL; falling back to default_policy",
		}
	}
	host := strings.ToLower(parsed.Hostname())
	path := parsed.EscapedPath()
	if path == "" {
		path = "/"
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = "GET"
	}
	ip := net.ParseIP(strings.TrimSpace(req.IP))

	for i, rule := range rules {
		if !matchDomains(rule.Domains, host) {
			continue
		}
		if !matchSubjects(rule.Subjects, req.Username, req.Groups) {
			continue
		}
		if !matchNetworks(rule.Networks, ip) {
			continue
		}
		if !matchResources(rule.Resources, path) {
			continue
		}
		if !matchMethods(rule.Methods, method) {
			continue
		}
		return PolicyCheckResult{
			Policy:     rule.Policy,
			Matched:    true,
			RuleIndex:  i,
			RuleID:     rule.ID,
			RuleDomain: strings.Join(rule.Domains, ", "),
			Reason:     fmt.Sprintf("matched rule #%d (%s)", i+1, strings.Join(rule.Domains, ", ")),
		}
	}

	return PolicyCheckResult{
		Policy:    defaultPolicy,
		Matched:   false,
		RuleIndex: -1,
		Reason:    fmt.Sprintf("no rule matched; applied default_policy (%s)", defaultPolicy),
	}
}

func matchDomains(patterns []string, host string) bool {
	if len(patterns) == 0 {
		return false
	}
	for _, raw := range patterns {
		pat := strings.ToLower(strings.TrimSpace(raw))
		switch {
		case pat == host:
			return true
		case strings.HasPrefix(pat, "*."):
			suffix := pat[1:] // ".example.com"
			if strings.HasSuffix(host, suffix) && len(host) > len(suffix) {
				return true
			}
		}
	}
	return false
}

func matchSubjects(subjects []string, username string, groups []string) bool {
	if len(subjects) == 0 {
		return true
	}
	for _, raw := range subjects {
		subj := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(subj, "user:"):
			if strings.TrimPrefix(subj, "user:") == username && username != "" {
				return true
			}
		case strings.HasPrefix(subj, "group:"):
			if slices.Contains(groups, strings.TrimPrefix(subj, "group:")) {
				return true
			}
		}
	}
	return false
}

func matchNetworks(networks []string, ip net.IP) bool {
	if len(networks) == 0 {
		return true
	}
	if ip == nil {
		return false
	}
	for _, raw := range networks {
		entry := strings.TrimSpace(raw)
		if _, cidr, err := net.ParseCIDR(entry); err == nil {
			if cidr.Contains(ip) {
				return true
			}
			continue
		}
		if single := net.ParseIP(entry); single != nil && single.Equal(ip) {
			return true
		}
	}
	return false
}

func matchResources(patterns []string, path string) bool {
	if len(patterns) == 0 {
		return true
	}
	for _, raw := range patterns {
		re, err := regexp.Compile(raw)
		if err != nil {
			continue
		}
		if re.MatchString(path) {
			return true
		}
	}
	return false
}

func matchMethods(methods []string, method string) bool {
	if len(methods) == 0 {
		return true
	}
	for _, m := range methods {
		if strings.EqualFold(strings.TrimSpace(m), method) {
			return true
		}
	}
	return false
}
