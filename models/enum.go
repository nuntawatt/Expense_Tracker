package models

type TransactionType string
type SlipStatus string

const (
	Income  TransactionType = "income"
	Expense TransactionType = "expense"
)
const (
	Pending  SlipStatus = "pending"
	Verified SlipStatus = "verified"
	Failed   SlipStatus = "failed"
)
