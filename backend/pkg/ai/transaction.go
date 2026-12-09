package ai

type ExtractRequest struct {
	Text string `json:"text"`
}

type ExtractResponse struct {
	Amount              *string `json:"amount"`
	TransactionType     *string `json:"transaction_type"`
	TransactionDatetime *string `json:"transaction_datetime"`
	Description         *string `json:"description"`
}
