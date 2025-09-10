# Expense Tracker Bot Demo

## Quick Setup & Test

### 1. Get Telegram Bot Token
1. Message [@BotFather](https://t.me/BotFather) on Telegram
2. Send `/newbot`
3. Follow the instructions to get your bot token

### 2. Get Google Gemini API Key (Optional)
1. Visit [Google AI Studio](https://makersuite.google.com/app/apikey)
2. Create an account and get an API key
3. This enables AI strategy features

### 3. Configure Environment
```bash
# Copy and edit configuration
cp .env.example .env

# Edit .env with your tokens:
TELEGRAM_BOT_TOKEN=your_bot_token_here
GEMINI_API_KEY=your_gemini_key_here  # Optional
DATABASE_PATH=./data/expenses.db
LOG_LEVEL=info
```

### 4. Run the Bot
```bash
# Install dependencies
go mod tidy

# Build and run
go build -o telegram-expense-bot ./cmd
./telegram-expense-bot

# Or use make
make run
```

## Testing Commands

Once your bot is running, test these commands in Telegram:

### Basic Functionality
```
/start
/help
/categories
```

### Adding Expenses
```
/add 15.50 food lunch
25 transportation uber ride
$120 entertainment movie tickets for Sarah
```

### Viewing & Searching
```
/list
/summary
/search food
/search last week
/search sarah
```

### Charts (requires some expense data)
```
/chart
/chart category
/chart person
```

### AI Strategy (requires Gemini API key)
```
/strategy
/strategy how can I save more money?
/strategy what's my biggest expense category?
```

## Expected Bot Behavior

### Quick Expense Entry
When you type: `15.50 food lunch`
- Amount: $15.50
- Category: food
- Description: lunch
- Person: self
- Date: today

### Smart Person Detection
When you type: `25 transportation uber ride for Sarah`
- Amount: $25.00
- Category: transportation
- Description: uber ride
- Person: sarah
- Date: today

### Search Features
- `/search food` - Find all food expenses
- `/search 2024-01-15` - Expenses from specific date
- `/search last week` - Recent expenses
- `/search sarah` - Expenses for Sarah

### AI Insights (with API key)
The bot will provide:
- Spending pattern analysis
- Budget recommendations
- Financial health scoring (1-10)
- Personalized action plans
- Answers to specific questions

## Database Structure

The bot automatically creates these tables:
- `users` - Telegram user info
- `expenses` - Individual expense records
- `categories` - Predefined categories

Data is stored in SQLite at `./data/expenses.db`

## Development Tips

### Adding New Commands
1. Add handler to `internal/handlers/handlers.go`
2. Register in `internal/bot/bot.go` switch statement
3. Update help text

### Customizing Categories
Edit the default categories in `internal/database/database.go`

### Chart Customization
Modify chart appearance in `internal/charts/charts.go`

### AI Prompt Tuning
Adjust Gemini AI prompts in `internal/ai/ai.go`

## Troubleshooting

### Common Issues

1. **Bot not responding**: Check token is correct and bot is running
2. **AI features not working**: Verify Gemini API key is set and valid
3. **Database errors**: Ensure write permissions for data directory
4. **Chart generation fails**: Check go-chart dependencies

### Logs
Check console output for detailed error messages with log levels:
- `LOG_LEVEL=debug` for detailed debugging
- `LOG_LEVEL=info` for general information
- `LOG_LEVEL=warn` for warnings only

### Reset Database
```bash
rm ./data/expenses.db
# Database will be recreated on next run
```

## Production Deployment

### Docker
```bash
docker-compose up -d
```

### Systemd Service
```bash
sudo cp expense-bot.service /etc/systemd/system/
sudo systemctl enable expense-bot
sudo systemctl start expense-bot
```

Enjoy tracking your expenses with AI-powered insights! 🎯💰📊
