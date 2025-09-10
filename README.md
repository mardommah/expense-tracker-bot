# Expense Tracker Telegram Bot

A comprehensive Telegram bot for tracking daily expenses with advanced features including AI-powered financial strategy, graphical analysis, and smart filtering.

## 🎯 Features

### 💰 Expense Management
- **Quick Entry**: Add expenses with simple text like "15.50 food lunch"
- **Guided Entry**: Interactive expense addition with prompts
- **Smart Parsing**: Automatically detects amounts, categories, and persons
- **Person Tracking**: Track expenses for different people ("for Sarah")

### 🔍 Search & Filtering
- **Date-based Search**: Find expenses by specific dates or ranges
- **Category Filtering**: Filter by expense categories (food, transportation, etc.)
- **Person Filtering**: View expenses by specific persons
- **Flexible Queries**: Support for "last week", "this month", etc.

### 📊 Visual Analytics  
- **Trend Charts**: Daily expense trends with moving averages
- **Category Breakdown**: Pie charts showing spending by category
- **Person Analysis**: Bar charts of expenses by person
- **Monthly Comparisons**: Compare spending across months

### 🤖 AI-Powered Insights (Google Gemini)
- **Financial Analysis**: AI-powered spending pattern analysis
- **Budget Recommendations**: Personalized budget optimization suggestions
- **Health Scoring**: Financial health assessment (1-10 scale)
- **Action Plans**: Concrete steps for improving finances
- **Smart Q&A**: Ask specific questions about your spending

### 📱 User Experience
- **Intuitive Commands**: Simple and memorable command structure
- **Smart Responses**: Context-aware replies with helpful tips
- **Error Handling**: Graceful error handling with helpful messages
- **Session Management**: Maintains user state for guided interactions

## 🚀 Quick Start

### Prerequisites
- Go 1.21 or higher
- Telegram Bot Token (from [@BotFather](https://t.me/BotFather))
- Google Gemini API Key (optional, for AI features)

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/mardommah/telegram-expense-bot.git
   cd telegram-expense-bot
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Configure environment**
   ```bash
   cp .env.example .env
   # Edit .env with your tokens
   ```

4. **Build and run**
   ```bash
   go build -o expense-bot ./cmd
   ./expense-bot
   ```

### Environment Variables

```bash
# Required
TELEGRAM_BOT_TOKEN=your_telegram_bot_token_here

# Optional (for AI features)
GEMINI_API_KEY=your_gemini_api_key_here

# Optional (defaults)
DATABASE_PATH=./data/expenses.db
LOG_LEVEL=info
```

## 📖 Usage Guide

### Basic Commands

#### Getting Started
```
/start - Welcome message and introduction
/help - Complete command reference
```

#### Adding Expenses
```
/add - Start guided expense entry
/add 25.50 food lunch - Quick expense addition

# Quick entry formats:
15.50 food lunch
$25 transportation uber ride  
120.00 entertainment movie tickets for Sarah
```

#### Viewing Expenses
```
/list - Show recent expenses (last 30 days)
/summary - Monthly expense summary with breakdowns
```

#### Search & Filtering
```
/search - Show search help
/search food - Find all food expenses
/search sarah - Find expenses for Sarah
/search 2024-01-15 - Find expenses from specific date
/search last week - Find expenses from last week
/search this month - Find expenses from this month
```

#### Visual Analytics
```
/chart - Generate trend chart (default)
/chart trend - Daily expense trend line
/chart category - Category breakdown pie chart  
/chart person - Expenses by person bar chart
```

#### AI Strategy & Insights
```
/strategy - Full AI financial analysis
/strategy how can I save more money? - Ask specific questions
/strategy what's my biggest spending category?
/strategy am I spending too much on food?
```

#### Categories
```
/categories - View all available expense categories
```

### Expense Categories

The bot supports these predefined categories:
- **food** - Meals, groceries, snacks
- **transportation** - Gas, uber, public transport  
- **entertainment** - Movies, games, events
- **healthcare** - Medical, pharmacy, insurance
- **shopping** - Clothes, electronics, misc items
- **bills** - Utilities, phone, rent, subscriptions
- **education** - Books, courses, training
- **other** - Everything else

### Smart Parsing Examples

The bot intelligently parses natural language expense entries:

```
"15.50 food lunch" → $15.50, food category, lunch description, for self
"$25 transportation uber ride" → $25.00, transportation category, uber ride description
"120.00 entertainment movie tickets for Sarah" → $120.00, entertainment category, for Sarah
```

## 🏗️ Architecture

### Project Structure
```
telegram-expense-bot/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── ai/
│   │   └── ai.go              # AI integration (OpenAI)
│   ├── bot/
│   │   └── bot.go             # Core bot logic
│   ├── charts/
│   │   └── charts.go          # Chart generation
│   ├── database/
│   │   └── database.go        # Database layer (SQLite)
│   ├── handlers/
│   │   └── handlers.go        # Command handlers
│   └── models/
│       └── models.go          # Data models
├── configs/
├── docs/
├── .env.example               # Environment template
├── go.mod                     # Go module definition
└── README.md
```

### Key Components

- **Bot Core** (`internal/bot`): Main bot logic, command routing, session management
- **Handlers** (`internal/handlers`): Individual command implementations
- **Database** (`internal/database`): SQLite-based data persistence with indexing
- **AI Integration** (`internal/ai`): Google Gemini AI integration for financial analysis
- **Charts** (`internal/charts`): Chart generation using go-chart library
- **Models** (`internal/models`): Data structures and types

### Database Schema

The bot uses SQLite with the following tables:

- **users**: Telegram user information
- **expenses**: Individual expense records with indexing
- **categories**: Predefined expense categories

## 🔧 Development

### Building
```bash
go build -o expense-bot ./cmd
```

### Running Tests
```bash
go test ./...
```

### Adding New Commands

1. Add command handler to `internal/handlers/handlers.go`
2. Register command in `internal/bot/bot.go` switch statement
3. Update help text and documentation

### Database Migrations

The bot automatically creates and migrates the database schema on startup.

## 📊 AI Features

The bot integrates with Google Gemini Pro to provide:

### Financial Analysis
- Spending pattern recognition
- Budget optimization suggestions  
- Savings opportunity identification
- Financial health scoring
- Personalized action plans

### Smart Insights
- Answers to specific financial questions
- Category-based analysis
- Trend identification
- Comparative analysis

### Privacy & Security
- Expense data is processed locally
- Only aggregated, anonymized data sent to Google Gemini
- No personal information in AI requests
- All data stored locally in SQLite

## 🚀 Deployment

### Docker Deployment
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod tidy
RUN go build -o expense-bot ./cmd

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/expense-bot .
CMD ["./expense-bot"]
```

### Systemd Service
```ini
[Unit]
Description=Expense Tracker Bot
After=network.target

[Service]
Type=simple
User=expensebot
WorkingDirectory=/opt/expense-bot
ExecStart=/opt/expense-bot/expense-bot
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

- Create an [issue](issues) for bug reports or feature requests
- Check existing [issues](issues) before creating new ones
- Provide detailed information including logs and environment details

## 🔮 Roadmap

- [ ] Multi-currency support
- [ ] Recurring expense templates
- [ ] Export functionality (CSV, PDF)
- [ ] Group expense sharing
- [ ] Advanced budgeting tools
- [ ] Integration with banking APIs
- [ ] Mobile app companion
- [ ] Web dashboard

---

**Built with ❤️ using Go and powered by AI**
