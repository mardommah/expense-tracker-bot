package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mardommah/telegram-expense-bot/internal/models"

	_ "github.com/mattn/go-sqlite3"
	"github.com/sirupsen/logrus"
)

type Database interface {
	CreateUser(user *models.User) error
	GetUser(userID int64) (*models.User, error)
	CreateExpense(expense *models.Expense) error
	GetExpenses(filter *models.ExpenseFilter) ([]models.Expense, error)
	GetExpenseSummary(filter *models.ExpenseFilter) (*models.ExpenseSummary, error)
	DeleteExpense(id int, userID int64) error
	UpdateExpense(expense *models.Expense) error
	Close() error
}

type SQLiteDB struct {
	db *sql.DB
}

func NewSQLiteDB(dbPath string) (*SQLiteDB, error) {
	// Create data directory if it doesn't exist
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	sqlite := &SQLiteDB{db: db}
	if err := sqlite.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return sqlite, nil
}

func (s *SQLiteDB) createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY,
			username TEXT,
			first_name TEXT,
			last_name TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT UNIQUE NOT NULL,
			description TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS expenses (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			amount REAL NOT NULL,
			description TEXT,
			category TEXT,
			person TEXT,
			date DATE NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users (id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_expenses_user_id ON expenses(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_expenses_date ON expenses(date)`,
		`CREATE INDEX IF NOT EXISTS idx_expenses_category ON expenses(category)`,
		`CREATE INDEX IF NOT EXISTS idx_expenses_person ON expenses(person)`,
	}

	for _, query := range queries {
		if _, err := s.db.Exec(query); err != nil {
			return fmt.Errorf("failed to execute query '%s': %w", query, err)
		}
	}

	// Insert default categories
	defaultCategories := []string{
		"Food", "Transportation", "Entertainment", "Healthcare", 
		"Shopping", "Bills", "Education", "Other",
	}

	for _, category := range defaultCategories {
		_, err := s.db.Exec(`INSERT OR IGNORE INTO categories (name) VALUES (?)`, category)
		if err != nil {
			logrus.Warnf("Failed to insert default category %s: %v", category, err)
		}
	}

	return nil
}

func (s *SQLiteDB) CreateUser(user *models.User) error {
	query := `INSERT OR REPLACE INTO users (id, username, first_name, last_name) VALUES (?, ?, ?, ?)`
	_, err := s.db.Exec(query, user.ID, user.Username, user.FirstName, user.LastName)
	return err
}

func (s *SQLiteDB) GetUser(userID int64) (*models.User, error) {
	query := `SELECT id, username, first_name, last_name, created_at FROM users WHERE id = ?`
	row := s.db.QueryRow(query, userID)

	user := &models.User{}
	err := row.Scan(&user.ID, &user.Username, &user.FirstName, &user.LastName, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *SQLiteDB) CreateExpense(expense *models.Expense) error {
	query := `INSERT INTO expenses (user_id, amount, description, category, person, date) 
			  VALUES (?, ?, ?, ?, ?, ?)`
	result, err := s.db.Exec(query, expense.UserID, expense.Amount, expense.Description, 
		expense.Category, expense.Person, expense.Date)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	expense.ID = int(id)
	return nil
}

func (s *SQLiteDB) GetExpenses(filter *models.ExpenseFilter) ([]models.Expense, error) {
	query := `SELECT id, user_id, amount, description, category, person, date, created_at 
			  FROM expenses WHERE user_id = ?`
	args := []interface{}{filter.UserID}

	if !filter.StartDate.IsZero() {
		query += ` AND date >= ?`
		args = append(args, filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		query += ` AND date <= ?`
		args = append(args, filter.EndDate)
	}

	if filter.Person != "" {
		query += ` AND person LIKE ?`
		args = append(args, "%"+filter.Person+"%")
	}

	if filter.Category != "" {
		query += ` AND category = ?`
		args = append(args, filter.Category)
	}

	if filter.MinAmount > 0 {
		query += ` AND amount >= ?`
		args = append(args, filter.MinAmount)
	}

	if filter.MaxAmount > 0 {
		query += ` AND amount <= ?`
		args = append(args, filter.MaxAmount)
	}

	query += ` ORDER BY date DESC, created_at DESC`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []models.Expense
	for rows.Next() {
		var expense models.Expense
		err := rows.Scan(&expense.ID, &expense.UserID, &expense.Amount, 
			&expense.Description, &expense.Category, &expense.Person, 
			&expense.Date, &expense.CreatedAt)
		if err != nil {
			return nil, err
		}
		expenses = append(expenses, expense)
	}

	return expenses, rows.Err()
}

func (s *SQLiteDB) GetExpenseSummary(filter *models.ExpenseFilter) (*models.ExpenseSummary, error) {
	expenses, err := s.GetExpenses(filter)
	if err != nil {
		return nil, err
	}

	if len(expenses) == 0 {
		return &models.ExpenseSummary{
			ByCategory: make(map[string]float64),
			ByPerson:   make(map[string]float64),
			ByDate:     make(map[string]float64),
		}, nil
	}

	summary := &models.ExpenseSummary{
		ByCategory: make(map[string]float64),
		ByPerson:   make(map[string]float64),
		ByDate:     make(map[string]float64),
		HighestExpense: expenses[0],
		LowestExpense:  expenses[0],
	}

	dateSet := make(map[string]bool)

	for _, expense := range expenses {
		summary.TotalAmount += expense.Amount
		summary.ExpenseCount++

		// By category
		summary.ByCategory[expense.Category] += expense.Amount

		// By person
		summary.ByPerson[expense.Person] += expense.Amount

		// By date
		dateStr := expense.Date.Format("2006-01-02")
		summary.ByDate[dateStr] += expense.Amount
		dateSet[dateStr] = true

		// Highest and lowest
		if expense.Amount > summary.HighestExpense.Amount {
			summary.HighestExpense = expense
		}
		if expense.Amount < summary.LowestExpense.Amount {
			summary.LowestExpense = expense
		}
	}

	// Calculate average per day
	if len(dateSet) > 0 {
		summary.AveragePerDay = summary.TotalAmount / float64(len(dateSet))
	}

	return summary, nil
}

func (s *SQLiteDB) DeleteExpense(id int, userID int64) error {
	query := `DELETE FROM expenses WHERE id = ? AND user_id = ?`
	result, err := s.db.Exec(query, id, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("expense not found or not owned by user")
	}

	return nil
}

func (s *SQLiteDB) UpdateExpense(expense *models.Expense) error {
	query := `UPDATE expenses SET amount = ?, description = ?, category = ?, person = ?, date = ? 
			  WHERE id = ? AND user_id = ?`
	result, err := s.db.Exec(query, expense.Amount, expense.Description, 
		expense.Category, expense.Person, expense.Date, expense.ID, expense.UserID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("expense not found or not owned by user")
	}

	return nil
}

func (s *SQLiteDB) Close() error {
	return s.db.Close()
}
