package models

type TransactionType string
type SlipStatus string
type Role string

const (
	Income  TransactionType = "income"
	Expense TransactionType = "expense"
)
const (
	Pending  SlipStatus = "pending"
	Verified SlipStatus = "verified"
	Failed   SlipStatus = "failed"
)

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)
