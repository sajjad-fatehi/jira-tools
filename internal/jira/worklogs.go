package jira

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	worklogStartedInputLayout = "2006-01-02 15:04"
	worklogStartedAPILayout   = "2006-01-02T15:04:05.000-0700"
)

var (
	worklogIDPattern   = regexp.MustCompile(`^[0-9]+$`)
	worklogTimePattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?[wdhm]( +[0-9]+(\.[0-9]+)?[wdhm])*$`)
)

type Worklog struct {
	ID        string `json:"id"`
	Author    User   `json:"author"`
	TimeSpent string `json:"timeSpent"`
	Started   string `json:"started"`
	Comment   string `json:"comment"`
}

type WorklogPage struct {
	Total    int       `json:"total"`
	Worklogs []Worklog `json:"worklogs"`
}

func WorklogsRequest(key string) Request {
	return Request{Method: "GET", Path: issuePath(key) + "/worklog"}
}

// AddWorklogRequest omits empty optional fields; without "started" Jira uses the current time.
func AddWorklogRequest(key, timeSpent, started, comment string) Request {
	body := map[string]string{"timeSpent": timeSpent}
	if started != "" {
		body["started"] = started
	}
	if comment != "" {
		body["comment"] = comment
	}
	return Request{Method: "POST", Path: issuePath(key) + "/worklog", Body: body}
}

func DeleteWorklogRequest(key, worklogID string) Request {
	return Request{Method: "DELETE", Path: issuePath(key) + "/worklog/" + url.PathEscape(worklogID)}
}

// NormalizeWorklogID validates the id (it ends up in a URL path).
func NormalizeWorklogID(id string) (string, error) {
	if !worklogIDPattern.MatchString(id) {
		return "", fmt.Errorf("invalid worklog id %q (expected digits, e.g. 10200)", id)
	}
	return id, nil
}

// NormalizeWorklogTime requires explicit units, because Jira reads a bare number in a server-configured unit.
func NormalizeWorklogTime(timeSpent string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(timeSpent))
	if !worklogTimePattern.MatchString(normalized) || !strings.ContainsAny(normalized, "123456789") {
		return "", fmt.Errorf("invalid time %q (expected units w, d, h or m, e.g. 1h or \"1h 30m\")", timeSpent)
	}
	return normalized, nil
}

// NormalizeWorklogStarted converts local "YYYY-MM-DD HH:MM" to the format Jira accepts; empty stays empty.
func NormalizeWorklogStarted(started string, location *time.Location) (string, error) {
	if started == "" {
		return "", nil
	}
	parsed, err := time.ParseInLocation(worklogStartedInputLayout, started, location)
	if err != nil {
		return "", fmt.Errorf("invalid start %q (expected local time \"YYYY-MM-DD HH:MM\")", started)
	}
	return parsed.Format(worklogStartedAPILayout), nil
}
