package user

import "testing"

func TestBuildSearchParamsIncludesExpectedFields(t *testing.T) {
	query := map[string]any{
		"query":            "golang developer",
		"project_types":    []any{"fixed", "hourly"},
		"jobs":             []any{3, 9},
		"countries":        []any{"US"},
		"languages":        []any{"en"},
		"sort_field":       "time_updated",
		"limit":            5,
		"offset":           10,
		"compact":          true,
		"full_description": false,
		"job_details":      true,
		"user_details":     true,
		"location_details": false,
		"min_price":        15,
		"max_hourly_rate":  "120",
	}

	params := buildSearchParams(query)

	if got := params.Get("query"); got != "golang developer" {
		t.Fatalf("expected query, got %q", got)
	}
	if got := params.Get("sort_field"); got != "time_updated" {
		t.Fatalf("expected sort_field, got %q", got)
	}
	if got := params.Get("limit"); got != "5" {
		t.Fatalf("expected limit=5, got %q", got)
	}
	if got := params.Get("offset"); got != "10" {
		t.Fatalf("expected offset=10, got %q", got)
	}
	if got := params.Get("compact"); got != "true" {
		t.Fatalf("expected compact=true, got %q", got)
	}
	if got := params.Get("job_details"); got != "true" {
		t.Fatalf("expected job_details=true, got %q", got)
	}
	if got := params.Get("full_description"); got != "" {
		t.Fatalf("expected full_description to be omitted, got %q", got)
	}
	if got := params.Get("location_details"); got != "" {
		t.Fatalf("expected location_details to be omitted, got %q", got)
	}
	if got := params.Get("min_price"); got != "15" {
		t.Fatalf("expected min_price=15, got %q", got)
	}
	if got := params.Get("max_hourly_rate"); got != "120" {
		t.Fatalf("expected max_hourly_rate=120, got %q", got)
	}

	projectTypes := params["project_types[]"]
	if len(projectTypes) != 2 || projectTypes[0] != "fixed" || projectTypes[1] != "hourly" {
		t.Fatalf("unexpected project_types: %#v", projectTypes)
	}
	jobs := params["jobs[]"]
	if len(jobs) != 2 || jobs[0] != "3" || jobs[1] != "9" {
		t.Fatalf("unexpected jobs: %#v", jobs)
	}
}
