package jobmetrics

import (
	"testing"
	"time"
)

func TestGatherer(t *testing.T) {
	jobs = map[string]*job{}
	Register("sync", time.Hour)
	families, err := Gatherer().Gather()
	if err != nil {
		t.Fatal(err)
	}
	if len(families) != 4 {
		t.Fatalf("got %d metric families, want 4", len(families))
	}
}
