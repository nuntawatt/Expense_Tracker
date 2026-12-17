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

type CreateTransactionRequest struct {
	CategoryID      string  `json:"category_id" validate:"required,uuid"`
	Type            string  `json:"type" validate:"required"`
	Amount          string  `json:"amount" validate:"required"`
	Description     *string `json:"description"`
	TransactionDate string  `json:"transaction_date" validate:"required"`
}
