package pool_test

import (
	"testing"
	"time"

	"github.com/LYH2263/go-worker-pool/internal/job"
	"github.com/LYH2263/go-worker-pool/internal/pool"
)

func TestNilThenOK(t *testing.T) {
	p := pool.New(1)
	if err := p.Submit(nil); err == nil {
		t.Fatal("want nil job error")
	}
	done := make(chan error, 1)
	go func() { done <- p.Submit(&job.Job{Name: "x"}) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock after nil submit")
	}
	if p.Done() != 1 {
		t.Fatalf("done=%d", p.Done())
	}
}
