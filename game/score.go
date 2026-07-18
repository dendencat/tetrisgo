package game

// ScoreState tracks score, level, and cleared lines.
type ScoreState struct {
	Score int
	Level int
	Lines int
}

// NewScoreState returns level-1 scoring state.
func NewScoreState() ScoreState {
	return ScoreState{Level: 1}
}

// AddSoftDrop adds soft-drop cell bonuses.
func (s *ScoreState) AddSoftDrop(cells int) {
	if cells > 0 {
		s.Score += cells * ScoreSoftCell
	}
}

// AddHardDrop adds hard-drop cell bonuses.
func (s *ScoreState) AddHardDrop(cells int) {
	if cells > 0 {
		s.Score += cells * ScoreHardCell
	}
}

// AddLines awards line-clear points and may raise the level.
func (s *ScoreState) AddLines(n int) {
	if n <= 0 {
		return
	}
	s.Score += linePoints(n) * s.Level
	s.Lines += n
	s.Level = s.Lines/LinesPerLevel + 1
}

func linePoints(n int) int {
	switch n {
	case 1:
		return ScoreSingle
	case 2:
		return ScoreDouble
	case 3:
		return ScoreTriple
	case 4:
		return ScoreTetris
	default:
		// More than 4 is not possible with a single piece; treat as tetris scale.
		return ScoreTetris * n / 4
	}
}

// GravityTicks returns natural fall interval for the current level.
func (s ScoreState) GravityTicks() int {
	// Speed up by 4 ticks per level after 1, floor at MinGravityTicks.
	t := BaseGravityTicks - (s.Level-1)*4
	if t < MinGravityTicks {
		return MinGravityTicks
	}
	return t
}

// SoftDropTicks returns soft-drop fall interval.
func (s ScoreState) SoftDropTicks() int {
	t := s.GravityTicks() / SoftDropDivisor
	if t < 1 {
		return 1
	}
	return t
}
