//go:build brave && !fair

package system

func newDifficultyAggressionSystem(world *World) System {
	return NewAggressionSystem(world)
}
