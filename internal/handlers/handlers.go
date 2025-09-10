package handlers

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mardommah/telegram-expense-bot/internal/ai"
	"github.com/mardommah/telegram-expense-bot/internal/charts"
	"github.com/mardommah/telegram-expense-bot/internal/database"
	"github.com/mardommah/telegram-expense-bot/internal/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/sirupsen/logrus"
)

type Handlers struct {
	api           *tgbotapi.BotAPI
	db            database.Database
	logger        *logrus.Logger
	chartGen      *charts.ChartGenerator
	aiAnalyzer    *ai.AIAnalyzer
}

type UserSession struct {
	State    string
	Data     map[string]interface{}
	LastUsed time.Time
}

func NewHandlers(api *tgbotapi.BotAPI, db database.Database, logger *logrus.Logger, aiAnalyzer *ai.AIAnalyzer) *Handlers {
	return &Handlers{
		api:        api,
		db:         db,
		logger:     logger,
		chartGen:   charts.NewChartGenerator(),
		aiAnalyzer: aiAnalyzer,
	}
}

func (h *Handlers) HandleStart(message *tgbotapi.Message) {
	welcomeText := `Welcome to Expense Tracker Bot! 💰

I can help you track your daily expenses with advanced features:

🔹 Add expenses quickly
🔹 Search and filter your spending
🔹 Generate visual charts and reports  
🔹 Get AI-powered financial strategies
🔹 Track expenses by person/category

Type /help to see all available commands!`

	msg := tgbotapi.NewMessage(message.Chat.ID, welcomeText)
	h.api.Send(msg)
}

func (h *Handlers) HandleHelp(message *tgbotapi.Message) {
	helpText := `📋 Available Commands:

💵 Expense Management:
/add - Add a new expense (guided)
/list - List recent expenses
/delete - Delete an expense

🔍 Search & Analysis:
/search - Search expenses with filters
/summary - Get expense summary
/chart - Generate expense charts

🤖 AI Features:
/strategy - Get AI financial advice

📊 Categories:
/categories - View expense categories

💡 Quick Tips:
• Type "25.50 food lunch" to quickly add an expense
• Use /search to filter by date, person, or category
• Charts help visualize your spending patterns`

	msg := tgbotapi.NewMessage(message.Chat.ID, helpText)
	h.api.Send(msg)
}

func (h *Handlers) HandleAddExpense(message *tgbotapi.Message) {
	// Extract expense details from command arguments if provided
	args := message.CommandArguments()
	if args != "" {
		// Try to parse quick expense format
		if h.parseAndSaveQuickExpense(message, args) {
			return
		}
	}

	// Start guided expense entry
	msg := tgbotapi.NewMessage(message.Chat.ID, 
		"Let's add a new expense! Please enter the amount and description.\n\n"+
		"Examples:\n"+
		"• 15.50 food lunch\n"+
		"• $25 transportation uber ride\n"+
		"• 120.00 entertainment movie tickets for Sarah\n"+
		"• 30.00 food dinner on yesterday\n"+
		"• 45.00 shopping clothes on 2024-01-15\n\n"+
		"📅 Date formats: today, yesterday, tomorrow, 2024-01-15, 01/15/2024")
	
	h.api.Send(msg)
}

func (h *Handlers) HandleQuickExpense(message *tgbotapi.Message) {
	h.parseAndSaveQuickExpense(message, message.Text)
}

func (h *Handlers) parseAndSaveQuickExpense(message *tgbotapi.Message, text string) bool {
	// Parse expense from text like "15.50 food lunch" or "$25 transportation uber"
	expense, err := h.parseExpenseText(text, message.From.ID)
	if err != nil {
		msg := tgbotapi.NewMessage(message.Chat.ID, 
			fmt.Sprintf("I couldn't parse that expense: %v\n\n"+
			"Please use format like: 15.50 food lunch", err))
		h.api.Send(msg)
		return false
	}

	if err := h.db.CreateExpense(expense); err != nil {
		h.logger.Errorf("Failed to save expense: %v", err)
		msg := tgbotapi.NewMessage(message.Chat.ID, "Sorry, I couldn't save that expense. Please try again.")
		h.api.Send(msg)
		return false
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, 
		fmt.Sprintf("✅ Expense added successfully!\n\n"+
		"💰 Amount: $%.2f\n"+
		"📋 Category: %s\n"+
		"📝 Description: %s\n"+
		"👤 Person: %s\n"+
		"📅 Date: %s", 
		expense.Amount, expense.Category, expense.Description, 
		expense.Person, expense.Date.Format("2006-01-02")))
	
	h.api.Send(msg)
	return true
}

