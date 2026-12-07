package schema

import "testing"

const orderSchema = `{
  "type": "object",
  "required": ["id", "amount"],
  "properties": {
    "id": {"type": "string"},
    "amount": {"type": "integer", "minimum": 1},
    "items": {"type": "array", "items": {"type": "object", "required": ["sku"]}}
  }
}`

func TestValidate(t *testing.T) {
	c, err := Compile([]byte(orderSchema))
	if err != nil {
		t.Fatal(err)
	}
	if ok, issues := c.Validate([]byte(`{"id":"o_1","amount":5,"items":[{"sku":"a"}]}`)); !ok {
		t.Fatalf("valid body rejected: %+v", issues)
	}
	ok, issues := c.Validate([]byte(`{"amount":0,"items":[{}]}`))
	if ok || len(issues) < 3 {
		t.Fatalf("expected 3+ issues, got %v %+v", ok, issues)
	}
	paths := map[string]bool{}
	for _, i := range issues {
		paths[i.Path] = true
	}
	if !paths["/amount"] || !paths["/items/0"] {
		t.Errorf("issue paths: %+v", issues)
	}
	if ok, issues := c.Validate([]byte("not json")); ok || issues[0].Message != "body is not valid JSON" {
		t.Errorf("non-JSON body: %v %+v", ok, issues)
	}
}

func TestCompileRejects(t *testing.T) {
	for _, raw := range []string{
		`{`,
		`{"type": 12}`,
		`{"$ref": "https://example.com/schema.json"}`,
		`{"$ref": "file:///etc/passwd"}`,
	} {
		if _, err := Compile([]byte(raw)); err == nil {
			t.Errorf("%s compiled", raw)
		}
	}
}
