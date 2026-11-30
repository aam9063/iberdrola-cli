package model

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/aam9063/iberdrola-cli/schemas"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// The schemas are the published face of the model (docs/ARRANQUE.md 6.2).
// These tests prove both directions against the real validator (P-12 style:
// the contract bites): everything the types emit validates, and each
// deliberate contract violation is rejected — nothing passes by accident.
//
// The validator (github.com/santhosh-tekuri/jsonschema/v6, MIT) is a
// test-time dependency only: it appears in test files and never ships in the
// binary or in the MCP surface.

func compileSchema(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	raw, err := schemas.FS.ReadFile(name)
	if err != nil {
		t.Fatalf("read embedded schema %s: %v", name, err)
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse schema %s: %v", name, err)
	}
	id, ok := doc.(map[string]any)["$id"].(string)
	if !ok {
		t.Fatalf("schema %s has no $id", name)
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	if err := c.AddResource(id, doc); err != nil {
		t.Fatalf("register schema %s: %v", name, err)
	}
	s, err := c.Compile(id)
	if err != nil {
		t.Fatalf("compile schema %s: %v", name, err)
	}
	return s
}

func validateGolden(t *testing.T, schemaName string) {
	t.Helper()
	schema := compileSchema(t, schemaName)
	goldenName := strings.Replace(schemaName, ".schema.json", ".golden.json", 1)
	raw := goldenBytes(t, goldenName)
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse golden %s: %v", goldenName, err)
	}
	if err := schema.Validate(doc); err != nil {
		t.Fatalf("golden %s does not validate against its schema: %v", goldenName, err)
	}
}

func TestGoldenPayloadsValidateAgainstSchemas(t *testing.T) {
	validateGolden(t, "supply.schema.json")
	validateGolden(t, "consumption.schema.json")
	validateGolden(t, "max-power.schema.json")
}

func TestSchemasRejectContractViolations(t *testing.T) {
	goldenFor := map[string]string{
		"supply.schema.json":      "supply.golden.json",
		"consumption.schema.json": "consumption.golden.json",
		"max-power.schema.json":   "max-power.golden.json",
	}
	tests := []struct {
		name     string
		golden   string
		mutation func(doc map[string]any)
	}{
		{
			// D-13: the territory decides which punta/llano/valle table the
			// split uses, so a payload without it is a payload whose periods
			// nobody can compute. Required, not inferred.
			name:   "territory is required, not inferred",
			golden: "supply.schema.json",
			mutation: func(doc map[string]any) {
				delete(doc["supply"].(map[string]any), "territory")
			},
		},
		{
			name:   "an invented territory is rejected",
			golden: "supply.schema.json",
			mutation: func(doc map[string]any) {
				doc["supply"].(map[string]any)["territory"] = "canarias-only"
			},
		},
		{
			// The masked field is the one place a full CUPS could hide behind a
			// producer bug: the schema pins the mask shape, so a 26-character
			// code cannot pass as masked (P-07).
			name:   "a full CUPS cannot pass as masked",
			golden: "supply.schema.json",
			mutation: func(doc map[string]any) {
				doc["supply"].(map[string]any)["cups_masked"] = "ES00210000000000000001AB1F"
			},
		},
		{
			// The inverse coupling: a known contracted power must carry its
			// ratio. Without this case, deleting the second if/then arm would
			// break nothing visible.
			name:   "a known contracted power must carry a ratio",
			golden: "max-power.schema.json",
			mutation: func(doc map[string]any) {
				entry := doc["maxima"].([]any)[0].(map[string]any)
				entry["contracted_kw"] = "4.600"
				entry["ratio"] = nil
			},
		},
		{
			// The other inverse: a real hour cannot hide a missing value.
			name:   "a real hour cannot carry a null value",
			golden: "consumption.schema.json",
			mutation: func(doc map[string]any) {
				points := doc["points"].([]any)
				for _, raw := range points {
					pt := raw.(map[string]any)
					if pt["status"] == "real" {
						pt["kwh"] = nil
						return
					}
				}
			},
		},
		{
			name:   "schema_version is pinned, not open",
			golden: "supply.schema.json",
			mutation: func(doc map[string]any) {
				doc["schema_version"] = 2
			},
		},
		{
			name:   "no additional properties (no invented fields)",
			golden: "supply.schema.json",
			mutation: func(doc map[string]any) {
				doc["holder"] = "NOT EVEN IN A TEST"
			},
		},
		{
			name:   "not affiliated is a contract, not a flag",
			golden: "supply.schema.json",
			mutation: func(doc map[string]any) {
				doc["meta"].(map[string]any)["not_affiliated"] = false
			},
		},
		{
			name:   "data_through is a date-time or null, nothing else",
			golden: "supply.schema.json",
			mutation: func(doc map[string]any) {
				doc["meta"].(map[string]any)["data_through"] = "tomorrow"
			},
		},
		{
			name:   "decimals carry three places",
			golden: "consumption.schema.json",
			mutation: func(doc map[string]any) {
				doc["points"].([]any)[0].(map[string]any)["kwh"] = "0.48"
			},
		},
		{
			name:   "real zero never becomes a missing-value decimal",
			golden: "consumption.schema.json",
			mutation: func(doc map[string]any) {
				doc["points"].([]any)[0].(map[string]any)["status"] = "missing"
			},
		},
		{
			name:   "missing hour never carries a value",
			golden: "consumption.schema.json",
			mutation: func(doc map[string]any) {
				p := doc["points"].([]any)[4].(map[string]any) // the missing hour
				p["kwh"] = "0.000"
			},
		},
		{
			name:   "status vocabulary is closed",
			golden: "consumption.schema.json",
			mutation: func(doc map[string]any) {
				doc["points"].([]any)[0].(map[string]any)["status"] = "zero"
			},
		},
		{
			name:   "the full CUPS never rides along in a consumption payload",
			golden: "consumption.schema.json",
			mutation: func(doc map[string]any) {
				doc["supply"].(map[string]any)["cups"] = "ES0021FAKEAB1F"
			},
		},
		{
			name:   "null contracted power forbids an invented ratio",
			golden: "max-power.schema.json",
			mutation: func(doc map[string]any) {
				doc["maxima"].([]any)[2].(map[string]any)["ratio"] = "0.000"
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var doc any
			if err := json.Unmarshal(goldenBytes(t, goldenFor[tt.golden]), &doc); err != nil {
				t.Fatalf("parse golden: %v", err)
			}
			tt.mutation(doc.(map[string]any))
			schema := compileSchema(t, tt.golden)
			if err := schema.Validate(doc); err == nil {
				t.Fatal("the schema accepted a contract violation; it does not bite")
			}
		})
	}
}
