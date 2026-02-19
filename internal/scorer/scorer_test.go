package scorer

import (
	"math"
	"testing"
)

func TestExactMatch(t *testing.T) {
	s := &Exact{}
	if s.Name() != "exact" {
		t.Errorf("expected name 'exact', got %q", s.Name())
	}
	score, err := s.Score("hello", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if score != 1.0 {
		t.Errorf("expected 1.0, got %f", score)
	}
}

func TestExactNoMatch(t *testing.T) {
	s := &Exact{}
	score, _ := s.Score("hello", "world")
	if score != 0.0 {
		t.Errorf("expected 0.0, got %f", score)
	}
}

func TestExactCaseInsensitive(t *testing.T) {
	s := &Exact{}
	score, _ := s.Score("Hello", "  hello  ")
	if score != 1.0 {
		t.Errorf("expected 1.0 for case-insensitive trimmed match, got %f", score)
	}
}

func TestContainsMatch(t *testing.T) {
	s := &Contains{}
	if s.Name() != "contains" {
		t.Errorf("expected name 'contains', got %q", s.Name())
	}
	score, _ := s.Score("world", "hello world foo")
	if score != 1.0 {
		t.Errorf("expected 1.0, got %f", score)
	}
}

func TestContainsNoMatch(t *testing.T) {
	s := &Contains{}
	score, _ := s.Score("xyz", "hello world")
	if score != 0.0 {
		t.Errorf("expected 0.0, got %f", score)
	}
}

func TestRegexMatch(t *testing.T) {
	s := &Regex{}
	if s.Name() != "regex" {
		t.Errorf("expected name 'regex', got %q", s.Name())
	}
	score, _ := s.Score(`\d+`, "abc 123 def")
	if score != 1.0 {
		t.Errorf("expected 1.0, got %f", score)
	}
}

func TestRegexNoMatch(t *testing.T) {
	s := &Regex{}
	score, _ := s.Score(`^\d+$`, "abc")
	if score != 0.0 {
		t.Errorf("expected 0.0, got %f", score)
	}
}

func TestRegexInvalidPattern(t *testing.T) {
	s := &Regex{}
	_, err := s.Score(`[invalid`, "abc")
	if err == nil {
		t.Fatal("expected error for invalid regex")
	}
}

func TestLevenshteinIdentical(t *testing.T) {
	s := &Levenshtein{}
	if s.Name() != "levenshtein" {
		t.Errorf("expected name 'levenshtein', got %q", s.Name())
	}
	score, _ := s.Score("hello", "hello")
	if score != 1.0 {
		t.Errorf("expected 1.0, got %f", score)
	}
}

func TestLevenshteinDifferent(t *testing.T) {
	s := &Levenshtein{}
	score, _ := s.Score("abc", "xyz")
	if score > 0.1 {
		t.Errorf("expected near 0.0, got %f", score)
	}
}

func TestLevenshteinPartial(t *testing.T) {
	s := &Levenshtein{}
	score, _ := s.Score("kitten", "sitting")
	if score < 0.3 || score > 0.7 {
		t.Errorf("expected moderate score, got %f", score)
	}
}

func TestLevenshteinEmpty(t *testing.T) {
	s := &Levenshtein{}
	score, _ := s.Score("", "")
	if score != 1.0 {
		t.Errorf("expected 1.0 for empty strings, got %f", score)
	}
}

func TestJSONSchemaValid(t *testing.T) {
	s := &JSONSchema{}
	if s.Name() != "json_schema" {
		t.Errorf("expected name 'json_schema', got %q", s.Name())
	}
	schema := `{"type":"object","required":["name"],"properties":{"name":{"type":"string"}}}`
	actual := `{"name":"John"}`
	score, err := s.Score(schema, actual)
	if err != nil {
		t.Fatal(err)
	}
	if score != 1.0 {
		t.Errorf("expected 1.0, got %f", score)
	}
}

func TestJSONSchemaInvalid(t *testing.T) {
	s := &JSONSchema{}
	schema := `{"type":"object","required":["name"],"properties":{"name":{"type":"string"}}}`
	actual := `{"age":30}`
	score, err := s.Score(schema, actual)
	if err != nil {
		t.Fatal(err)
	}
	if score != 0.0 {
		t.Errorf("expected 0.0, got %f", score)
	}
}

func TestJSONSchemaInvalidJSON(t *testing.T) {
	s := &JSONSchema{}
	schema := `{"type":"object"}`
	score, err := s.Score(schema, "not json")
	if err != nil {
		t.Fatal(err)
	}
	if score != 0.0 {
		t.Errorf("expected 0.0 for invalid JSON, got %f", score)
	}
}

func TestJSONSchemaInvalidSchema(t *testing.T) {
	s := &JSONSchema{}
	_, err := s.Score("not json schema", `{"name":"John"}`)
	if err == nil {
		t.Fatal("expected error for invalid schema")
	}
}

func mockEmbed(text string) ([]float64, error) {
	switch text {
	case "hello":
		return []float64{1, 0, 0}, nil
	case "hi":
		return []float64{0.9, 0.1, 0}, nil
	case "goodbye":
		return []float64{0, 1, 0}, nil
	default:
		return []float64{0.5, 0.5, 0.5}, nil
	}
}

func TestSimilarityHighScore(t *testing.T) {
	s := NewSimilarity(mockEmbed)
	if s.Name() != "similarity" {
		t.Errorf("expected name 'similarity', got %q", s.Name())
	}
	score, err := s.Score("hello", "hi")
	if err != nil {
		t.Fatal(err)
	}
	if score < 0.9 {
		t.Errorf("expected high similarity, got %f", score)
	}
}

func TestSimilarityLowScore(t *testing.T) {
	s := NewSimilarity(mockEmbed)
	score, err := s.Score("hello", "goodbye")
	if err != nil {
		t.Fatal(err)
	}
	if score > 0.1 {
		t.Errorf("expected low similarity, got %f", score)
	}
}

func TestSimilarityNoEmbed(t *testing.T) {
	s := &Similarity{}
	_, err := s.Score("hello", "world")
	if err == nil {
		t.Fatal("expected error when no embedding function")
	}
}

func TestCosineSimilarityIdentical(t *testing.T) {
	v := []float64{1, 2, 3}
	sim := cosineSimilarity(v, v)
	if math.Abs(sim-1.0) > 0.001 {
		t.Errorf("expected 1.0 for identical vectors, got %f", sim)
	}
}

func TestRegistryGet(t *testing.T) {
	for _, name := range []string{"exact", "contains", "regex", "levenshtein", "json_schema"} {
		s, err := Get(name)
		if err != nil {
			t.Errorf("Get(%q): %v", name, err)
			continue
		}
		if s.Name() != name {
			t.Errorf("expected Name() %q, got %q", name, s.Name())
		}
	}
}

func TestRegistryGetUnknown(t *testing.T) {
	_, err := Get("nonexistent")
	if err == nil {
		t.Fatal("expected error for unknown scorer")
	}
}

func TestRegistryRegister(t *testing.T) {
	s := NewSimilarity(mockEmbed)
	Register("similarity", s)
	got, err := Get("similarity")
	if err != nil {
		t.Fatalf("Get('similarity'): %v", err)
	}
	if got.Name() != "similarity" {
		t.Errorf("expected 'similarity', got %q", got.Name())
	}
}

func TestRegistryNames(t *testing.T) {
	names := Names()
	if len(names) < 5 {
		t.Errorf("expected at least 5 scorers, got %d", len(names))
	}
}
