package game

import "testing"

func TestAddLinesScoresAndLevels(t *testing.T) {
	s := NewScoreState()
	s.AddLines(1)
	if s.Score != ScoreSingle {
		t.Fatalf("score=%d want %d", s.Score, ScoreSingle)
	}
	// 10 lines total -> level 2
	s.AddLines(4) // lines=5
	s.AddLines(4) // lines=9
	s.AddLines(1) // lines=10
	if s.Level != 2 {
		t.Fatalf("level=%d want 2 after 10 lines", s.Level)
	}
	// Tetris at level 2
	before := s.Score
	s.AddLines(4)
	want := before + ScoreTetris*2
	if s.Score != want {
		t.Fatalf("score=%d want %d", s.Score, want)
	}
}

func TestGravityTicksFloor(t *testing.T) {
	s := ScoreState{Level: 100}
	if s.GravityTicks() != MinGravityTicks {
		t.Fatalf("gravity=%d want %d", s.GravityTicks(), MinGravityTicks)
	}
}
