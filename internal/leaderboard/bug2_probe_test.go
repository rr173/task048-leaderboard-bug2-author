package leaderboard

import "testing"

func TestProbe_TopNIncludesRequestedBoundary(t *testing.T) {
	b := New()
	for i, id := range []string{"alice", "bob", "carol"} {
		if _, _, _, err := b.Submit(id, int64(100-i), int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}

	entries, total := b.TopN(3)
	if total != 3 {
		t.Fatalf("total=%d want 3", total)
	}
	if len(entries) != 3 {
		t.Fatalf("len(entries)=%d want 3", len(entries))
	}
}
