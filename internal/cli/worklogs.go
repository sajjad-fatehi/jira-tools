package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/sajjad-fatehi/jira-tools/internal/jira"
)

func (instance *app) runWorklogs(args []string) error {
	flagSet, settings := instance.commandFlags("worklogs <KEY>", false)
	key, err := parseWithKey(flagSet, args)
	if err != nil {
		return err
	}
	var page jira.WorklogPage
	done, err := instance.fetch(settings, jira.WorklogsRequest(key), &page)
	if err != nil || done {
		return err
	}
	printWorklogs(instance.stdout, page.Worklogs)
	return nil
}

func (instance *app) runWorklog(args []string) error {
	flagSet, settings := instance.commandFlags("worklog <KEY> -time <duration>", true)
	rawTime := flagSet.String("time", "", "time spent with units w, d, h, m, e.g. 1h or \"1h 30m\" (required)")
	rawStarted := flagSet.String("started", "", "local start time \"YYYY-MM-DD HH:MM\" (default: now)")
	comment := flagSet.String("comment", "", "work description")
	key, err := parseWithKey(flagSet, args)
	if err != nil {
		return err
	}
	if err := requireFlags(flagSet, map[string]string{"time": *rawTime}); err != nil {
		return err
	}
	timeSpent, err := jira.NormalizeWorklogTime(*rawTime)
	if err != nil {
		return err
	}
	started, err := jira.NormalizeWorklogStarted(*rawStarted, time.Local)
	if err != nil {
		return err
	}
	return instance.finishWrite(settings, jira.AddWorklogRequest(key, timeSpent, started, *comment), fmt.Sprintf("Logged %s on %s", timeSpent, key))
}

func (instance *app) runWorklogDelete(args []string) error {
	flagSet, settings := instance.commandFlags("worklog-delete <KEY> -id <worklog id>", true)
	rawID := flagSet.String("id", "", "worklog id (required; see 'worklogs <KEY>')")
	key, err := parseWithKey(flagSet, args)
	if err != nil {
		return err
	}
	if err := requireFlags(flagSet, map[string]string{"id": *rawID}); err != nil {
		return err
	}
	worklogID, err := jira.NormalizeWorklogID(*rawID)
	if err != nil {
		return err
	}
	return instance.finishWrite(settings, jira.DeleteWorklogRequest(key, worklogID), fmt.Sprintf("Deleted worklog %s on %s", worklogID, key))
}

func printWorklogs(output io.Writer, worklogs []jira.Worklog) {
	table := newTable(output)
	fmt.Fprintln(table, "ID\tTIME\tSTARTED\tAUTHOR\tCOMMENT")
	for _, worklog := range worklogs {
		comment := strings.Join(strings.Fields(worklog.Comment), " ")
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", worklog.ID, worklog.TimeSpent, formatTime(worklog.Started), displayUser(&worklog.Author), comment)
	}
	table.Flush()
}
