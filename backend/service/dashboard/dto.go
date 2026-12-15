package dashboard

import (
	"time"

	"github.com/shopspring/decimal"
)

type SummaryResponse struct {
	TotalIncome  decimal.Decimal `json:"total_income"`
	TotalExpense decimal.Decimal `json:"total_expense"`
	Balance      decimal.Decimal `json:"balance"`
}

type CashflowItem struct {
	Period  string          `json:"period"`
	Income  decimal.Decimal `json:"income"`
	Expense decimal.Decimal `json:"expense"`
}

type CategoryItem struct {
	CategoryID   string          `json:"category_id"`
	CategoryName string          `json:"category_name"`
	TotalAmount  decimal.Decimal `json:"total_amount"`
	Percentage   decimal.Decimal `json:"percentage"`
}

type RecentTransactionItem struct {
	ID              string          `json:"id"`
	Description     *string         `json:"description"`
	Amount          decimal.Decimal `json:"amount"`
	Type            string          `json:"type"`
	CategoryID      string          `json:"category_id"`
	CategoryName    string          `json:"category_name"`
	TransactionDate time.Time       `json:"transaction_date"`
}

type PaginationResponse struct {
	Page      int   `json:"page"`
	Limit     int   `json:"limit"`
	Total     int64 `json:"total"`
	TotalPage int   `json:"total_page"`
}

type RecentTransactionResponse struct {
	Data       []RecentTransactionItem `json:"data"`
	Pagination PaginationResponse      `json:"pagination"`
}
