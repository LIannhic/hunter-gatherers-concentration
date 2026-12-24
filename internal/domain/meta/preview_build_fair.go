//go:build fair && !brave

package meta

func PreviewDurationForBuild(settings DifficultySettings) float64 {
	return settings.PreviewDuration
}
