package client

import (
	"encoding/json"
	"fmt"
)

// QueryField runs query and decodes data[field] into out.
func (c *Client) QueryField(query string, vars map[string]any, field string, out any) error {
	var data map[string]json.RawMessage
	if err := c.Query(query, vars, &data); err != nil {
		return err
	}
	raw, ok := data[field]
	if !ok || string(raw) == "null" {
		return &NotFoundError{What: field}
	}
	return json.Unmarshal(raw, out)
}

// MutatePayload runs a mutation whose result is data[field] = {success, <sub>},
// fails when success is false, and decodes <sub> into out when out is not nil.
func (c *Client) MutatePayload(query string, vars map[string]any, field, sub string, out any) error {
	var data map[string]map[string]json.RawMessage
	if err := c.Mutate(query, vars, &data); err != nil {
		return err
	}
	payload, ok := data[field]
	if !ok {
		return fmt.Errorf("response has no %q", field)
	}
	if raw, ok := payload["success"]; ok {
		var success bool
		if json.Unmarshal(raw, &success) == nil && !success {
			return fmt.Errorf("%s reported success=false", field)
		}
	}
	if out == nil || sub == "" {
		return nil
	}
	raw, ok := payload[sub]
	if !ok || string(raw) == "null" {
		return fmt.Errorf("%s returned no %s", field, sub)
	}
	return json.Unmarshal(raw, out)
}

type NotFoundError struct{ What string }

func (e *NotFoundError) Error() string { return fmt.Sprintf("%s not found", e.What) }
