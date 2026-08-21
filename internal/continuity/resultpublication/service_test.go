package resultpublication_test

import (
	"carecontinuity/internal/continuity/resultpublication"
	"errors"
	"testing"
)

func TestLaboratoryResultPublicationPublicBehavior(t *testing.T) {
	c := resultpublication.NewCoordinator([]string{"result-4"})
	failure := errors.New("commit failed")
	if err := c.Process(func(string) error { return failure }); !errors.Is(err, failure) {
		t.Fatalf("expected failure, got %v", err)
	}
	if c.Pending() != 1 {
		t.Fatalf("failed job was removed; pending=%d", c.Pending())
	}
	if c.Persisted("result-4") {
		t.Fatal("failed result marked persisted")
	}
	if err := c.Process(func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if c.Pending() != 0 || !c.Persisted("result-4") {
		t.Fatal("successful retry did not finish publication")
	}
}
