package models

import (
	"time"
)

// User represents a Telegram user
type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	CreatedAt time.Time `json:"created_at"`
}

// Category represents an expense category
type Category struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// Expense represents a daily expense entry
type Expense struct {
	ID          int       `json:"id"`
	UserID      int64     `json:"user_id"`
	Amount      float64   `json:"amount"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	Person      string    `json:"person"`
	Date        time.Time `json:"date"`
	CreatedAt   time.Time `json:"created_at"`
}

// ExpenseFilter represents filters for expense queries
type ExpenseFilter struct {
	UserID    int64     `json:"user_id"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	Person    string    `json:"person"`
	Category  string    `json:"category"`
	MinAmount float64   `json:"min_amount"`
	MaxAmount float64   `json:"max_amount"`
}

// ExpenseSummary represents aggregated expense data
type ExpenseSummary struct {
	TotalAmount    float64            `json:"total_amount"`
	ExpenseCount   int                `json:"expense_count"`
	ByCategory     map[string]float64 `json:"by_category"`
	ByPerson       map[string]float64 `json:"by_person"`
	ByDate         map[string]float64 `json:"by_date"`
	AveragePerDay  float64            `json:"average_per_day"`
	HighestExpense Expense            `json:"highest_expense"`
	LowestExpense  Expense            `json:"lowest_expense"`
}
