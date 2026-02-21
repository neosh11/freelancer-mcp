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
	"default_query":              {"type": "string"},
	"query":                      {"type": "string"},
	"run_id":                     {"type": "string"},
	"sort_field":                 {"type": "string"},
	"user_id":                    {"type": "string"},
	"or_search_query":            {"type": "string"},
	"title":                      {"type": "string"},
	"description":                {"type": "string"},
	"project_type":               {"type": "string"},
	"hourly_commitment_interval": {"type": "string"},
	"billing_cycle":              {"type": "string"},
	"message":                    {"type": "string"},
	"comment":                    {"type": "string"},
	"internal_private_message":   {"type": "string"},
}

var integerFields = map[string]map[string]any{
	"cursor":                  {"type": "integer"},
	"limit":                   {"type": "integer"},
	"offset":                  {"type": "integer"},
	"project_id":              {"type": "integer"},
	"bid_id":                  {"type": "integer"},
	"thread_id":               {"type": "integer"},
	"milestone_id":            {"type": "integer"},
	"currency_id":             {"type": "integer"},
	"bidder_id":               {"type": "integer"},
	"to_user_id":              {"type": "integer"},
	"hireme_bidder_id":        {"type": "integer"},
	"hireme_bid_period":       {"type": "integer"},
	"hourly_commitment_hours": {"type": "integer"},
	"milestone_request_id":    {"type": "integer"},
	"work_limit":              {"type": "integer"},
	"rating_communication":    {"type": "integer"},
	"rating_quality":          {"type": "integer"},
	"rating_expertise":        {"type": "integer"},
	"rating_hire_again":       {"type": "integer"},
	"rating_professionalism":  {"type": "integer"},
	"rating_on_time":          {"type": "integer"},
	"rating_on_budget":        {"type": "integer"},
}

var numberFields = map[string]map[string]any{
	"min_price":         {"type": "number"},
	"max_price":         {"type": "number"},
	"min_hourly_rate":   {"type": "number"},
	"max_hourly_rate":   {"type": "number"},
	"budget_minimum":    {"type": "number"},
	"budget_maximum":    {"type": "number"},
	"hireme_bid_amount": {"type": "number"},
	"amount":            {"type": "number"},
}

var booleanFields = map[string]map[string]any{
	"compact":                         {"type": "boolean"},
	"full_description":                {"type": "boolean"},
	"job_details":                     {"type": "boolean"},
	"location_details":                {"type": "boolean"},
	"user_details":                    {"type": "boolean"},
	"hireme":                          {"type": "boolean"},
	"is_shortlisted":                  {"type": "boolean"},
	"acknowledge_wait_recommendation": {"type": "boolean"},
	"skip_hourly_contract":            {"type": "boolean"},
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
	"members": {
		"type":  "array",
		"items": map[string]any{"type": "integer"},
	},
}
