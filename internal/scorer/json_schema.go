package scorer

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// JSONSchema scores 1.0 if actual output validates against the expected JSON schema, 0.0 otherwise.
type JSONSchema struct{}

func (j *JSONSchema) Name() string { return "json_schema" }

func (j *JSONSchema) Score(expected, actual string) (float64, error) {
	c := jsonschema.NewCompiler()
	schema, err := jsonschema.UnmarshalJSON(bytes.NewReader([]byte(expected)))
	if err != nil {
		return 0, fmt.Errorf("json_schema scorer: invalid schema: %w", err)
	}
	if err := c.AddResource("schema.json", schema); err != nil {
		return 0, fmt.Errorf("json_schema scorer: add resource: %w", err)
	}
	sch, err := c.Compile("schema.json")
	if err != nil {
		return 0, fmt.Errorf("json_schema scorer: compile schema: %w", err)
	}

	var actualData interface{}
	if err := json.Unmarshal([]byte(actual), &actualData); err != nil {
		return 0.0, nil
	}

	if err := sch.Validate(actualData); err != nil {
		return 0.0, nil
	}
	return 1.0, nil
}
