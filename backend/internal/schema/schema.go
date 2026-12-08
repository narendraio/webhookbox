// Package schema validates webhook bodies against an endpoint's JSON Schema.
package schema

import (
	"bytes"
	"errors"
	"fmt"
	"sort"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	// MaxSchemaBytes bounds stored schemas.
	MaxSchemaBytes = 64 << 10
	// maxErrors bounds what is stored per event.
	maxErrors = 20
)

// Issue is one validation failure.
type Issue struct {
	Path    string `json:"path"`    // JSON pointer into the body, "" for the root
	Keyword string `json:"keyword"` // schema location that failed
	Message string `json:"message"`
}

// Compiled is a ready-to-use schema.
type Compiled struct{ sch *jsonschema.Schema }

// Compile parses and compiles a schema document. Remote and file $refs are
// refused: only references inside the document resolve.
func Compile(raw []byte) (*Compiled, error) {
	if len(raw) > MaxSchemaBytes {
		return nil, fmt.Errorf("schema must be at most %d KiB", MaxSchemaBytes>>10)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, errors.New("schema is not valid JSON")
	}
	c := jsonschema.NewCompiler()
	c.UseLoader(jsonschema.SchemeURLLoader{}) // no network or filesystem access
	c.DefaultDraft(jsonschema.Draft2020)
	if err := c.AddResource("webhookbox://schema.json", doc); err != nil {
		return nil, err
	}
	sch, err := c.Compile("webhookbox://schema.json")
	if err != nil {
		return nil, fmt.Errorf("invalid schema: %v", err)
	}
	return &Compiled{sch: sch}, nil
}

// Validate checks body and returns whether it is valid plus up to 20 issues.
func (c *Compiled) Validate(body []byte) (bool, []Issue) {
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(body))
	if err != nil {
		return false, []Issue{{Message: "body is not valid JSON"}}
	}
	err = c.sch.Validate(inst)
	if err == nil {
		return true, nil
	}
	var ve *jsonschema.ValidationError
	if !errors.As(err, &ve) {
		return false, []Issue{{Message: err.Error()}}
	}
	var issues []Issue
	collect(*ve.BasicOutput(), &issues)
	if len(issues) == 0 {
		issues = []Issue{{Message: ve.Error()}}
	}
	sort.SliceStable(issues, func(i, j int) bool { return issues[i].Path < issues[j].Path })
	if len(issues) > maxErrors {
		issues = issues[:maxErrors]
	}
	return false, issues
}

func collect(u jsonschema.OutputUnit, out *[]Issue) {
	if u.Error != nil && len(u.Errors) == 0 {
		*out = append(*out, Issue{Path: u.InstanceLocation, Keyword: u.KeywordLocation, Message: u.Error.String()})
	}
	for _, child := range u.Errors {
		collect(child, out)
	}
}