func (h *Handlers) parseExpenseText(text string, userID int64) (*models.Expense, error) {
	// Remove currency symbols and normalize
	text = strings.TrimSpace(text)
	text = strings.ReplaceAll(text, "$", "")
	text = strings.ReplaceAll(text, "€", "")
	text = strings.ReplaceAll(text, "£", "")

	// Split into parts
	parts := strings.Fields(text)
	if len(parts) < 2 {
		return nil, fmt.Errorf("need at least amount and category")
	}

	// Parse amount
	amount, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return nil, fmt.Errorf("invalid amount: %s", parts[0])
	}

	category := parts[1]
	
	// Rest is description, try to extract person and date
	description := strings.Join(parts[2:], " ")
	person := "self" // default
	expenseDate := time.Now().Truncate(24 * time.Hour) // default to today

	// Try to extract person with "for [name]" pattern
	forRegex := regexp.MustCompile(`(?i)\bfor\s+(\w+)`)
	if matches := forRegex.FindStringSubmatch(description); len(matches) > 1 {
		person = strings.ToLower(matches[1])
		description = forRegex.ReplaceAllString(description, "")
		description = strings.TrimSpace(description)
	}

	// Try to extract date with "on [date]" pattern
	dateRegex := regexp.MustCompile(`(?i)\bon\s+(\d{4}-\d{2}-\d{2}|\d{2}/\d{2}/\d{4}|yesterday|today|tomorrow)`)
	if matches := dateRegex.FindStringSubmatch(description); len(matches) > 1 {
		parsedDate, err := h.parseRelativeDate(matches[1])
		if err == nil {
			expenseDate = parsedDate
		}
		description = dateRegex.ReplaceAllString(description, "")
		description = strings.TrimSpace(description)
	}

	if description == "" {
		description = category
	}

	return &models.Expense{
		UserID:      userID,
		Amount:      amount,
		Description: description,
		Category:    strings.ToLower(category),
		Person:      person,
		Date:        expenseDate,
	}, nil
}

func (h *Handlers) HandleListExpenses(message *tgbotapi.Message) {
	filter := &models.ExpenseFilter{
		UserID:    message.From.ID,
		StartDate: time.Now().AddDate(0, 0, -30), // Last 30 days
		EndDate:   time.Now(),
	}

	expenses, err := h.db.GetExpenses(filter)
	if err != nil {
		h.logger.Errorf("Failed to get expenses: %v", err)
		msg := tgbotapi.NewMessage(message.Chat.ID, "Sorry, I couldn't retrieve your expenses.")
		h.api.Send(msg)
		return
	}

	if len(expenses) == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, "You haven't recorded any expenses in the last 30 days.")
		h.api.Send(msg)
		return
	}

	var responseText strings.Builder
	responseText.WriteString("💰 Your Recent Expenses (Last 30 days):\n\n")

	total := 0.0
	for i, expense := range expenses {
		if i >= 20 { // Limit to 20 entries
			responseText.WriteString(fmt.Sprintf("... and %d more expenses\n", len(expenses)-i))
			break
		}

		total += expense.Amount
		responseText.WriteString(
			fmt.Sprintf("💸 $%.2f - %s (%s)\n📅 %s | 👤 %s\n\n",
				expense.Amount, expense.Description, expense.Category,
				expense.Date.Format("Jan 02"), expense.Person))
	}

	responseText.WriteString(fmt.Sprintf("📊 Total: $%.2f", total))

	msg := tgbotapi.NewMessage(message.Chat.ID, responseText.String())
	h.api.Send(msg)
}

