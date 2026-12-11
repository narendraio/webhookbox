package rules

import (
	"net/http"
	"testing"
)

func req() *Request {
	return &Request{
		Method: "POST",
		Path:   "/stripe/events",
		Header: http.Header{"X-Event": {"invoice.payment_failed"}, "Content-Type": {"application/json"}},
		Query:  map[string][]string{"mode": {"live"}},
		Body:   []byte(`{"type":"charge.failed","data":{"object":{"amount":4200,"paid":false,"items":[{"id":"it_1"}]}}}`),
	}
}

func ptr(n int) *int { return &n }

func TestConditions(t *testing.T) {
	cases := []struct {
		name string
		c    Condition
		want bool
	}{
		{"method equals", Condition{Field: FieldMethod, Op: OpEquals, Value: "POST"}, true},
		{"method not equals", Condition{Field: FieldMethod, Op: OpNotEquals, Value: "POST"}, false},
		{"path starts with", Condition{Field: FieldPath, Op: OpStartsWith, Value: "/stripe"}, true},
		{"header case-insensitive name", Condition{Field: FieldHeader, Key: "x-event", Op: OpContains, Value: "failed"}, true},
		{"header missing", Condition{Field: FieldHeader, Key: "X-Nope", Op: OpExists}, false},
		{"header not exists", Condition{Field: FieldHeader, Key: "X-Nope", Op: OpNotExists}, true},
		{"query", Condition{Field: FieldQuery, Key: "mode", Op: OpEquals, Value: "live"}, true},
		{"body contains", Condition{Field: FieldBody, Op: OpContains, Value: "charge.failed"}, true},
		{"json string", Condition{Field: FieldJSON, Key: "type", Op: OpEquals, Value: "charge.failed"}, true},
		{"json number", Condition{Field: FieldJSON, Key: "data.object.amount", Op: OpEquals, Value: "4200"}, true},
		{"json bool", Condition{Field: FieldJSON, Key: "data.object.paid", Op: OpEquals, Value: "false"}, true},
		{"json array index", Condition{Field: FieldJSON, Key: "data.object.items.0.id", Op: OpEquals, Value: "it_1"}, true},
		{"json missing", Condition{Field: FieldJSON, Key: "data.nope", Op: OpExists}, false},
		{"regex", Condition{Field: FieldHeader, Key: "X-Event", Op: OpRegex, Value: `^invoice\.`}, true},
		{"bad regex never matches", Condition{Field: FieldPath, Op: OpRegex, Value: `(`}, false},
	}
	for _, tc := range cases {
		if got := tc.c.matches(req()); got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}

func TestJSONOnNonJSONBody(t *testing.T) {
	r := req()
	r.Body = []byte("a=1")
	if (Condition{Field: FieldJSON, Key: "a", Op: OpExists}).matches(r) {
		t.Error("json condition matched a non-JSON body")
	}
}

func TestMatchModeAndOrder(t *testing.T) {
	failing := Condition{Field: FieldMethod, Op: OpEquals, Value: "GET"}
	passing := Condition{Field: FieldPath, Op: OpContains, Value: "stripe"}
	rs := []Rule{
		{Name: "disabled", Enabled: false, MatchMode: "all", Conditions: []Condition{passing}, ResponseStatus: 418},
		{Name: "all", Enabled: true, MatchMode: "all", Conditions: []Condition{passing, failing}, ResponseStatus: 401},
		{Name: "any", Enabled: true, MatchMode: "any", Conditions: []Condition{failing, passing}, ResponseStatus: 500},
		{Name: "later", Enabled: true, MatchMode: "all", Conditions: []Condition{passing}, ResponseStatus: 503},
	}
	m := Match(rs, req())
	if m == nil || m.Name != "any" {
		t.Fatalf("matched %+v, want rule 'any'", m)
	}
}

func TestEveryNthAndProbability(t *testing.T) {
	rs := []Rule{{Name: "third", Enabled: true, MatchMode: "all", EveryNth: ptr(3), ResponseStatus: 500}}
	var hits []int64
	for n := int64(1); n <= 9; n++ {
		r := req()
		r.Count = n
		if Match(rs, r) != nil {
			hits = append(hits, n)
		}
	}
	if len(hits) != 3 || hits[0] != 3 || hits[2] != 9 {
		t.Errorf("every 3rd matched %v", hits)
	}

	prob := []Rule{{Name: "p", Enabled: true, MatchMode: "all", Probability: ptr(30), ResponseStatus: 500}}
	r := req()
	r.Random = func() int { return 29 }
	if Match(prob, r) == nil {
		t.Error("roll 29 < 30 should match")
	}
	r.Random = func() int { return 30 }
	if Match(prob, r) != nil {
		t.Error("roll 30 should not match")
	}
}

func TestValidate(t *testing.T) {
	ok := Rule{Name: "x", MatchMode: "all", Conditions: []Condition{{Field: FieldMethod, Op: OpEquals, Value: "POST"}}, ResponseStatus: 500}
	if msg := Validate([]Rule{ok}); msg != "" {
		t.Fatalf("valid rule rejected: %s", msg)
	}
	bad := []Rule{
		{Name: "", MatchMode: "all", Conditions: ok.Conditions, ResponseStatus: 500},
		{Name: "x", MatchMode: "some", Conditions: ok.Conditions, ResponseStatus: 500},
		{Name: "x", MatchMode: "all", ResponseStatus: 500},
		{Name: "x", MatchMode: "all", Conditions: []Condition{{Field: "cookie", Op: OpEquals}}, ResponseStatus: 500},
		{Name: "x", MatchMode: "all", Conditions: []Condition{{Field: FieldHeader, Op: OpExists}}, ResponseStatus: 500},
		{Name: "x", MatchMode: "all", Conditions: []Condition{{Field: FieldPath, Op: OpRegex, Value: "("}}, ResponseStatus: 500},
		{Name: "x", MatchMode: "all", EveryNth: ptr(1), ResponseStatus: 500},
		{Name: "x", MatchMode: "all", Probability: ptr(100), ResponseStatus: 500},
		{Name: "x", MatchMode: "all", Conditions: ok.Conditions, ResponseStatus: 99},
	}
	for i, r := range bad {
		if Validate([]Rule{r}) == "" {
			t.Errorf("bad rule %d accepted", i)
		}
	}
}
