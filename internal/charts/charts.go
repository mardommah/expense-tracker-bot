package charts

import (
	"bytes"
	"fmt"
	"sort"
	"time"

	"github.com/mardommah/telegram-expense-bot/internal/models"

	"github.com/wcharczuk/go-chart/v2"
	"github.com/wcharczuk/go-chart/v2/drawing"
)

type ChartGenerator struct{}

func NewChartGenerator() *ChartGenerator {
	return &ChartGenerator{}
}

// GenerateExpenseTrendChart creates a line chart showing expense trends over time
func (c *ChartGenerator) GenerateExpenseTrendChart(summary *models.ExpenseSummary) ([]byte, error) {
	if len(summary.ByDate) == 0 {
		return nil, fmt.Errorf("no data to chart")
	}

	// Sort dates and prepare data
	var dates []time.Time
	var values []float64

	for dateStr, amount := range summary.ByDate {
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue
		}
		dates = append(dates, date)
		values = append(values, amount)
	}

	// Check if we have enough data points for a trend chart
	if len(dates) < 2 {
		// For single data point, create a simple bar chart instead
		return c.generateSinglePointChart(dates, values, summary.TotalAmount)
	}

	// Sort by date
	for i := 0; i < len(dates); i++ {
		for j := i + 1; j < len(dates); j++ {
			if dates[i].After(dates[j]) {
				dates[i], dates[j] = dates[j], dates[i]
				values[i], values[j] = values[j], values[i]
			}
		}
	}

	graph := chart.Chart{
		Title: "Daily Expense Trend",
		TitleStyle: chart.Style{
			FontColor: chart.ColorBlack,
			FontSize:  14,
		},
		Width:  800,
		Height: 400,
		Background: chart.Style{
			Padding: chart.Box{
				Top:    40,
				Left:   20,
				Right:  20,
				Bottom: 20,
			},
		},
		XAxis: chart.XAxis{
			Name: "Date",
			Style: chart.Style{
				FontSize: 10,
			},
		},
		YAxis: chart.YAxis{
			Name: "Amount ($)",
			Style: chart.Style{
				FontSize: 10,
			},
			ValueFormatter: func(v interface{}) string {
				return fmt.Sprintf("$%.0f", v.(float64))
			},
		},
		Series: []chart.Series{
			chart.TimeSeries{
				Name: "Daily Expenses",
				Style: chart.Style{
					StrokeColor: chart.ColorBlue,
					StrokeWidth: 2,
					DotColor:    chart.ColorBlue,
				},
				XValues: dates,
				YValues: values,
			},
		},
	}

	// Add moving average if we have enough data points
	if len(values) >= 7 {
		movingAvg := c.calculateMovingAverage(values, 7)
		graph.Series = append(graph.Series, chart.TimeSeries{
			Name: "7-day Average",
			Style: chart.Style{
				StrokeColor:     chart.ColorRed,
				StrokeWidth:     1,
				StrokeDashArray: []float64{5, 5},
			},
			XValues: dates[6:], // Skip first 6 points for 7-day average
			YValues: movingAvg,
		})
	}

	graph.Elements = []chart.Renderable{
		chart.Legend(&graph),
	}

	var buffer bytes.Buffer
	err := graph.Render(chart.PNG, &buffer)
	if err != nil {
		return nil, fmt.Errorf("failed to render trend chart: %w", err)
	}

	return buffer.Bytes(), nil
}

// generateSingleCategoryChart creates a simple chart for single category
func (c *ChartGenerator) generateSingleCategoryChart(categoryName string, amount, totalAmount float64) ([]byte, error) {
	graph := chart.BarChart{
		Title: fmt.Sprintf("Expenses by Category\nTotal: $%.2f", totalAmount),
		TitleStyle: chart.Style{
			FontColor: chart.ColorBlack,
			FontSize:  14,
		},
		Background: chart.Style{
			Padding: chart.Box{
				Top:    40,
				Left:   20,
				Right:  20,
				Bottom: 20,
			},
		},
		Width:    800,
		Height:   400,
		BarWidth: 100,
		Bars: []chart.Value{
			{
				Label: fmt.Sprintf("%s\n$%.2f (100%%)", categoryName, amount),
				Value: amount,
			},
		},
		YAxis: chart.YAxis{
			Name: "Amount ($)",
			ValueFormatter: func(v interface{}) string {
				return fmt.Sprintf("$%.0f", v.(float64))
			},
		},
	}

	var buffer bytes.Buffer
	err := graph.Render(chart.PNG, &buffer)
	if err != nil {
		return nil, fmt.Errorf("failed to render single category chart: %w", err)
	}

	return buffer.Bytes(), nil
}

