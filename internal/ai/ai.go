package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mardommah/telegram-expense-bot/internal/models"

	"github.com/google/generative-ai-go/genai"
	"github.com/sirupsen/logrus"
	"google.golang.org/api/option"
)

type AIAnalyzer struct {
	client *genai.Client
	model  *genai.GenerativeModel
	logger *logrus.Logger
}

func NewAIAnalyzer(apiKey string, logger *logrus.Logger) *AIAnalyzer {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		logger.Errorf("Failed to create Gemini client: %v", err)
		return nil
	}

	model := client.GenerativeModel("models/gemini-2.5-pro")
	// Configure the model for financial analysis
	model.SetTemperature(0.7)
	model.SetMaxOutputTokens(800)

	return &AIAnalyzer{
		client: client,
		model:  model,
		logger: logger,
	}
}

// AnalyzeExpenses generates AI insights and recommendations based on expense data
func (a *AIAnalyzer) AnalyzeExpenses(summary *models.ExpenseSummary, expenses []models.Expense) (*FinancialAnalysis, error) {
	if summary.ExpenseCount == 0 {
		return nil, fmt.Errorf("no expense data to analyze")
	}

	// Prepare expense data for AI analysis
	expenseContext := a.buildExpenseContext(summary, expenses)

	prompt := fmt.Sprintf(`As a financial advisor AI, analyze the following expense data and provide personalized recommendations:

%s

Please provide:
1. **Spending Pattern Analysis**: What trends do you see in my spending?
2. **Budget Recommendations**: Specific suggestions for optimizing my budget
3. **Savings Opportunities**: Areas where I could reduce expenses
4. **Financial Health Score**: Rate my financial habits (1-10) with explanation
5. **Action Plan**: 3 concrete steps I should take this month

Keep the response practical, encouraging, and under 1000 words. Use emojis appropriately.`, expenseContext)

	ctx := context.Background()
	resp, err := a.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		a.logger.Errorf("Failed to get AI response: %v", err)
		return nil, fmt.Errorf("failed to get AI analysis: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no response from AI")
	}

	// Extract text content from response
	var responseText string
	for _, part := range resp.Candidates[0].Content.Parts {
		if textPart, ok := part.(genai.Text); ok {
			responseText += string(textPart)
		}
	}

	analysis := &FinancialAnalysis{
		Summary:          summary,
		AIRecommendation: responseText,
		GeneratedAt:      time.Now(),
	}

	// Extract score if possible
	analysis.HealthScore = a.extractHealthScore(responseText)

	return analysis, nil
}

// GenerateBudgetSuggestion creates AI-powered budget recommendations
func (a *AIAnalyzer) GenerateBudgetSuggestion(summary *models.ExpenseSummary, targetSavings float64) (*BudgetSuggestion, error) {
	totalSpending := summary.TotalAmount
	daysInPeriod := len(summary.ByDate)
	if daysInPeriod == 0 {
		daysInPeriod = 30 // default
	}

	monthlySpending := (totalSpending / float64(daysInPeriod)) * 30

	prompt := fmt.Sprintf(`Create a personalized monthly budget based on this spending data:

Current monthly spending: $%.2f
Target monthly savings: $%.2f
Spending breakdown:
%s

Create a realistic budget that:
1. Reduces spending by the target savings amount
2. Maintains essential expenses
3. Suggests specific cuts in each category
4. Provides motivation and practical tips

Format as a structured budget plan with specific dollar amounts.`,
		monthlySpending, targetSavings, a.formatCategoryBreakdown(summary.ByCategory))

	ctx := context.Background()
	resp, err := a.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("failed to generate budget suggestion: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no budget response from AI")
	}

	// Extract text content from response
	var responseText string
	for _, part := range resp.Candidates[0].Content.Parts {
		if textPart, ok := part.(genai.Text); ok {
			responseText += string(textPart)
		}
	}

	suggestion := &BudgetSuggestion{
		CurrentSpending: monthlySpending,
		TargetSavings:   targetSavings,
		Suggestion:      responseText,
		CreatedAt:       time.Now(),
	}

	return suggestion, nil
}

// GetExpenseInsight provides quick AI insights for specific questions
func (a *AIAnalyzer) GetExpenseInsight(question string, summary *models.ExpenseSummary) (string, error) {
	expenseContext := a.buildBasicContext(summary)

	prompt := fmt.Sprintf(`Based on this expense data:
%s

Answer this question: %s

Keep the response helpful, concise (under 200 words), and include specific numbers from the data where relevant.`,
		expenseContext, question)

	ctx := context.Background()
	resp, err := a.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("failed to get insight: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no insight from AI")
	}

	// Extract text content from response
	var responseText string
	for _, part := range resp.Candidates[0].Content.Parts {
		if textPart, ok := part.(genai.Text); ok {
			responseText += string(textPart)
		}
	}

	return responseText, nil
}

