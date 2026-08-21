package resultpublication

import (
	"fmt"
	"sync"
)

type QueuePolicy struct {
	Mode       string
	AckOnClaim bool
}
type PublicationQueue struct {
	mu        sync.Mutex
	jobs      []string
	persisted map[string]bool
	policy    QueuePolicy
}

func NewPublicationQueue(jobs []string, policy QueuePolicy) *PublicationQueue {
	return &PublicationQueue{jobs: append([]string(nil), jobs...), persisted: make(map[string]bool), policy: policy}
}
func (q *PublicationQueue) Process(commit func(string) error) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.jobs) == 0 {
		return nil
	}
	job := q.jobs[0]
	if q.policy.Mode == "claim" && q.policy.AckOnClaim {
		q.jobs = q.jobs[1:]
		if err := commit(job); err != nil {
			return fmt.Errorf("publication commit: %w", err)
		}
		q.persisted[job] = true
		return nil
	}
	if err := commit(job); err != nil {
		return fmt.Errorf("publication commit: %w", err)
	}
	q.persisted[job] = true
	q.jobs = q.jobs[1:]
	return nil
}
func (q *PublicationQueue) Pending() int { q.mu.Lock(); defer q.mu.Unlock(); return len(q.jobs) }
func (q *PublicationQueue) Persisted(job string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.persisted[job]
}
