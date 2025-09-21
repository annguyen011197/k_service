package presentation_models

type TextToImageRequest struct {
	Text   string `json:"text" validate:"required"`
	Width  int    `json:"width" validate:"omitempty,min=1,max=2048"`
	Height int    `json:"height" validate:"omitempty,min=1,max=2048"`
	Style  string `json:"style"`
}
