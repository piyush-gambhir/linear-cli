package client

import (
	"fmt"
	"regexp"
	"strings"
)

type GraphQLError struct {
	Message    string         `json:"message"`
	Path       []any          `json:"path,omitempty"`
	Extensions map[string]any `json:"extensions,omitempty"`
}

func (e GraphQLError) Code() string {
	if v, ok := e.Extensions["code"].(string); ok {
		return v
	}
	return ""
}

func (e GraphQLError) Text() string {
	if v, ok := e.Extensions["userPresentableMessage"].(string); ok && v != "" {
		return v
	}
	return e.Message
}

type APIError struct {
	StatusCode int
	Errors     []GraphQLError
	Raw        string
}

func (e *APIError) Error() string {
	var parts []string
	for _, ge := range e.Errors {
		msg := ge.Text()
		if code := ge.Code(); code != "" && !strings.Contains(msg, code) {
			msg = fmt.Sprintf("%s [%s]", msg, code)
		}
		parts = append(parts, msg)
	}
	msg := strings.Join(parts, "; ")
	if msg == "" {
		msg = e.Raw
	}
	if e.IsAuth() {
		msg += " (check your API key or run 'linear auth login')"
	}
	if scope := e.MissingScope(); scope != "" {
		msg += fmt.Sprintf(" (log in again granting it: linear auth login --scopes read,write,%s; or use an API key)", scope)
	}
	if msg == "" {
		return fmt.Sprintf("linear API error (status %d)", e.StatusCode)
	}
	if e.StatusCode == 200 || e.StatusCode == 0 {
		return "linear API error: " + msg
	}
	return fmt.Sprintf("linear API error (status %d): %s", e.StatusCode, msg)
}

func (e *APIError) IsAuth() bool {
	if e.StatusCode == 401 {
		return true
	}
	return hasCode(e.Errors, "AUTHENTICATION_ERROR")
}

func (e *APIError) IsNotFound() bool {
	for _, ge := range e.Errors {
		m := strings.ToLower(ge.Message)
		if strings.Contains(m, "entity not found") || strings.Contains(m, "could not find") || ge.Code() == "NOT_FOUND" {
			return true
		}
	}
	return false
}

func hasCode(errs []GraphQLError, code string) bool {
	for _, ge := range errs {
		if strings.EqualFold(ge.Code(), code) {
			return true
		}
	}
	return false
}

var missingScopeRe = regexp.MustCompile(`missing the required '([a-zA-Z:]+)' scope`)

// MissingScope returns the OAuth scope Linear says the token lacks, if any.
func (e *APIError) MissingScope() string {
	for _, ge := range e.Errors {
		if m := missingScopeRe.FindStringSubmatch(ge.Text()); m != nil {
			return m[1]
		}
	}
	return ""
}
