package enum

type TransactionType string

const (
	Income  TransactionType = "income"
	Expense TransactionType = "expense"
)

type SlipStatus string

const (
	Pending  SlipStatus = "pending"
	Verified SlipStatus = "verified"
	Failed   SlipStatus = "failed"
)

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type OCRStatus string

const (
	OCRPending    OCRStatus = "pending"
	OCRProcessing OCRStatus = "processing"
	OCRCompleted  OCRStatus = "completed"
	OCRFailed     OCRStatus = "failed"
)
