// Package jobmetrics records how background jobs went and serves it in the
// Prometheus text format, for Alloy to scrape. It is hand-rolled rather than
// built on client_golang: four metrics do not justify the dependency.
//
// The same metrics, under the same names, come from every app (see the devops
// repo's Overview dashboard and JobStale alert):
//
//	job_last_success_timestamp_seconds{job_name}  last success, or process start before the first one
//	job_interval_seconds{job_name}                how often the job is expected to succeed
//	job_runs_total{job_name,outcome}              outcome is "success" or "failure"
//	job_duration_seconds{job_name}                how long the last run took
//
// The label is job_name, not job: the scrape sets job itself.
package jobmetrics

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type job struct {
	interval    time.Duration
	lastSuccess time.Time
	duration    time.Duration
	successes   uint64
	failures    uint64
}

var (
	mu   sync.Mutex
	jobs = map[string]*job{}
)

// Register declares a job and how often it should succeed. Call it at startup
// for every job, so each one is exported before its first run.
//
// Until the first success, the last-success time is the process start. That
// keeps staleness meaningful across restarts: the alert fires when a job has not
// succeeded for two intervals since the process came up, instead of either
// firing at once or never.
func Register(name string, interval time.Duration) {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := jobs[name]; !ok {
		jobs[name] = &job{interval: interval, lastSuccess: time.Now()}
	}
}

// Run runs fn, records the outcome under name and returns fn's error. Register
// the job first; Run on an unregistered name registers it with no interval.
func Run(name string, fn func() error) error {
	start := time.Now()
	err := fn()
	end := time.Now()

	mu.Lock()
	defer mu.Unlock()
	j, ok := jobs[name]
	if !ok {
		j = &job{lastSuccess: start}
		jobs[name] = j
	}
	j.duration = end.Sub(start)
	if err != nil {
		j.failures++
	} else {
		j.successes++
		j.lastSuccess = end
	}
	return err
}

// Handler serves the metrics in the Prometheus text exposition format.
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.Write([]byte(Text()))
	})
}

// Text renders the metrics in the Prometheus text exposition format.
func Text() string {
	mu.Lock()
	defer mu.Unlock()

	names := make([]string, 0, len(jobs))
	for n := range jobs {
		names = append(names, n)
	}
	sort.Strings(names)

	var b strings.Builder
	family := func(name, typ, help string, line func(n string, j *job)) {
		fmt.Fprintf(&b, "# HELP %s %s\n# TYPE %s %s\n", name, help, name, typ)
		for _, n := range names {
			line(n, jobs[n])
		}
	}
	family("job_last_success_timestamp_seconds", "gauge", "Unix time of the job's last success, or of process start before the first.", func(n string, j *job) {
		fmt.Fprintf(&b, "job_last_success_timestamp_seconds{job_name=%q} %.3f\n", n, float64(j.lastSuccess.UnixMilli())/1000)
	})
	family("job_interval_seconds", "gauge", "How often the job is expected to succeed.", func(n string, j *job) {
		fmt.Fprintf(&b, "job_interval_seconds{job_name=%q} %g\n", n, j.interval.Seconds())
	})
	family("job_runs_total", "counter", "Job runs by outcome.", func(n string, j *job) {
		fmt.Fprintf(&b, "job_runs_total{job_name=%q,outcome=\"success\"} %d\n", n, j.successes)
		fmt.Fprintf(&b, "job_runs_total{job_name=%q,outcome=\"failure\"} %d\n", n, j.failures)
	})
	family("job_duration_seconds", "gauge", "How long the job's last run took.", func(n string, j *job) {
		fmt.Fprintf(&b, "job_duration_seconds{job_name=%q} %g\n", n, j.duration.Seconds())
	})
	return b.String()
}
