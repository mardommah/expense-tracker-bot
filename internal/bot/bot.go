package bot

import (
	"fmt"
	"strings"
	"time"

	"github.com/mardommah/telegram-expense-bot/internal/ai"
	"github.com/mardommah/telegram-expense-bot/internal/database"
	"github.com/mardommah/telegram-expense-bot/internal/handlers"
	"github.com/mardommah/telegram-expense-bot/internal/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/sirupsen/logrus"
)

type Bot struct {
	api      *tgbotapi.BotAPI
	db       database.Database
	handlers *handlers.Handlers
	logger   *logrus.Logger
}

var userSessions = make(map[int64]*handlers.UserSession)

func NewBot(token string, db database.Database, aiAnalyzer *ai.AIAnalyzer) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot: %w", err)
	}

	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	bot := &Bot{
		api:    api,
		db:     db,
		logger: logger,
	}

	bot.handlers = handlers.NewHandlers(bot.api, bot.db, bot.logger, aiAnalyzer)

	return bot, nil
}

func (b *Bot) Start() error {
	b.logger.Printf("Authorized on account %s", b.api.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	for update := range updates {
		go b.handleUpdate(update)
	}

	return nil
}

func (b *Bot) handleUpdate(update tgbotapi.Update) {
	if update.Message != nil {
		b.handleMessage(update.Message)
	} else if update.CallbackQuery != nil {
		b.handleCallbackQuery(update.CallbackQuery)
	}
}

func (b *Bot) handleMessage(message *tgbotapi.Message) {
	userID := message.From.ID

	// Register or update user
	user := &models.User{
		ID:        userID,
		Username:  message.From.UserName,
		FirstName: message.From.FirstName,
		LastName:  message.From.LastName,
	}

	if err := b.db.CreateUser(user); err != nil {
		b.logger.Errorf("Failed to create/update user: %v", err)
	}

	// Handle commands
	if message.IsCommand() {
		b.handleCommand(message)
		return
	}

	// Handle text based on user session state
	b.handleText(message)
}

func (b *Bot) handleCommand(message *tgbotapi.Message) {
	command := message.Command()
	userID := message.From.ID

	b.logger.Infof("User %d executed command: %s", userID, command)

	switch command {
	case "start":
		b.handlers.HandleStart(message)
	case "help":
		b.handlers.HandleHelp(message)
	case "add":
		b.handlers.HandleAddExpense(message)
	case "list":
		b.handlers.HandleListExpenses(message)
	case "search":
		b.handlers.HandleSearchExpenses(message)
	case "summary":
		b.handlers.HandleSummary(message)
	case "chart":
		b.handlers.HandleChart(message)
	case "strategy":
		b.handlers.HandleStrategy(message)
	case "delete":
		b.handlers.HandleDeleteExpense(message)
	case "categories":
		b.handlers.HandleCategories(message)
	default:
		msg := tgbotapi.NewMessage(message.Chat.ID, "Unknown command. Type /help for available commands.")
		b.api.Send(msg)
	}
}

func (b *Bot) handleText(message *tgbotapi.Message) {
	userID := message.From.ID
	session := b.getUserSession(userID)

	switch session.State {
	case "adding_expense":
		b.handlers.HandleExpenseInput(message, session)
	case "searching_expenses":
		b.handlers.HandleSearchInput(message, session)
	default:
		// Try to parse as quick expense entry
		if b.isExpenseEntry(message.Text) {
			b.handlers.HandleQuickExpense(message)
		} else {
			msg := tgbotapi.NewMessage(message.Chat.ID, 
				"I didn't understand that. Try using a command like /add to add an expense, or type something like '15.50 food lunch'.")
			b.api.Send(msg)
		}
	}
}

func (b *Bot) handleCallbackQuery(callback *tgbotapi.CallbackQuery) {
	b.handlers.HandleCallbackQuery(callback)
}

func (b *Bot) getUserSession(userID int64) *handlers.UserSession {
	session, exists := userSessions[userID]
	if !exists || time.Since(session.LastUsed) > 30*time.Minute {
		session = &handlers.UserSession{
			State:    "idle",
			Data:     make(map[string]interface{}),
			LastUsed: time.Now(),
		}
		userSessions[userID] = session
	}
	session.LastUsed = time.Now()
	return session
}

func (b *Bot) isExpenseEntry(text string) bool {
	// Simple heuristic: check if text starts with a number or currency symbol
	text = strings.TrimSpace(text)
	if len(text) == 0 {
		return false
	}

	firstRune := rune(text[0])
	return (firstRune >= '0' && firstRune <= '9') || strings.HasPrefix(text, "$") || strings.HasPrefix(text, "€") || strings.HasPrefix(text, "£")
}

func (b *Bot) Stop() error {
	b.api.StopReceivingUpdates()
	return b.db.Close()
}