// generateSinglePersonChart creates a simple chart for single person
func (c *ChartGenerator) generateSinglePersonChart(personName string, amount, totalAmount float64) ([]byte, error) {
	graph := chart.BarChart{
		Title: fmt.Sprintf("Expenses by Person\nTotal: $%.2f", totalAmount),
		TitleStyle: chart.Style{
			FontColor: chart.ColorBlack,
			FontSize:  14,
		},
		Background: chart.Style{
			Padding: chart.Box{
				Top:    40,
				Left:   20,
				Right:  20,
				Bottom: 20,
			},
		},
		Width:    800,
		Height:   400,
		BarWidth: 100,
		Bars: []chart.Value{
			{
				Label: fmt.Sprintf("%s\n$%.2f (100%%)", personName, amount),
				Value: amount,
			},
		},
		YAxis: chart.YAxis{
			Name: "Amount ($)",
			ValueFormatter: func(v interface{}) string {
				return fmt.Sprintf("$%.0f", v.(float64))
			},
		},
	}

	var buffer bytes.Buffer
	err := graph.Render(chart.PNG, &buffer)
	if err != nil {
		return nil, fmt.Errorf("failed to render single person chart: %w", err)
	}

	return buffer.Bytes(), nil
}

// GenerateCategoryPieChart creates a pie chart showing expense breakdown by category
func (c *ChartGenerator) GenerateCategoryPieChart(summary *models.ExpenseSummary) ([]byte, error) {
	if len(summary.ByCategory) == 0 {
		return nil, fmt.Errorf("no category data to chart")
	}

	// Check if we have enough categories for a meaningful pie chart
	if len(summary.ByCategory) == 1 {
		// Single category - create a simple display
		var categoryName string
		var amount float64
		for name, amt := range summary.ByCategory {
			categoryName = name
			amount = amt
			break
		}
		return c.generateSingleCategoryChart(categoryName, amount, summary.TotalAmount)
	}

	// Convert map to slice and sort by amount
	type categoryData struct {
		Name   string
		Amount float64
	}

	var categories []categoryData
	for name, amount := range summary.ByCategory {
		categories = append(categories, categoryData{Name: name, Amount: amount})
	}

	sort.Slice(categories, func(i, j int) bool {
		return categories[i].Amount > categories[j].Amount
	})

	// Prepare pie chart values
	var values []chart.Value
	colors := []drawing.Color{
		chart.ColorRed, chart.ColorBlue, chart.ColorGreen, chart.ColorOrange,
		chart.ColorCyan, chart.ColorYellow, drawing.ColorFromHex("800080"), drawing.ColorFromHex("FFC0CB"),
	}

	for i, cat := range categories {
		color := colors[i%len(colors)]
		values = append(values, chart.Value{
			Label: fmt.Sprintf("%s\n$%.2f (%.1f%%)", cat.Name, cat.Amount, 
				(cat.Amount/summary.TotalAmount)*100),
			Value: cat.Amount,
			Style: chart.Style{
				FillColor: color,
				FontSize:  10,
			},
		})
	}

	graph := chart.PieChart{
		Title: fmt.Sprintf("Expenses by Category\nTotal: $%.2f", summary.TotalAmount),
		TitleStyle: chart.Style{
			FontColor: chart.ColorBlack,
			FontSize:  14,
		},
		Width:  800,
		Height: 600,
		Values: values,
	}

	var buffer bytes.Buffer
	err := graph.Render(chart.PNG, &buffer)
	if err != nil {
		return nil, fmt.Errorf("failed to render category chart: %w", err)
	}

	return buffer.Bytes(), nil
}

// GeneratePersonBarChart creates a bar chart showing expenses by person
func (c *ChartGenerator) GeneratePersonBarChart(summary *models.ExpenseSummary) ([]byte, error) {
	if len(summary.ByPerson) == 0 {
		return nil, fmt.Errorf("no person data to chart")
	}

	// Check if we have enough people for a meaningful bar chart
	if len(summary.ByPerson) == 1 {
		// Single person - create a simple display
		var personName string
		var amount float64
		for name, amt := range summary.ByPerson {
			personName = name
			amount = amt
			break
		}
		return c.generateSinglePersonChart(personName, amount, summary.TotalAmount)
	}

	// Convert to sorted slice
	type personData struct {
		Name   string
		Amount float64
	}

	var people []personData
	for name, amount := range summary.ByPerson {
		people = append(people, personData{Name: name, Amount: amount})
	}

	sort.Slice(people, func(i, j int) bool {
		return people[i].Amount > people[j].Amount
	})

	// Prepare bar chart data
	var values []chart.Value
	for _, person := range people {
		values = append(values, chart.Value{
			Label: person.Name,
			Value: person.Amount,
		})
	}

	graph := chart.BarChart{
		Title: fmt.Sprintf("Expenses by Person\nTotal: $%.2f", summary.TotalAmount),
		TitleStyle: chart.Style{
			FontColor: chart.ColorBlack,
			FontSize:  14,
		},
		Background: chart.Style{
			Padding: chart.Box{
				Top:    40,
				Left:   20,
				Right:  20,
				Bottom: 20,
			},
		},
		Width:    800,
		Height:   400,
		BarWidth: 60,
		Bars:     values,
		XAxis: chart.Style{
			FontSize: 10,
		},
		YAxis: chart.YAxis{
			Name: "Amount ($)",
			ValueFormatter: func(v interface{}) string {
				return fmt.Sprintf("$%.0f", v.(float64))
			},
		},
	}

	var buffer bytes.Buffer
	err := graph.Render(chart.PNG, &buffer)
	if err != nil {
		return nil, fmt.Errorf("failed to render person chart: %w", err)
	}

	return buffer.Bytes(), nil
}

