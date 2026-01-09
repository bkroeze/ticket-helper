package tk

import (
	"reflect"
	"testing"
)

func TestParseTicketList(t *testing.T) {
	tests := []struct {
		name            string
		input           string
		allowedStatuses []string
		want            []Ticket
	}{
		{
			name: "parse multiple tickets",
			input: `th-1234  [P1][open] - First ticket
th-5678  [P2][in_progress] - Second ticket
th-9abc  [P3][closed] - Third ticket`,
			allowedStatuses: []string{"open", "in_progress"},
			want: []Ticket{
				{ID: "th-1234", Title: "First ticket"},
				{ID: "th-5678", Title: "Second ticket"},
			},
		},
		{
			name:            "empty input",
			input:           "",
			allowedStatuses: []string{"open"},
			want:            nil,
		},
		{
			name: "all statuses allowed",
			input: `th-1234  [P0][open] - High priority
th-5678  [P4][closed] - Low priority`,
			allowedStatuses: nil,
			want: []Ticket{
				{ID: "th-1234", Title: "High priority"},
				{ID: "th-5678", Title: "Low priority"},
			},
		},
		{
			name:            "title with special characters",
			input:           `abc-def1  [P2][open] - Fix bug in foo() - urgent!`,
			allowedStatuses: []string{"open"},
			want: []Ticket{
				{ID: "abc-def1", Title: "Fix bug in foo() - urgent!"},
			},
		},
		{
			name: "skip malformed lines",
			input: `th-1234  [P1][open] - Valid ticket
invalid line here
th-5678  [P2][open] - Another valid ticket`,
			allowedStatuses: []string{"open"},
			want: []Ticket{
				{ID: "th-1234", Title: "Valid ticket"},
				{ID: "th-5678", Title: "Another valid ticket"},
			},
		},
		{
			name: "tk ls format without priority",
			input: `th-1234  [open] - First ticket
th-5678  [in_progress] - Second ticket
th-9abc  [closed] - Third ticket`,
			allowedStatuses: []string{"open", "in_progress"},
			want: []Ticket{
				{ID: "th-1234", Title: "First ticket"},
				{ID: "th-5678", Title: "Second ticket"},
			},
		},
		{
			name: "mixed formats with and without priority",
			input: `th-1234  [P1][open] - With priority
th-5678  [open] - Without priority`,
			allowedStatuses: []string{"open"},
			want: []Ticket{
				{ID: "th-1234", Title: "With priority"},
				{ID: "th-5678", Title: "Without priority"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseTicketList(tt.input, tt.allowedStatuses)
			if err != nil {
				t.Fatalf("parseTicketList() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseTicketList() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseShow(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  *TicketInfo
	}{
		{
			name: "full ticket info",
			input: `---
id: th-1234
status: open
deps: [th-0001, th-0002]
links: [th-9999]
created: 2026-01-08T10:00:00Z
type: task
priority: 2
assignee: testuser
---
# Test Ticket Title

Some description here.`,
			want: &TicketInfo{
				ID:     "th-1234",
				Status: "open",
				Deps:   []string{"th-0001", "th-0002"},
				Links:  []string{"th-9999"},
				Title:  "Test Ticket Title",
			},
		},
		{
			name: "empty deps and links",
			input: `---
id: th-5678
status: in_progress
deps: []
links: []
created: 2026-01-08T10:00:00Z
type: bug
priority: 1
---
# Bug Fix`,
			want: &TicketInfo{
				ID:     "th-5678",
				Status: "in_progress",
				Deps:   nil,
				Links:  nil,
				Title:  "Bug Fix",
			},
		},
		{
			name: "single dep and link",
			input: `---
id: th-abcd
status: closed
deps: [th-1111]
links: [th-2222]
---
# Single Dependencies`,
			want: &TicketInfo{
				ID:     "th-abcd",
				Status: "closed",
				Deps:   []string{"th-1111"},
				Links:  []string{"th-2222"},
				Title:  "Single Dependencies",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseShow(tt.input)
			if err != nil {
				t.Fatalf("parseShow() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseShow() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseArrayField(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "empty brackets",
			input: "[]",
			want:  nil,
		},
		{
			name:  "empty string",
			input: "",
			want:  nil,
		},
		{
			name:  "single item",
			input: "[th-1234]",
			want:  []string{"th-1234"},
		},
		{
			name:  "multiple items",
			input: "[th-1234, th-5678, th-9abc]",
			want:  []string{"th-1234", "th-5678", "th-9abc"},
		},
		{
			name:  "items with extra whitespace",
			input: "[  th-1234 ,  th-5678  ]",
			want:  []string{"th-1234", "th-5678"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseArrayField(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseArrayField(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
