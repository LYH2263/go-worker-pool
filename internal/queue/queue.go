package queue

import "github.com/LYH2263/go-worker-pool/internal/job"

type Queue struct{ items []*job.Job }

func (q *Queue) Push(j *job.Job) { q.items = append(q.items, j) }
func (q *Queue) Len() int        { return len(q.items) }
