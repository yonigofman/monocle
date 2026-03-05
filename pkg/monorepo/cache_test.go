package monorepo

import (
	"sync/atomic"
	"testing"
)

// countingStrategy records how many times GetProjects is called.
type countingStrategy struct {
	calls atomic.Int32
}

func (s *countingStrategy) GetProjects(status ProjectStatus, opts Options) ([]string, error) {
	s.calls.Add(1)
	return []string{"project-" + string(status) + "-" + opts.TypeHint}, nil
}

func TestCachedStrategy_Deduplication(t *testing.T) {
	inner := &countingStrategy{}
	cached := NewCachedStrategy(inner)

	opts := Options{TypeHint: "app"}

	// First call — should hit the inner strategy.
	res1, err := cached.GetProjects(StatusAll, opts)
	if err != nil {
		t.Fatal(err)
	}

	// Second identical call — should return cached result.
	res2, err := cached.GetProjects(StatusAll, opts)
	if err != nil {
		t.Fatal(err)
	}

	if inner.calls.Load() != 1 {
		t.Errorf("expected inner strategy to be called once, got %d", inner.calls.Load())
	}

	if len(res1) != 1 || res1[0] != res2[0] {
		t.Errorf("expected same result, got %v vs %v", res1, res2)
	}
}

func TestCachedStrategy_DifferentKeys(t *testing.T) {
	inner := &countingStrategy{}
	cached := NewCachedStrategy(inner)

	// Different status
	cached.GetProjects(StatusAll, Options{TypeHint: "app"})
	cached.GetProjects(StatusAffected, Options{TypeHint: "app"})

	// Different type
	cached.GetProjects(StatusAll, Options{TypeHint: "lib"})

	// Duplicate of first
	cached.GetProjects(StatusAll, Options{TypeHint: "app"})

	if inner.calls.Load() != 3 {
		t.Errorf("expected 3 unique calls, got %d", inner.calls.Load())
	}
}
