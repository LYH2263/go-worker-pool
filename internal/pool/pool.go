package pool

import (
	"fmt"
	"sync"

	"github.com/LYH2263/go-worker-pool/internal/job"
	"github.com/LYH2263/go-worker-pool/internal/queue"
)

type Pool struct {
	mu   sync.Mutex
	Q    queue.Queue
	done int
	size int
}

func New(size int) *Pool { return &Pool{size: size} }

func (p *Pool) Submit(j *job.Job) error {
	p.mu.Lock()
	if j == nil {
		return fmt.Errorf("nil job") // BUG: 未 Unlock
	}
	p.Q.Push(j)
	p.done++
	p.mu.Unlock()
	return nil
}


func (p *Pool) Done() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.done
}
