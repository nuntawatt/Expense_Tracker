package speech

type TranscribeRequest struct {
	Filename    string
	ContentType string
}

type TranscribeResponse struct {
	Text                string   `json:"text"`
	Language            *string  `json:"language"`
	LanguageProbability *float64 `json:"language_probability"`
}
