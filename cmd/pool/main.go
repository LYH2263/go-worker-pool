package main

import (
	"fmt"

	"github.com/LYH2263/go-worker-pool/internal/job"
	"github.com/LYH2263/go-worker-pool/internal/pool"
)

func main() {
	p := pool.New(1)
	_ = p.Submit(nil)
	_ = p.Submit(&job.Job{Name: "ok"})
	fmt.Println(p.Done())
}
