// Package tk provides utilities for interacting with the tk CLI tool.
package tk

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// Ticket represents a ticket with its ID and title.
type Ticket struct {
	ID    string
	Title string
}

// Run executes a tk command and returns its output.
func Run(args ...string) (string, error) {
	cmd := exec.Command("tk", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("tk %s: %w: %s", strings.Join(args, " "), err, string(out))
	}
	return string(out), nil
}

// ListNonClosed returns all non-closed tickets with their IDs and titles.
// It parses the output of `tk ls` filtering for open and in_progress statuses.
func ListNonClosed() ([]Ticket, error) {
	out, err := Run("ls")
	if err != nil {
		return nil, err
	}
	return parseTicketList(out, []string{"open", "in_progress"})
}

// ListOpen returns tickets with open status only.
func ListOpen() ([]Ticket, error) {
	out, err := Run("ls", "--status=open")
	if err != nil {
		return nil, err
	}
	return parseTicketList(out, []string{"open"})
}

// parseTicketList parses tk ls output into Ticket slices.
// Format: "th-xxxx  [status] - Title here" or "th-xxxx  [Pn][status] - Title here"
func parseTicketList(output string, allowedStatuses []string) ([]Ticket, error) {
	var tickets []Ticket
	// Pattern: ID [status] - Title or ID [Pn][status] - Title
	re := regexp.MustCompile(`^(\S+)\s+(?:\[P\d\])?\[(\w+)\]\s+-\s+(.+)$`)

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		matches := re.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		id := matches[1]
		status := matches[2]
		title := matches[3]

		// Filter by allowed statuses if specified
		if len(allowedStatuses) > 0 {
			allowed := false
			for _, s := range allowedStatuses {
				if status == s {
					allowed = true
					break
				}
			}
			if !allowed {
				continue
			}
		}

		tickets = append(tickets, Ticket{ID: id, Title: title})
	}

	return tickets, scanner.Err()
}

// TicketInfo holds parsed information from tk show output.
type TicketInfo struct {
	ID     string
	Status string
	Deps   []string
	Links  []string
	Title  string
}

// Show parses the output of tk show for a given ticket ID.
func Show(id string) (*TicketInfo, error) {
	out, err := Run("show", id)
	if err != nil {
		return nil, err
	}
	return parseShow(out)
}

// parseShow parses tk show output.
func parseShow(output string) (*TicketInfo, error) {
	info := &TicketInfo{}

	scanner := bufio.NewScanner(strings.NewReader(output))
	inFrontmatter := false
	pastFrontmatter := false

	for scanner.Scan() {
		line := scanner.Text()

		if line == "---" {
			if !inFrontmatter {
				inFrontmatter = true
				continue
			} else {
				inFrontmatter = false
				pastFrontmatter = true
				continue
			}
		}

		if inFrontmatter {
			if strings.HasPrefix(line, "id: ") {
				info.ID = strings.TrimPrefix(line, "id: ")
			} else if strings.HasPrefix(line, "status: ") {
				info.Status = strings.TrimPrefix(line, "status: ")
			} else if strings.HasPrefix(line, "deps: ") {
				info.Deps = parseArrayField(strings.TrimPrefix(line, "deps: "))
			} else if strings.HasPrefix(line, "links: ") {
				info.Links = parseArrayField(strings.TrimPrefix(line, "links: "))
			}
		} else if pastFrontmatter && strings.HasPrefix(line, "# ") {
			info.Title = strings.TrimPrefix(line, "# ")
			break
		}
	}

	return info, scanner.Err()
}

// parseArrayField parses YAML array notation like "[a, b, c]" or "[]"
func parseArrayField(s string) []string {
	s = strings.TrimSpace(s)
	if s == "[]" || s == "" {
		return nil
	}

	// Remove brackets
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")

	var result []string
	for _, item := range strings.Split(s, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

// Dep adds a dependency.
func Dep(id, depID string) error {
	_, err := Run("dep", id, depID)
	return err
}

// Undep removes a dependency.
func Undep(id, depID string) error {
	_, err := Run("undep", id, depID)
	return err
}

// Link links tickets together.
func Link(ids ...string) error {
	args := append([]string{"link"}, ids...)
	_, err := Run(args...)
	return err
}

// Unlink removes a link between tickets.
func Unlink(id, targetID string) error {
	_, err := Run("unlink", id, targetID)
	return err
}

// Create creates a new ticket and returns its ID.
func Create(title string, opts ...string) (string, error) {
	args := append([]string{"create", title}, opts...)
	out, err := Run(args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}
