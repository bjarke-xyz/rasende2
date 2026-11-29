package jobmetrics

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRender(t *testing.T) {
	jobs = map[string]*job{}
	Register("sync", time.Hour)
	Run("sync", func() error { return nil })
	Run("sync", func() error { return errors.New("boom") })

	out := Text()
	for _, want := range []string{
		"# TYPE job_runs_total counter\n",
		`job_interval_seconds{job_name="sync"} 3600` + "\n",
		`job_runs_total{job_name="sync",outcome="success"} 1` + "\n",
		`job_runs_total{job_name="sync",outcome="failure"} 1` + "\n",
		`job_last_success_timestamp_seconds{job_name="sync"} `,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestFailureKeepsLastSuccess(t *testing.T) {
	jobs = map[string]*job{}
	Register("sync", time.Hour)
	before := jobs["sync"].lastSuccess
	Run("sync", func() error { return errors.New("boom") })
	if !jobs["sync"].lastSuccess.Equal(before) {
		t.Fatal("a failed run moved the last-success time")
	}
}
