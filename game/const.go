package game

// Board dimensions (visible playfield).
const (
	Rows = 20
	Cols = 10
)

// Timing (60 TPS assumed by Ebitengine default).
const (
	// BaseGravityTicks is natural fall interval at level 1 (~0.8s).
	BaseGravityTicks = 48
	// MinGravityTicks is the fastest natural fall interval.
	MinGravityTicks = 3
	// SoftDropDivisor divides gravity ticks for soft drop speed.
	SoftDropDivisor = 16
	// DASTicks is delayed auto-shift initial delay for horizontal hold.
	DASTicks = 10
	// ARRTicks is auto-repeat rate for horizontal hold after DAS.
	ARRTicks = 2
)

// Scoring (Guideline-inspired simplified).
const (
	ScoreSingle   = 100
	ScoreDouble   = 300
	ScoreTriple   = 500
	ScoreTetris   = 800
	ScoreSoftCell = 1
	ScoreHardCell = 2
	LinesPerLevel = 10
)

// Spawn position for new pieces (origin of local shape coords).
const (
	SpawnRow = 0
	SpawnCol = 3
)
