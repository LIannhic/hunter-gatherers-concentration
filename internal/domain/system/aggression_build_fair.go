//go:build fair && !brave

package system

func newDifficultyAggressionSystem(world *World) System {
	return NewRevealAttackSystem(world)
}