func (h *Handlers) HandleSearchExpenses(message *tgbotapi.Message) {
	args := message.CommandArguments()
	if args == "" {
		msg := tgbotapi.NewMessage(message.Chat.ID, 
			"🔍 Search your expenses:\n\n"+
			"Examples:\n"+
			"• /search food - Find all food expenses\n"+
			"• /search sarah - Find expenses for Sarah\n"+
			"• /search 2024-01-15 - Find expenses from specific date\n"+
			"• /search last week - Find expenses from last week")
		h.api.Send(msg)
		return
	}

	filter := h.parseSearchArgs(args, message.From.ID)
	expenses, err := h.db.GetExpenses(filter)
	if err != nil {
		h.logger.Errorf("Failed to search expenses: %v", err)
		msg := tgbotapi.NewMessage(message.Chat.ID, "Sorry, I couldn't search your expenses.")
		h.api.Send(msg)
		return
	}

	if len(expenses) == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, "No expenses found matching your search criteria.")
		h.api.Send(msg)
		return
	}

	var responseText strings.Builder
	responseText.WriteString(fmt.Sprintf("🔍 Search Results (%d found):\n\n", len(expenses)))

	total := 0.0
	for i, expense := range expenses {
		if i >= 15 { // Limit to 15 entries
			responseText.WriteString(fmt.Sprintf("... and %d more expenses\n", len(expenses)-i))
			break
		}

		total += expense.Amount
		responseText.WriteString(
			fmt.Sprintf("💸 $%.2f - %s (%s)\n📅 %s | 👤 %s\n\n",
				expense.Amount, expense.Description, expense.Category,
				expense.Date.Format("Jan 02, 2006"), expense.Person))
	}

	responseText.WriteString(fmt.Sprintf("📊 Total: $%.2f", total))

	msg := tgbotapi.NewMessage(message.Chat.ID, responseText.String())
	h.api.Send(msg)
}

func (h *Handlers) parseSearchArgs(args string, userID int64) *models.ExpenseFilter {
	filter := &models.ExpenseFilter{UserID: userID}

	// Try to parse date patterns
	if date, err := h.parseDate(args); err == nil {
		filter.StartDate = date
		filter.EndDate = date.Add(24 * time.Hour)
		return filter
	}

	// Check for relative dates
	lower := strings.ToLower(args)
	switch {
	case strings.Contains(lower, "last week"):
		filter.StartDate = time.Now().AddDate(0, 0, -7)
		filter.EndDate = time.Now()
	case strings.Contains(lower, "last month"):
		filter.StartDate = time.Now().AddDate(0, -1, 0)
		filter.EndDate = time.Now()
	case strings.Contains(lower, "this week"):
		now := time.Now()
		weekday := int(now.Weekday())
		filter.StartDate = now.AddDate(0, 0, -weekday)
		filter.EndDate = now
	case strings.Contains(lower, "this month"):
		now := time.Now()
		filter.StartDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		filter.EndDate = now
	default:
		// Try as category or person
		if h.isCategory(args) {
			filter.Category = args
		} else {
			filter.Person = args
		}
	}

	return filter
}

