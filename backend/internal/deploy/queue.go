package deploy

import (
	"context"
	"sync"

	"github.com/jackc/pgx/v5/pgtype"
)

// deploymentQueue is the in-process channel queue. It is deliberately
// simple for now: the database row is the durable record, the channel is
// just the wake-up. If the channel is full the deployment stays 'queued'
// in the database and startup recovery requeues it on the next boot.
type deploymentQueue struct {
	ch chan pgtype.UUID

	mu      sync.Mutex
	waiting map[pgtype.UUID]bool
}

func newDeploymentQueue(size int) *deploymentQueue {
	if size <= 0 {
		size = 64
	}
	return &deploymentQueue{
		ch:      make(chan pgtype.UUID, size),
		waiting: make(map[pgtype.UUID]bool),
	}
}

// enqueue never blocks. It returns false when the channel is full or the
// deployment is already waiting, so callers can log and move on.
func (q *deploymentQueue) enqueue(id pgtype.UUID) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.waiting[id] {
		return false
	}
	select {
	case q.ch <- id:
		q.waiting[id] = true
		return true
	default:
		return false
	}
}

// dequeue marks a deployment as picked up so a later enqueue (for example a
// second startup requeue) is not mistaken for a duplicate.
func (q *deploymentQueue) dequeue(id pgtype.UUID) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.waiting, id)
}

func (q *deploymentQueue) len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.waiting)
}

// enqueueBlocking waits for channel space. Startup recovery uses it in a
// goroutine so more queued deployments than the channel size still drain
// instead of waiting for the next restart. Creation stays non-blocking.
func (q *deploymentQueue) enqueueBlocking(ctx context.Context, id pgtype.UUID) bool {
	q.mu.Lock()
	if q.waiting[id] {
		q.mu.Unlock()
		return true
	}
	q.waiting[id] = true
	q.mu.Unlock()

	select {
	case q.ch <- id:
		return true
	case <-ctx.Done():
		q.dequeue(id)
		return false
	}
}
