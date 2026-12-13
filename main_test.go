package main

import "testing"

func TestJumpTiming(t *testing.T) {
	for _, tc := range []struct {
		launch int
		status string
		score  int
	}{{104, "over", 3}, {127, "clear", 5}} {
		// Allow several ticks between observing the threshold and receiving the key.
		for delay := 0; delay <= 6; delay++ {
			g := start()
			g.held.Right = true
			for g.X < 74 {
				g.tick()
			}
			if g.Score != 3 || g.Lives != 1 || g.RunID == "" {
				t.Fatal("missing run identity, life or coins at snapshot")
			}
			for g.X < float64(tc.launch) {
				g.tick()
			}
			for range delay {
				g.tick()
			}
			g.held.Jump = true
			for range 240 {
				g.tick()
			}
			if g.Status != tc.status || g.Score != tc.score {
				t.Fatalf("jump at %d + %d ticks: got %s with %d coins", tc.launch, delay, g.Status, g.Score)
			}
			g.held = keys{}
			g.tick()
			g.held = keys{Left: true, Jump: true}
			g.tick()
			if g.Status != tc.status {
				t.Fatal("input restarted a finished game")
			}
		}
	}
}
