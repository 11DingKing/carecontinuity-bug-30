package resultpublication

type Coordinator struct{ queue *PublicationQueue }

func NewCoordinator(jobs []string) *Coordinator {
	return &Coordinator{queue: NewPublicationQueue(jobs, QueuePolicy{Mode: "claim", AckOnClaim: true})}
}
func (c *Coordinator) Process(commit func(string) error) error { return c.queue.Process(commit) }
func (c *Coordinator) Pending() int                            { return c.queue.Pending() }
func (c *Coordinator) Persisted(job string) bool               { return c.queue.Persisted(job) }
