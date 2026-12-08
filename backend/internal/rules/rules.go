// Package rules evaluates conditional responses for webhook endpoints.
package rules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// Limits keep rule evaluation cheap on the ingest hot path.
const (
	MaxRules       = 20
	MaxConditions  = 10
	MaxValueLength = 500
	MaxRegexLength = 200
)

// Fields a condition can inspect.
const (
	FieldMethod = "method"
	FieldPath   = "path"
	FieldHeader = "header"
	FieldQuery  = "query"
	FieldBody   = "body"
	FieldJSON   = "json" // value at a dot path in a JSON body, e.g. data.object.amount
)

// Operators.
const (
	OpEquals      = "equals"
	OpNotEquals   = "not_equals"
	OpContains    = "contains"
	OpNotContains = "not_contains"
	OpStartsWith  = "starts_with"
	OpRegex       = "regex"
	OpExists      = "exists"
	OpNotExists   = "not_exists"
)

// Condition is one test against the incoming request.
type Condition struct {
	Field string `json:"field"`
	Key   string `json:"key,omitempty"` // header name, query key or JSON path
	Op    string `json:"op"`
	Value string `json:"value,omitempty"`
}

// Rule is an ordered conditional response.
type Rule struct {
	ID              uuid.UUID         `json:"id"`
	Name            string            `json:"name"`
	Enabled         bool              `json:"enabled"`
	MatchMode       string            `json:"match_mode"` // "all" or "any"
	Conditions      []Condition       `json:"conditions"`
	EveryNth        *int              `json:"every_nth"`   // match only every Nth request
	Probability     *int              `json:"probability"` // match only this % of requests
	ResponseStatus  int               `json:"response_status"`
	ResponseHeaders map[string]string `json:"response_headers"`
	ResponseBody    string            `json:"response_body"`
	ResponseDelayMS int               `json:"response_delay_ms"`
}

// UsesCounter reports whether any enabled rule needs the endpoint's request count.
func UsesCounter(rs []Rule) bool {
	for _, r := range rs {
		if r.Enabled && r.EveryNth != nil {
			return true
		}
	}
	return false
}

// Request is the part of an incoming request rules can see.
type Request struct {
	Method  string
	Path    string
	Header  http.Header
	Query   map[string][]string
	Body    []byte
	Count   int64      // 1-based request number for this endpoint (0 if unknown)
	Random  func() int // returns 0-99; injectable for tests
	jsonDoc any
	jsonErr error
	parsed  bool
}

// Match returns the first enabled rule that matches req, or nil.
func Match(rs []Rule, req *Request) *Rule {
	for i := range rs {
		if rs[i].Enabled && rs[i].matches(req) {
			return &rs[i]
		}
	}
	return nil
}

func (r *Rule) matches(req *Request) bool {
	if len(r.Conditions) > 0 {
		anyMode := r.MatchMode == "any"
		ok := !anyMode
		for _, c := range r.Conditions {
			m := c.matches(req)
			if anyMode && m {
				ok = true
				break
			}
			if !anyMode && !m {
				ok = false
				break
			}
		}
		if !ok {
			return false
		}
	}
	if r.EveryNth != nil && (req.Count <= 0 || req.Count%int64(*r.EveryNth) != 0) {
		return false
	}
	if r.Probability != nil && (req.Random == nil || req.Random() >= *r.Probability) {
		return false
	}
	return true
}

func (c Condition) matches(req *Request) bool {
	val, present := c.lookup(req)
	switch c.Op {
	case OpExists:
		return present
	case OpNotExists:
		return !present
	case OpEquals:
		return present && val == c.Value
	case OpNotEquals:
		return !present || val != c.Value
	case OpContains:
		return present && strings.Contains(val, c.Value)
	case OpNotContains:
		return !present || !strings.Contains(val, c.Value)
	case OpStartsWith:
		return present && strings.HasPrefix(val, c.Value)
	case OpRegex:
		re, err := compile(c.Value)
		return err == nil && present && re.MatchString(val)
	}
	return false
}

func (c Condition) lookup(req *Request) (string, bool) {
	switch c.Field {
	case FieldMethod:
		return req.Method, true
	case FieldPath:
		return req.Path, true
	case FieldHeader:
		vs, ok := req.Header[http.CanonicalHeaderKey(c.Key)]
		if !ok || len(vs) == 0 {
			return "", false
		}
		return strings.Join(vs, ", "), true
	case FieldQuery:
		vs, ok := req.Query[c.Key]
		if !ok || len(vs) == 0 {
			return "", false
		}
		return vs[0], true
	case FieldBody:
		return string(req.Body), len(req.Body) > 0
	case FieldJSON:
		return jsonPath(req, c.Key)
	}
	return "", false
}

