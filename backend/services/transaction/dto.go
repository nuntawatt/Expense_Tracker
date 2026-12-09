package transaction

type ExtractTransactionRequest struct {
	Text string `json:"text" validate:"required,min=1,max=10000"`
}

type ExtractTransactionResponse struct {
	Amount              *string `json:"amount"`
	TransactionType     *string `json:"transaction_type"`
	TransactionDatetime *string `json:"transaction_datetime"`
	Description         *string `json:"description"`
}
