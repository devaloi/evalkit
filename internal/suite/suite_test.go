package suite

import (
	"testing"
)

func TestLoadValidSuite(t *testing.T) {
	data := []byte(`
name: test-suite
description: A test suite
provider: openai
model: gpt-4
scorer: exact
timeout_per_case: 30s
cases:
  - name: case-1
    prompt: "Hello"
    expected: "World"
  - name: case-2
    prompt: "Foo"
    expected: "Bar"
    scorer: contains
`)
	s, err := Load(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Name != "test-suite" {
		t.Errorf("expected name 'test-suite', got %q", s.Name)
	}
	if len(s.Cases) != 2 {
		t.Fatalf("expected 2 cases, got %d", len(s.Cases))
	}
	if s.Cases[1].Scorer != "contains" {
		t.Errorf("expected case-2 scorer 'contains', got %q", s.Cases[1].Scorer)
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	data := []byte(`{{{invalid`)
	_, err := Load(data)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestValidateValidSuite(t *testing.T) {
	s := &Suite{
		Name:   "valid",
		Scorer: "exact",
		Cases:  []TestCase{{Prompt: "hello", Expected: "world"}},
	}
	if err := Validate(s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateMissingName(t *testing.T) {
	s := &Suite{
		Cases: []TestCase{{Prompt: "hello"}},
	}
	err := Validate(s)
	if err == nil {
		t.Fatal("expected error for missing name")
	}
	ve, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if len(ve.Errors) == 0 {
		t.Fatal("expected at least one validation error")
	}
}

func TestValidateNoCases(t *testing.T) {
	s := &Suite{Name: "empty"}
	err := Validate(s)
	if err == nil {
		t.Fatal("expected error for no cases")
	}
}

func TestValidateUnknownScorer(t *testing.T) {
	s := &Suite{
		Name:   "bad-scorer",
		Scorer: "nonexistent",
		Cases:  []TestCase{{Prompt: "hello"}},
	}
	err := Validate(s)
	if err == nil {
		t.Fatal("expected error for unknown scorer")
	}
}

func TestValidateCaseMissingPrompt(t *testing.T) {
	s := &Suite{
		Name:  "no-prompt",
		Cases: []TestCase{{Name: "empty"}},
	}
	err := Validate(s)
	if err == nil {
		t.Fatal("expected error for missing prompt")
	}
}

func TestValidateCaseUnknownScorer(t *testing.T) {
	s := &Suite{
		Name:  "case-bad-scorer",
		Cases: []TestCase{{Prompt: "hello", Scorer: "bogus"}},
	}
	err := Validate(s)
	if err == nil {
		t.Fatal("expected error for unknown case scorer")
	}
}

func TestValidateExpectedSchema(t *testing.T) {
	data := []byte(`
name: schema-suite
cases:
  - name: json-case
    prompt: "extract"
    expected_schema:
      type: object
      required: [name]
    scorer: json_schema
`)
	s, err := Load(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := Validate(s); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if s.Cases[0].ExpectedSchema == nil {
		t.Error("expected schema to be parsed")
	}
}
