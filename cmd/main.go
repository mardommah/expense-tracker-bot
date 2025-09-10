package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mardommah/telegram-expense-bot/internal/ai"
	"github.com/mardommah/telegram-expense-bot/internal/bot"
	"github.com/mardommah/telegram-expense-bot/internal/database"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Setup logging
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	// Get configuration from environment
	telegramToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if telegramToken == "" {
		logger.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	if geminiAPIKey == "" {
		logger.Warn("GEMINI_API_KEY not set - AI features will be disabled")
	}

	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "./data/expenses.db"
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel != "" {
		level, err := logrus.ParseLevel(logLevel)
		if err == nil {
			logger.SetLevel(level)
		}
	}

	// Initialize database
	logger.Info("Initializing database...")
	db, err := database.NewSQLiteDB(dbPath)
	if err != nil {
		logger.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize AI analyzer (can be nil if API key not provided)
	var aiAnalyzer *ai.AIAnalyzer
	if geminiAPIKey != "" {
		logger.Info("Initializing AI analyzer with Gemini...")
		aiAnalyzer = ai.NewAIAnalyzer(geminiAPIKey, logger)
		if aiAnalyzer == nil {
			logger.Error("Failed to initialize Gemini AI analyzer")
		}
	}

	// Initialize bot
	logger.Info("Initializing Telegram bot...")
	expenseBot, err := bot.NewBot(telegramToken, db, aiAnalyzer)
	if err != nil {
		logger.Fatalf("Failed to initialize bot: %v", err)
	}

	// Setup graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		logger.Info("Shutting down bot...")
		expenseBot.Stop()
		if aiAnalyzer != nil {
			aiAnalyzer.Close()
		}
		os.Exit(0)
	}()

	// Start bot
	logger.Info("Starting expense tracker bot...")
	if err := expenseBot.Start(); err != nil {
		logger.Fatalf("Failed to start bot: %v", err)
	}
}
