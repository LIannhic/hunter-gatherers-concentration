//go:build !fair && !brave

package meta

func PreviewDurationForBuild(settings DifficultySettings) float64 {
	switch settings.Level {
	case LevelEasy:
		return 1.3
	case LevelNormal, LevelArcade:
		return 0.8
	case LevelHard:
		return 0.3
	case LevelInsane:
		return 0.1
	default:
		return 0.8
	}
}
