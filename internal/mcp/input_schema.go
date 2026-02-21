package mcp

import (
	"slices"

	"github.com/neosh11/freelancer-mcp/internal/contract"
)

func buildInputSchema(tool contract.ToolContract) map[string]any {
	properties := map[string]any{}
	seen := map[string]struct{}{}

	for _, name := range tool.RequiredInputs {
		if _, ok := seen[name]; ok {
			continue
		}
		properties[name] = inputPropertySchema(name)
		seen[name] = struct{}{}
	}
	for _, name := range tool.OptionalInputs {
		if _, ok := seen[name]; ok {
			continue
		}
		properties[name] = inputPropertySchema(name)
		seen[name] = struct{}{}
	}

	required := append([]string{}, tool.RequiredInputs...)
	slices.Sort(required)

	return map[string]any{
		"type":                 "object",
		"properties":           properties,
		"required":             required,
		"additionalProperties": true,
	}
}

func inputPropertySchema(name string) map[string]any {
	if schema, ok := arrayStringFields[name]; ok {
		return schema
	}
	if schema, ok := arrayIntegerFields[name]; ok {
		return schema
	}
	if schema, ok := booleanFields[name]; ok {
		return schema
	}
	if schema, ok := integerFields[name]; ok {
		return schema
	}
	if schema, ok := numberFields[name]; ok {
		return schema
	}
	if schema, ok := stringFields[name]; ok {
		return schema
	}
	return map[string]any{}
}

var stringFields = map[string]map[string]any{
	"default_query":   {"type": "string"},
	"query":           {"type": "string"},
	"run_id":          {"type": "string"},
	"sort_field":      {"type": "string"},
	"user_id":         {"type": "string"},
	"or_search_query": {"type": "string"},
}

var integerFields = map[string]map[string]any{
	"cursor": {"type": "integer"},
	"limit":  {"type": "integer"},
	"offset": {"type": "integer"},
}

var numberFields = map[string]map[string]any{
	"min_price":       {"type": "number"},
	"max_price":       {"type": "number"},
	"min_hourly_rate": {"type": "number"},
	"max_hourly_rate": {"type": "number"},
}

var booleanFields = map[string]map[string]any{
	"compact":          {"type": "boolean"},
	"full_description": {"type": "boolean"},
	"job_details":      {"type": "boolean"},
	"location_details": {"type": "boolean"},
	"user_details":     {"type": "boolean"},
}

var arrayStringFields = map[string]map[string]any{
	"countries": {
		"type":  "array",
		"items": map[string]any{"type": "string"},
	},
	"languages": {
		"type":  "array",
		"items": map[string]any{"type": "string"},
	},
	"project_types": {
		"type":  "array",
		"items": map[string]any{"type": "string"},
	},
}

var arrayIntegerFields = map[string]map[string]any{
	"jobs": {
		"type":  "array",
		"items": map[string]any{"type": "integer"},
	},
}
