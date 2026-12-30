package cli

import (
	"strings"
	"testing"
)

const worklogPath = "/rest/api/2/issue/PROJ-120/worklog"

func TestWorklogsListing(t *testing.T) {
	serveRoutes(t, map[string]string{
		"GET " + worklogPath: `{"total":1,"worklogs":[{"id":"10200","timeSpent":"1h 30m","started":"2026-12-30T15:05:00.000+0330","comment":"first\nsecond","author":{"name":"jdoe","displayName":"Jane"}}]}`,
	})
	stdout, stderr, code := run(t, "worklogs", "proj-120")
	if code != 0 {
		t.Fatalf("exit %d err %q", code, stderr)
	}
	for _, want := range []string{"10200", "1h 30m", "2026-12-30 15:05", "Jane (jdoe)", "first second"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("output missing %q:\n%s", want, stdout)
		}
	}
}

func TestWorklogSendsPost(t *testing.T) {
	fake := serveRoutes(t, map[string]string{"POST " + worklogPath: `{"id":"10200"}`})
	stdout, stderr, code := run(t, "worklog", "PROJ-120", "-time", "1h 30m")
	if code != 0 {
		t.Fatalf("exit %d err %q", code, stderr)
	}
	if last := fake.last(t); last.Method != "POST" || last.Path != worklogPath {
		t.Fatalf("last request %+v", last)
	}
	if !strings.Contains(stdout, "Logged 1h 30m on PROJ-120") {
		t.Fatalf("unexpected output %q", stdout)
	}
}

func TestWorklogDryRunPrintsBodyAndSendsNothing(t *testing.T) {
	fake := serveRoutes(t, map[string]string{})
	stdout, stderr, code := run(t, "worklog", "PROJ-120", "-time", "1h", "-started", "2026-12-30 15:05", "-comment", "review", "-dry-run")
	if code != 0 {
		t.Fatalf("exit %d err %q", code, stderr)
	}
	for _, want := range []string{"POST " + worklogPath, `"timeSpent": "1h"`, `"started": "2026-12-30T15:05:00.000`, `"comment": "review"`} {
		if !strings.Contains(stdout, want) {
			t.Errorf("output missing %q:\n%s", want, stdout)
		}
	}
	stdout, _, _ = run(t, "worklog", "PROJ-120", "-time", "1h", "-dry-run")
	if strings.Contains(stdout, "started") || strings.Contains(stdout, "comment") {
		t.Errorf("unset optional fields were sent:\n%s", stdout)
	}
	if fake.count() != 0 {
		t.Fatal("dry-run sent requests")
	}
}

func TestWorklogDeleteSendsDelete(t *testing.T) {
	fake := serveRoutes(t, map[string]string{"DELETE " + worklogPath + "/10200": ""})
	stdout, stderr, code := run(t, "worklog-delete", "PROJ-120", "-id", "10200")
	if code != 0 {
		t.Fatalf("exit %d err %q", code, stderr)
	}
	if last := fake.last(t); last.Method != "DELETE" || last.Path != worklogPath+"/10200" {
		t.Fatalf("last request %+v", last)
	}
	if !strings.Contains(stdout, "Deleted worklog 10200 on PROJ-120") {
		t.Fatalf("unexpected output %q", stdout)
	}
}

func TestWorklogCommandsRejectBadInput(t *testing.T) {
	fake := serveRoutes(t, map[string]string{})
	for _, args := range [][]string{
		{"worklog", "PROJ-120"},
		{"worklog", "PROJ-120", "-time", "60"},
		{"worklog", "PROJ-120", "-time", "1h", "-started", "yesterday"},
		{"worklog-delete", "PROJ-120"},
		{"worklog-delete", "PROJ-120", "-id", "../x"},
	} {
		if _, _, code := run(t, args...); code == 0 {
			t.Errorf("%v: expected non-zero exit", args)
		}
	}
	if fake.count() != 0 {
		t.Fatal("bad input reached the API")
	}
}
