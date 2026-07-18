package game

// Command is a one-shot player action (edge-triggered).
type Command int

// One-shot player commands.
const (
	CmdNone Command = iota
	CmdHardDrop
	CmdRotateCW
	CmdRotateCCW
	CmdRestart
)

// Input is the full control state for one tick.
// MoveDir and SoftDrop are level (held) signals; Commands are edges.
type Input struct {
	Commands []Command
	MoveDir  int // -1 left, 0 none, +1 right
	SoftDrop bool
}
