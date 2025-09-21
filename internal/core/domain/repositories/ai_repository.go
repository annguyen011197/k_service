package repositories

type AIRepository interface {
	TextToImage(text string, width int, height int, style string) (string, error)
}
