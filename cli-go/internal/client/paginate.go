package client

import (
	"encoding/json"
	"fmt"
)

const MaxPageSize = 100

type PageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type connection struct {
	Nodes    []json.RawMessage `json:"nodes"`
	PageInfo PageInfo          `json:"pageInfo"`
}

// Paginate runs a query that declares $first: Int and $after: String and
// returns a connection at path, following cursors until limit nodes are
// collected (limit <= 0 collects every page).
func Paginate[T any](c *Client, query string, vars map[string]any, path []string, limit int) ([]T, error) {
	if vars == nil {
		vars = map[string]any{}
	}
	out := []T{}
	var after any
	for {
		first := MaxPageSize
		if limit > 0 && limit-len(out) < first {
			first = limit - len(out)
		}
		vars["first"] = first
		vars["after"] = after
		var data json.RawMessage
		if err := c.Query(query, vars, &data); err != nil {
			return nil, err
		}
		conn, err := dig(data, path)
		if err != nil {
			return nil, err
		}
		for _, raw := range conn.Nodes {
			var item T
			if err := json.Unmarshal(raw, &item); err != nil {
				return nil, fmt.Errorf("decoding item: %w", err)
			}
			out = append(out, item)
		}
		if !conn.PageInfo.HasNextPage || conn.PageInfo.EndCursor == "" || len(conn.Nodes) == 0 {
			return out, nil
		}
		if limit > 0 && len(out) >= limit {
			return out, nil
		}
		after = conn.PageInfo.EndCursor
	}
}

func dig(data json.RawMessage, path []string) (*connection, error) {
	cur := data
	for _, key := range path {
		var m map[string]json.RawMessage
		if err := json.Unmarshal(cur, &m); err != nil {
			return nil, fmt.Errorf("decoding response at %q: %w", key, err)
		}
		next, ok := m[key]
		if !ok || string(next) == "null" {
			return nil, fmt.Errorf("response has no %q (not found or no access)", key)
		}
		cur = next
	}
	var conn connection
	if err := json.Unmarshal(cur, &conn); err != nil {
		return nil, fmt.Errorf("decoding connection: %w", err)
	}
	return &conn, nil
}
