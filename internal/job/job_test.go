package job_test

import (
	"testing"

	"github.com/LYH2263/go-worker-pool/internal/job"
)

func TestRun(t *testing.T) {
	if (&job.Job{Name: "a"}).Run() != "a" {
		t.Fatal()
	}
}