func (h *Handlers) parseDate(dateStr string) (time.Time, error) {
	formats := []string{
		"2006-01-02",
		"01/02/2006",
		"01-02-2006",
		"2006/01/02",
	}

	for _, format := range formats {
		if date, err := time.Parse(format, dateStr); err == nil {
			return date, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date")
}

func (h *Handlers) isCategory(text string) bool {
	categories := []string{"food", "transportation", "entertainment", "healthcare", 
		"shopping", "bills", "education", "other"}
	
	lower := strings.ToLower(text)
	for _, category := range categories {
		if category == lower {
			return true
		}
	}
	return false
}

func (h *Handlers) HandleSummary(message *tgbotapi.Message) {
	args := message.CommandArguments()
	
	var filter *models.ExpenseFilter
	if args == "" {
		// Default to current month
		now := time.Now()
		filter = &models.ExpenseFilter{
			UserID:    message.From.ID,
			StartDate: time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()),
			EndDate:   now,
		}
	} else {
		filter = h.parseSearchArgs(args, message.From.ID)
	}

	summary, err := h.db.GetExpenseSummary(filter)
	if err != nil {
		h.logger.Errorf("Failed to get expense summary: %v", err)
		msg := tgbotapi.NewMessage(message.Chat.ID, "Sorry, I couldn't generate your expense summary.")
		h.api.Send(msg)
		return
	}

	if summary.ExpenseCount == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, "No expenses found for the specified period.")
		h.api.Send(msg)
		return
	}

	var responseText strings.Builder
	responseText.WriteString("📊 Expense Summary:\n\n")
	responseText.WriteString(fmt.Sprintf("💰 Total Amount: $%.2f\n", summary.TotalAmount))
	responseText.WriteString(fmt.Sprintf("📝 Total Expenses: %d\n", summary.ExpenseCount))
	responseText.WriteString(fmt.Sprintf("📅 Average per Day: $%.2f\n\n", summary.AveragePerDay))

	responseText.WriteString("📋 By Category:\n")
	for category, amount := range summary.ByCategory {
		percentage := (amount / summary.TotalAmount) * 100
		responseText.WriteString(fmt.Sprintf("• %s: $%.2f (%.1f%%)\n", category, amount, percentage))
	}

	responseText.WriteString("\n👥 By Person:\n")
	for person, amount := range summary.ByPerson {
		percentage := (amount / summary.TotalAmount) * 100
		responseText.WriteString(fmt.Sprintf("• %s: $%.2f (%.1f%%)\n", person, amount, percentage))
	}

	responseText.WriteString(fmt.Sprintf("\n🔺 Highest: $%.2f (%s)\n", 
		summary.HighestExpense.Amount, summary.HighestExpense.Description))
	responseText.WriteString(fmt.Sprintf("🔻 Lowest: $%.2f (%s)", 
		summary.LowestExpense.Amount, summary.LowestExpense.Description))

	msg := tgbotapi.NewMessage(message.Chat.ID, responseText.String())
	h.api.Send(msg)
}

func (h *Handlers) HandleCategories(message *tgbotapi.Message) {
	categoriesText := `📋 Available Categories:

🍕 food - Meals, groceries, snacks
🚗 transportation - Gas, uber, public transport  
🎬 entertainment - Movies, games, events
🏥 healthcare - Medical, pharmacy, insurance
🛍️ shopping - Clothes, electronics, misc items
📄 bills - Utilities, phone, rent, subscriptions
📚 education - Books, courses, training
❓ other - Everything else

💡 Tip: Use categories when adding expenses for better tracking!`

	msg := tgbotapi.NewMessage(message.Chat.ID, categoriesText)
	h.api.Send(msg)
}

func (h *Handlers) HandleDeleteExpense(message *tgbotapi.Message) {
	msg := tgbotapi.NewMessage(message.Chat.ID, 
		"🗑️ Delete functionality coming soon!\n\n"+
		"For now, please contact me if you need to delete an expense.")
	h.api.Send(msg)
}

func (h *Handlers) HandleExpenseInput(message *tgbotapi.Message, session *UserSession) {
	// This would handle guided expense entry (for future enhancement)
	h.HandleQuickExpense(message)
}

func (h *Handlers) HandleSearchInput(message *tgbotapi.Message, session *UserSession) {
	// This would handle guided search (for future enhancement)
	h.HandleSearchExpenses(message)
}