func (a *AIAnalyzer) buildExpenseContext(summary *models.ExpenseSummary, expenses []models.Expense) string {
	var context strings.Builder

	context.WriteString(fmt.Sprintf("**EXPENSE SUMMARY**\n"))
	context.WriteString(fmt.Sprintf("Total Amount: $%.2f\n", summary.TotalAmount))
	context.WriteString(fmt.Sprintf("Number of Expenses: %d\n", summary.ExpenseCount))
	context.WriteString(fmt.Sprintf("Average per Day: $%.2f\n\n", summary.AveragePerDay))

	// Category breakdown
	context.WriteString("**BY CATEGORY**\n")
	for category, amount := range summary.ByCategory {
		percentage := (amount / summary.TotalAmount) * 100
		context.WriteString(fmt.Sprintf("- %s: $%.2f (%.1f%%)\n", category, amount, percentage))
	}

	// Person breakdown
	context.WriteString("\n**BY PERSON**\n")
	for person, amount := range summary.ByPerson {
		percentage := (amount / summary.TotalAmount) * 100
		context.WriteString(fmt.Sprintf("- %s: $%.2f (%.1f%%)\n", person, amount, percentage))
	}

	// Recent trends
	context.WriteString("\n**RECENT EXPENSES** (last 5)\n")
	count := 0
	for _, expense := range expenses {
		if count >= 5 {
			break
		}
		context.WriteString(fmt.Sprintf("- $%.2f on %s (%s) - %s\n",
			expense.Amount, expense.Category, expense.Person,
			expense.Date.Format("Jan 02")))
		count++
	}

	// High/low expenses
	context.WriteString(fmt.Sprintf("\n**EXTREMES**\n"))
	context.WriteString(fmt.Sprintf("Highest expense: $%.2f (%s)\n",
		summary.HighestExpense.Amount, summary.HighestExpense.Description))
	context.WriteString(fmt.Sprintf("Lowest expense: $%.2f (%s)\n",
		summary.LowestExpense.Amount, summary.LowestExpense.Description))

	return context.String()
}

func (a *AIAnalyzer) buildBasicContext(summary *models.ExpenseSummary) string {
	var context strings.Builder

	context.WriteString(fmt.Sprintf("Total: $%.2f, Count: %d, Avg/day: $%.2f\n",
		summary.TotalAmount, summary.ExpenseCount, summary.AveragePerDay))

	context.WriteString("Categories: ")
	for category, amount := range summary.ByCategory {
		percentage := (amount / summary.TotalAmount) * 100
		context.WriteString(fmt.Sprintf("%s: $%.2f (%.1f%%), ", category, amount, percentage))
	}

	return context.String()
}

func (a *AIAnalyzer) formatCategoryBreakdown(categories map[string]float64) string {
	var breakdown strings.Builder
	for category, amount := range categories {
		breakdown.WriteString(fmt.Sprintf("- %s: $%.2f\n", category, amount))
	}
	return breakdown.String()
}

func (a *AIAnalyzer) extractHealthScore(content string) int {
	// Try to extract a score from the AI response
	// Look for patterns like "8/10", "Score: 7", etc.
	content = strings.ToLower(content)

	// Simple extraction logic - look for numbers followed by /10 or "score"
	if strings.Contains(content, "/10") {
		// Try to find the number before /10
		parts := strings.Split(content, "/10")
		if len(parts) > 0 {
			// Look for the last digit before /10
			for i := len(parts[0]) - 1; i >= 0; i-- {
				if parts[0][i] >= '0' && parts[0][i] <= '9' {
					return int(parts[0][i] - '0')
				}
			}
		}
	}

	return 7 // Default score if we can't extract one
}

// Close properly closes the Gemini client
func (a *AIAnalyzer) Close() error {
	if a.client != nil {
		return a.client.Close()
	}
	return nil
}

// Data structures for AI responses
type FinancialAnalysis struct {
	Summary          *models.ExpenseSummary `json:"summary"`
	AIRecommendation string                 `json:"ai_recommendation"`
	HealthScore      int                    `json:"health_score"`
	GeneratedAt      time.Time              `json:"generated_at"`
}

type BudgetSuggestion struct {
	CurrentSpending float64   `json:"current_spending"`
	TargetSavings   float64   `json:"target_savings"`
	Suggestion      string    `json:"suggestion"`
	CreatedAt       time.Time `json:"created_at"`
}