// jsonPath resolves a dot path like "data.items.0.id" in the request's JSON body.
// Strings are returned raw; other values in their JSON encoding.
func jsonPath(req *Request, path string) (string, bool) {
	if !req.parsed {
		req.parsed = true
		dec := json.NewDecoder(bytes.NewReader(req.Body))
		dec.UseNumber()
		req.jsonErr = dec.Decode(&req.jsonDoc)
	}
	if req.jsonErr != nil {
		return "", false
	}
	cur := req.jsonDoc
	if path != "" {
		for _, part := range strings.Split(path, ".") {
			switch node := cur.(type) {
			case map[string]any:
				v, ok := node[part]
				if !ok {
					return "", false
				}
				cur = v
			case []any:
				i, err := strconv.Atoi(part)
				if err != nil || i < 0 || i >= len(node) {
					return "", false
				}
				cur = node[i]
			default:
				return "", false
			}
		}
	}
	switch v := cur.(type) {
	case string:
		return v, true
	case nil:
		return "null", true
	default:
		b, _ := json.Marshal(v)
		return string(b), true
	}
}

var (
	reMu    sync.Mutex
	reCache = map[string]*regexp.Regexp{}
)

func compile(pattern string) (*regexp.Regexp, error) {
	reMu.Lock()
	defer reMu.Unlock()
	if re, ok := reCache[pattern]; ok {
		return re, nil
	}
	re, err := regexp.Compile(pattern) // RE2: linear time, no catastrophic backtracking
	if err != nil {
		return nil, err
	}
	if len(reCache) > 1000 {
		reCache = map[string]*regexp.Regexp{}
	}
	reCache[pattern] = re
	return re, nil
}

var validFields = map[string]bool{FieldMethod: true, FieldPath: true, FieldHeader: true, FieldQuery: true, FieldBody: true, FieldJSON: true}
var validOps = map[string]bool{OpEquals: true, OpNotEquals: true, OpContains: true, OpNotContains: true, OpStartsWith: true, OpRegex: true, OpExists: true, OpNotExists: true}

// Validate checks a rule set and returns a user-facing message, or "".
func Validate(rs []Rule) string {
	if len(rs) > MaxRules {
		return fmt.Sprintf("at most %d rules per endpoint", MaxRules)
	}
	for i, r := range rs {
		where := fmt.Sprintf("rule %d", i+1)
		if strings.TrimSpace(r.Name) == "" || len(r.Name) > 100 {
			return where + ": name must be 1-100 characters"
		}
		if r.MatchMode != "all" && r.MatchMode != "any" {
			return where + `: match_mode must be "all" or "any"`
		}
		if len(r.Conditions) > MaxConditions {
			return fmt.Sprintf("%s: at most %d conditions", where, MaxConditions)
		}
		if len(r.Conditions) == 0 && r.EveryNth == nil && r.Probability == nil {
			return where + ": add a condition, an every-Nth trigger or a probability"
		}
		for j, c := range r.Conditions {
			cw := fmt.Sprintf("%s, condition %d", where, j+1)
			if !validFields[c.Field] {
				return cw + ": unknown field"
			}
			if !validOps[c.Op] {
				return cw + ": unknown operator"
			}
			if (c.Field == FieldHeader || c.Field == FieldQuery) && strings.TrimSpace(c.Key) == "" {
				return cw + ": a header or query name is required"
			}
			if len(c.Key) > 200 || len(c.Value) > MaxValueLength {
				return cw + ": key or value too long"
			}
			if c.Op == OpRegex {
				if len(c.Value) > MaxRegexLength {
					return cw + ": regex too long"
				}
				if _, err := regexp.Compile(c.Value); err != nil {
					return cw + ": invalid regex"
				}
			}
		}
		if r.EveryNth != nil && (*r.EveryNth < 2 || *r.EveryNth > 1000) {
			return where + ": every_nth must be between 2 and 1000"
		}
		if r.Probability != nil && (*r.Probability < 1 || *r.Probability > 99) {
			return where + ": probability must be between 1 and 99"
		}
		if r.ResponseStatus < 100 || r.ResponseStatus > 599 {
			return where + ": response_status must be between 100 and 599"
		}
		if r.ResponseDelayMS < 0 || r.ResponseDelayMS > 30000 {
			return where + ": response_delay_ms must be between 0 and 30000"
		}
		if len(r.ResponseBody) > 64<<10 {
			return where + ": response body must be at most 64 KiB"
		}
		if len(r.ResponseHeaders) > 50 {
			return where + ": too many response headers"
		}
	}
	return ""
}