// GenerateMonthlyComparisonChart creates a bar chart comparing monthly expenses
func (c *ChartGenerator) GenerateMonthlyComparisonChart(summaries map[string]*models.ExpenseSummary) ([]byte, error) {
	if len(summaries) == 0 {
		return nil, fmt.Errorf("no monthly data to chart")
	}

	// Convert to sorted slice
	type monthData struct {
		Month  string
		Amount float64
	}

	var months []monthData
	for month, summary := range summaries {
		months = append(months, monthData{Month: month, Amount: summary.TotalAmount})
	}

	sort.Slice(months, func(i, j int) bool {
		return months[i].Month < months[j].Month
	})

	// Prepare bar chart data
	var values []chart.Value
	totalAmount := 0.0
	for _, month := range months {
		values = append(values, chart.Value{
			Label: month.Month,
			Value: month.Amount,
		})
		totalAmount += month.Amount
	}

	avgAmount := totalAmount / float64(len(months))

	graph := chart.BarChart{
		Title: fmt.Sprintf("Monthly Expense Comparison\nAverage: $%.2f/month", avgAmount),
		TitleStyle: chart.Style{
			FontColor: chart.ColorBlack,
			FontSize:  14,
		},
		Background: chart.Style{
			Padding: chart.Box{
				Top:    40,
				Left:   20,
				Right:  20,
				Bottom: 20,
			},
		},
		Width:    800,
		Height:   400,
		BarWidth: 80,
		Bars:     values,
		XAxis: chart.Style{
			FontSize: 10,
		},
		YAxis: chart.YAxis{
			Name: "Amount ($)",
			ValueFormatter: func(v interface{}) string {
				return fmt.Sprintf("$%.0f", v.(float64))
			},
		},
	}

	var buffer bytes.Buffer
	err := graph.Render(chart.PNG, &buffer)
	if err != nil {
		return nil, fmt.Errorf("failed to render monthly comparison chart: %w", err)
	}

	return buffer.Bytes(), nil
}

func (c *ChartGenerator) calculateMovingAverage(values []float64, window int) []float64 {
	if len(values) < window {
		return nil
	}

	var result []float64
	for i := window - 1; i < len(values); i++ {
		sum := 0.0
		for j := 0; j < window; j++ {
			sum += values[i-j]
		}
		result = append(result, sum/float64(window))
	}

	return result
}

// GetChartTypeFromName returns a chart type based on the name
func (c *ChartGenerator) GetChartTypeFromName(name string) string {
	switch name {
	case "trend", "line", "daily":
		return "trend"
	case "category", "pie":
		return "category"
	case "person", "people", "bar":
		return "person"
	case "monthly", "month", "comparison":
		return "monthly"
	default:
		return "trend" // default
	}
}

// generateSinglePointChart creates a simple chart for single data points
func (c *ChartGenerator) generateSinglePointChart(dates []time.Time, values []float64, totalAmount float64) ([]byte, error) {
	if len(dates) == 0 || len(values) == 0 {
		return nil, fmt.Errorf("no data points provided")
	}

	date := dates[0]
	amount := values[0]

	// Create a simple bar chart with one bar
	graph := chart.BarChart{
		Title: fmt.Sprintf("Daily Expense\nTotal: $%.2f", totalAmount),
		TitleStyle: chart.Style{
			FontColor: chart.ColorBlack,
			FontSize:  14,
		},
		Background: chart.Style{
			Padding: chart.Box{
				Top:    40,
				Left:   20,
				Right:  20,
				Bottom: 20,
			},
		},
		Width:    800,
		Height:   400,
		BarWidth: 100,
		Bars: []chart.Value{
			{
				Label: date.Format("Jan 02, 2006"),
				Value: amount,
			},
		},
		YAxis: chart.YAxis{
			Name: "Amount ($)",
			ValueFormatter: func(v interface{}) string {
				return fmt.Sprintf("$%.0f", v.(float64))
			},
		},
	}

	var buffer bytes.Buffer
	err := graph.Render(chart.PNG, &buffer)
	if err != nil {
		return nil, fmt.Errorf("failed to render single point chart: %w", err)
	}

	return buffer.Bytes(), nil
}