func (h *Handlers) HandleChart(message *tgbotapi.Message) {
	args := message.CommandArguments()
	chartType := "trend" // default
	
	if args != "" {
		chartType = h.chartGen.GetChartTypeFromName(args)
	}

	// Get data for chart (last 30 days by default)
	now := time.Now()
	filter := &models.ExpenseFilter{
		UserID:    message.From.ID,
		StartDate: now.AddDate(0, 0, -30),
		EndDate:   now,
	}

	summary, err := h.db.GetExpenseSummary(filter)
	if err != nil {
		h.logger.Errorf("Failed to get expense summary for chart: %v", err)
		msg := tgbotapi.NewMessage(message.Chat.ID, "Sorry, I couldn't generate the chart.")
		h.api.Send(msg)
		return
	}

	if summary.ExpenseCount == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, "📊 No expenses found to create a chart. Add some expenses first!\n\n"+
			"💡 Try adding expenses like:\n"+
			"• 15.50 food lunch\n"+
			"• 25 transportation uber\n"+
			"• 120 entertainment movie tickets")
		h.api.Send(msg)
		return
	}

	var chartData []byte
	var chartTitle string

	switch chartType {
	case "category":
		chartData, err = h.chartGen.GenerateCategoryPieChart(summary)
		chartTitle = "Category Breakdown Chart"
	case "person":
		chartData, err = h.chartGen.GeneratePersonBarChart(summary)
		chartTitle = "Expenses by Person Chart"
	default: // trend
		chartData, err = h.chartGen.GenerateExpenseTrendChart(summary)
		chartTitle = "Daily Expense Trend Chart"
	}

	if err != nil {
		h.logger.Errorf("Failed to generate %s chart: %v", chartType, err)
		
		// Provide more user-friendly error messages
		var errorMsg string
		if strings.Contains(err.Error(), "zero x-range delta") || strings.Contains(err.Error(), "need at least (2) values") {
			errorMsg = fmt.Sprintf("📊 I need more data to create a %s chart.\n\n"+
				"🔢 For trend charts: Add expenses on different dates\n"+
				"🎯 For category charts: Add expenses in different categories\n"+
				"👥 For person charts: Add expenses for different people\n\n"+
				"💡 Try adding a few more expenses first!", chartType)
		} else {
			errorMsg = fmt.Sprintf("Sorry, I couldn't generate the %s chart. Please try again later.", chartType)
		}
		
		msg := tgbotapi.NewMessage(message.Chat.ID, errorMsg)
		h.api.Send(msg)
		return
	}

	// Send chart as photo
	photo := tgbotapi.FileBytes{
		Name:  fmt.Sprintf("%s.png", chartType),
		Bytes: chartData,
	}

	photoMsg := tgbotapi.NewPhoto(message.Chat.ID, photo)
	photoMsg.Caption = fmt.Sprintf("%s\n\n💰 Total: $%.2f | 📊 %d expenses\n📅 Period: %s to %s",
		chartTitle,
		summary.TotalAmount,
		summary.ExpenseCount,
		filter.StartDate.Format("Jan 02"),
		now.Format("Jan 02, 2006"))

	_, err = h.api.Send(photoMsg)
	if err != nil {
		h.logger.Errorf("Failed to send chart photo: %v", err)
		msg := tgbotapi.NewMessage(message.Chat.ID, "Sorry, I couldn't send the chart image.")
		h.api.Send(msg)
		return
	}

	// Send usage tip
	tipMsg := tgbotapi.NewMessage(message.Chat.ID,
		"💡 Chart types available:\n"+
		"• /chart trend - Daily expense trend line\n"+
		"• /chart category - Category breakdown pie chart\n"+
		"• /chart person - Expenses by person bar chart")
	h.api.Send(tipMsg)
}

func (h *Handlers) HandleStrategy(message *tgbotapi.Message) {
	if h.aiAnalyzer == nil {
		msg := tgbotapi.NewMessage(message.Chat.ID, "🤖 AI features are not available. Please check the configuration.")
		h.api.Send(msg)
		return
	}

	// Get recent expense data for analysis
	now := time.Now()
	filter := &models.ExpenseFilter{
		UserID:    message.From.ID,
		StartDate: now.AddDate(0, 0, -30), // Last 30 days
		EndDate:   now,
	}

	summary, err := h.db.GetExpenseSummary(filter)
	if err != nil {
		h.logger.Errorf("Failed to get expense summary for AI analysis: %v", err)
		msg := tgbotapi.NewMessage(message.Chat.ID, "Sorry, I couldn't retrieve your expense data for analysis.")
		h.api.Send(msg)
		return
	}

	if summary.ExpenseCount == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, 
			"🤖 I need some expense data to analyze! Add a few expenses first, then try asking for strategy advice.\n\n"+
			"Try adding expenses like:\n"+
			"• 15.50 food lunch\n"+
			"• 25 transportation uber\n"+
			"• 120 entertainment movie tickets")
		h.api.Send(msg)
		return
	}

	// Send "thinking" message
	thinkingMsg := tgbotapi.NewMessage(message.Chat.ID, "🤖 Analyzing your spending patterns... This may take a moment.")
	h.api.Send(thinkingMsg)

	// Get recent expenses for more detailed analysis
	expenses, err := h.db.GetExpenses(filter)
	if err != nil {
		h.logger.Errorf("Failed to get expenses for AI analysis: %v", err)
		expenses = []models.Expense{} // Continue with summary only
	}

	// Check if user provided a specific question
	args := message.CommandArguments()
	if args != "" {
		// User asked a specific question
		insight, err := h.aiAnalyzer.GetExpenseInsight(args, summary)
		if err != nil {
			h.logger.Errorf("Failed to get AI insight: %v", err)
			msg := tgbotapi.NewMessage(message.Chat.ID, 
				"Sorry, I couldn't analyze that question. Please try again or ask for general strategy advice.")
			h.api.Send(msg)
			return
		}

		msg := tgbotapi.NewMessage(message.Chat.ID, fmt.Sprintf("🤖 **AI Insight**\n\n%s", insight))
		msg.ParseMode = "Markdown"
		h.api.Send(msg)
		return
	}

	// Generate full financial analysis
	analysis, err := h.aiAnalyzer.AnalyzeExpenses(summary, expenses)
	if err != nil {
		h.logger.Errorf("Failed to get AI analysis: %v", err)
		msg := tgbotapi.NewMessage(message.Chat.ID, 
			"Sorry, I couldn't generate a financial analysis right now. This might be due to AI service limits or connectivity issues.")
		h.api.Send(msg)
		return
	}

	// Send the analysis
	responseText := fmt.Sprintf("🤖 **AI Financial Strategy & Analysis**\n\n%s\n\n"+
		"📊 **Your Data Summary:**\n"+
		"💰 Total: $%.2f | 📝 %d expenses\n"+
		"📅 Period: %s to %s\n"+
		"🎯 Health Score: %d/10\n\n"+
		"💡 **Ask specific questions:**\n"+
		"/strategy how can I save more money?\n"+
		"/strategy what's my biggest spending category?\n"+
		"/strategy am I spending too much on food?",
		analysis.AIRecommendation,
		summary.TotalAmount,
		summary.ExpenseCount,
		filter.StartDate.Format("Jan 02"),
		now.Format("Jan 02, 2006"),
		analysis.HealthScore)

	// Split long messages if needed
	if len(responseText) > 4000 {
		// Send analysis in parts
		msg1 := tgbotapi.NewMessage(message.Chat.ID, fmt.Sprintf("🤖 **AI Financial Strategy & Analysis**\n\n%s", analysis.AIRecommendation))
		msg1.ParseMode = "Markdown"
		h.api.Send(msg1)

		msg2 := tgbotapi.NewMessage(message.Chat.ID, fmt.Sprintf(
			"📊 **Your Data Summary:**\n"+
			"💰 Total: $%.2f | 📝 %d expenses\n"+
			"📅 Period: %s to %s\n"+
			"🎯 Health Score: %d/10",
			summary.TotalAmount,
			summary.ExpenseCount,
			filter.StartDate.Format("Jan 02"),
			now.Format("Jan 02, 2006"),
			analysis.HealthScore))
		h.api.Send(msg2)

		tipMsg := tgbotapi.NewMessage(message.Chat.ID,
			"💡 **Ask specific questions:**\n"+
			"/strategy how can I save more money?\n"+
			"/strategy what's my biggest spending category?\n"+
			"/strategy am I spending too much on food?")
		h.api.Send(tipMsg)
	} else {
		msg := tgbotapi.NewMessage(message.Chat.ID, responseText)
		msg.ParseMode = "Markdown"
		h.api.Send(msg)
	}
}

func (h *Handlers) parseRelativeDate(dateStr string) (time.Time, error) {
	now := time.Now()
	dateStr = strings.ToLower(strings.TrimSpace(dateStr))

	switch dateStr {
	case "today":
		return now.Truncate(24 * time.Hour), nil
	case "yesterday":
		return now.AddDate(0, 0, -1).Truncate(24 * time.Hour), nil
	case "tomorrow":
		return now.AddDate(0, 0, 1).Truncate(24 * time.Hour), nil
	default:
		// Try to parse as specific date
		return h.parseDate(dateStr)
	}
}

func (h *Handlers) HandleCallbackQuery(callback *tgbotapi.CallbackQuery) {
	// Handle inline keyboard callbacks (for future enhancement)
	callbackResponse := tgbotapi.NewCallback(callback.ID, "Feature coming soon!")
	h.api.Request(callbackResponse)
}
