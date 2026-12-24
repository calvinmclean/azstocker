package azstocker

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
	googleHTTP "google.golang.org/api/transport/http"
)

// override for setting time in tests
var getNow = time.Now

const (
	springSummerStockingSheetID   = "1S5wsDfGzEInV64UKjUPzexAe2KOO1KocfB4dJH7oVrs"
	springSummerStockingSheetName = "%d Spring/Summer"

	winterStockingSheetID   = "1PZuTV-zi5vMdxaMSnGx6c-QxeQQm-6DRQJJPKAZDjZM"
	winterStockingSheetName = "%d-%d"

	cfpStockingSheetID   = "1xJYPRrX2Gb7ACr6HxPB7mlsCw9K8NvClLfBIw7qjTcA"
	cfpStockingSheetName = "CFP Stocking Calendar Schedule"
)

const (
	CFProgram           Program = "cfp"
	WinterProgram       Program = "winter"
	SpringSummerProgram Program = "springsummer"
)

const (
	Catfish     Fish = "Catfish"
	Trout       Fish = "Trout"
	UnknownFish Fish = "Unknown"
	NoneFish    Fish = "None"
)

var azTime = time.FixedZone("AZ", -7*3600)

// Fish is the type of fish that is stocked
type Fish string

// ParseFish parses a string to a Fish type
func ParseFish(f string) Fish {
	switch strings.ToLower(f) {
	case "x", "t":
		return Trout
	case "c":
		return Catfish
	case "":
		return NoneFish
	default:
		return UnknownFish
	}
}

// Program is an enum type for AZ GFD stocking programs: cfp (community fishing program), winter,
// spring, and summer (spring/summer are the same)
type Program string

// ParseProgram parses a string to return a valid Program
func ParseProgram(p string) (Program, error) {
	switch strings.ToLower(p) {
	case string(CFProgram):
		return CFProgram, nil
	case string(WinterProgram):
		return WinterProgram, nil
	case string(SpringSummerProgram), "spring", "summer":
		return SpringSummerProgram, nil
	default:
		return "", errors.New("unknown program")
	}
}

// Week represents a date on the calendar and shows stocking data for that week range
type Week struct {
	Month time.Month
	Day   int
	Year  int
	Stock Fish
}

// Time creates a time.Time from the Year, Month, and Date of stocking
func (s Week) Time() time.Time {
	return time.Date(s.Year, s.Month, s.Day, 0, 0, 0, 0, azTime)
}

func (s Week) HumanTime() string {
	return humanize.RelTime(s.Time(), getNow(), "ago", "from now")
}

// String formats the Week to show the date and stocking data
func (s Week) String() string {
	if s.Year == 0 && s.Day == 0 {
		return "No Data"
	}
	return fmt.Sprintf("%d %s %d: %q", s.Year, s.Month.String(), s.Day, s.Stock)
}

// Calendar is and ordered list of Weeks and shows all available stocking data for a specific water
type Calendar struct {
	WaterName string
	Data      []Week
}

// String formats the Calendar and excludes non-stocked dates
func (s Calendar) String() string {
	return s.Format(false)
}

// Format all dates in the Calendar. If hideEmpty is set, it will exclude non-stocking days
func (s Calendar) Format(hideEmpty bool) string {
	var sb strings.Builder
	for _, data := range s.Data {
		if hideEmpty && data.Stock == NoneFish {
			continue
		}
		sb.WriteString(data.String())
		sb.WriteString("\n")
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

// DetailFormat creates string with detailed explanation of the Calendar and accepts a few boolean controls
func (s Calendar) DetailFormat(showAll, showAllStock, next, last bool) string {
	var sb strings.Builder

	// if all are unset, default to just printing scheduled times
	if !showAll && !showAllStock && !next && !last {
		sb.WriteString(s.Format(false))
		return sb.String()
	}

	if showAll {
		sb.WriteString(s.Format(false))
		sb.WriteString("\n")
	} else if showAllStock {
		sb.WriteString(s.Format(true))
		sb.WriteString("\n")
	}

	if last {
		sb.WriteString("Last: ")
		sb.WriteString(s.Last().String())
		sb.WriteString("\n")
	}
	if next {
		sb.WriteString("Next:")
		sb.WriteString(s.Next().String())
	}

	return sb.String()
}

// Next returns the closest upcoming StockingData based on the current time
func (s Calendar) Next() Week {
	now := getNow().In(azTime)

	for _, data := range s.Data {
		if data.Stock == NoneFish || data.Stock == UnknownFish {
			continue
		}
		if data.Time().After(now) {
			return data
		}
	}

	return Week{}
}

// Last returns the most recent StockingData based on the current time
func (s Calendar) Last() Week {
	now := getNow().In(azTime)

	for _, data := range slices.Backward(s.Data) {
		if data.Stock == NoneFish {
			continue
		}
		if data.Time().Before(now) {
			return data
		}
	}

	return Week{}
}

// StockingData is a slice of stocking Calendars for different waters
type StockingData []Calendar

// Sort allows sorting the data by a compare function and will sort alphabetically if compare is equal
func (s StockingData) Sort(compare func(Calendar, Calendar) int) {
	slices.SortFunc(s, func(a, b Calendar) int {
		comp := compare(a, b)
		if comp == 0 {
			comp = strings.Compare(a.WaterName, b.WaterName)
		}
		return comp
	})
}

// SortNext sorts by closest upcoming stocking dates
func (s StockingData) SortNext() {
	s.Sort(func(c1, c2 Calendar) int {
		c1Next := c1.Next()
		c2Next := c2.Next()
		if c1Next.Year == 0 {
			return 1
		}
		if c2Next.Year == 0 {
			return -1
		}
		return c1Next.Time().Compare(c2Next.Time())
	})
}

// SortLast sorts by most-recently stocked waters
func (s StockingData) SortLast() {
	// sort reverse since we are looking for largest time first
	s.Sort(func(c1, c2 Calendar) int {
		c1Next := c1.Last()
		c2Next := c2.Last()
		if c1Next.Year == 0 {
			return 1
		}
		if c2Next.Year == 0 {
			return -1
		}
		return c2Next.Time().Compare(c1Next.Time())
	})
}

type sheet struct {
	srv             *sheets.Service
	spreadsheetID   string
	sheetName       string
	backupSheetName string

	// A1 notation range to get water name and schedule
	scheduleRange string
	// A1 notation range to get dates
	dateRange string

	// scheduleYear is the start year encoded in the selected sheet name, if any
	scheduleYear int
	// dateColumns maps each Calendar.Data entry to its 0-based column in the date row
	dateColumns []int
}

// create a new Sheet depending on the required program
func newSheet(srv *sheets.Service, program Program) *sheet {
	year := getNow().Year()
	switch program {
	case CFProgram:
		return &sheet{
			srv:           srv,
			spreadsheetID: cfpStockingSheetID,
			sheetName:     cfpStockingSheetName,
			scheduleRange: "A11:Z",
			dateRange:     "B8:9",
		}
	case WinterProgram:
		return &sheet{
			srv:             srv,
			spreadsheetID:   winterStockingSheetID,
			sheetName:       fmt.Sprintf(winterStockingSheetName, year, year+1),
			backupSheetName: fmt.Sprintf(winterStockingSheetName, year-1, year),
			scheduleRange:   "A9:AD",
			dateRange:       "B4:5",
		}
	case SpringSummerProgram:
		return &sheet{
			srv:             srv,
			spreadsheetID:   springSummerStockingSheetID,
			sheetName:       fmt.Sprintf(springSummerStockingSheetName, year),
			backupSheetName: fmt.Sprintf(springSummerStockingSheetName, year-1),
			scheduleRange:   "A9:AD",
			dateRange:       "B4:5",
		}
	default:
		return nil
	}
}

func (s *sheet) getDataForWaters(waterNames []string) (StockingData, error) {
	lowerCaseWaterNames := []string{}
	for _, w := range waterNames {
		lowerCaseWaterNames = append(lowerCaseWaterNames, strings.ToLower(w))
	}

	stockingCalendar, err := s.initializeCalendar()
	if err != nil {
		return nil, fmt.Errorf("error initializing calendar: %w", err)
	}

	data, err := s.getStockingData(stockingCalendar, lowerCaseWaterNames)
	if err != nil {
		return nil, fmt.Errorf("error finding water rows: %w", err)
	}
	return data, nil
}

// getSheet attempts to get the sheet and uses the backup name if it fails
// set the input to true to use the main name and fall back to default
func (s *sheet) getSheet(firstRequest bool, targetRange string) (*sheets.ValueRange, error) {
	sheetName := s.sheetName
	if !firstRequest {
		sheetName = s.backupSheetName
	}
	readRange := fmt.Sprintf("%s!%s", sheetName, targetRange)
	resp, err := s.srv.Spreadsheets.Values.Get(s.spreadsheetID, readRange).Do()
	if err != nil {
		if firstRequest {
			return s.getSheet(false, targetRange)
		}
		return nil, fmt.Errorf("error getting data from sheet: %w", err)
	}

	if year := parseYearFromSheetName(sheetName); year > 0 {
		s.scheduleYear = year
	}

	return resp, nil
}

func parseYearFromSheetName(sheetName string) int {
	fields := strings.FieldsFunc(sheetName, func(r rune) bool {
		return r == '-' || r == ' '
	})
	if len(fields) == 0 {
		return 0
	}

	year, err := strconv.Atoi(fields[0])
	if err != nil || year < 2000 {
		return 0
	}
	return year
}

// getStockingData parses a sheet to populate the provided Calendar dates with stocking data for specified waters.
func (s *sheet) getStockingData(stockingCalendar Calendar, waterNames []string) (StockingData, error) {
	resp, err := s.getSheet(true, s.scheduleRange)
	if err != nil {
		return nil, fmt.Errorf("error getting data from sheet: %w", err)
	}

	result := []Calendar{}
	for _, row := range resp.Values {
		if len(row) < 2 {
			continue
		}

		waterName := cellAsString(row[0])
		if waterName == "" {
			continue
		}
		if len(waterNames) > 0 && !slices.Contains(waterNames, strings.ToLower(waterName)) {
			continue
		}

		data, err := s.getDataFromRow(row[1:], stockingCalendar)
		if err != nil {
			// TODO: This is not best practice...
			log.Printf("error getting data for row %q: %v", waterName, err)
			continue
		}
		data.WaterName = waterName
		result = append(result, data)
	}

	return result, nil
}

// getDataFromRow parses a row and adds stocking data to the provided Calendar dates
func (s *sheet) getDataFromRow(row []any, stockingCalendar Calendar) (Calendar, error) {
	columns := s.dateColumns
	if len(columns) != len(stockingCalendar.Data) {
		// Fallback for callers that did not initialize the calendar through the sheet
		columns = make([]int, len(stockingCalendar.Data))
		for i := range columns {
			columns[i] = i
		}
	}

	result := Calendar{Data: make([]Week, 0, len(stockingCalendar.Data))}
	for i, dateItem := range stockingCalendar.Data {
		col := columns[i]
		dateItem.Stock = NoneFish
		if col < len(row) {
			dateItem.Stock = ParseFish(cellAsString(row[col]))
		}
		result.Data = append(result.Data, dateItem)
	}
	return result, nil
}

type parsedDateCell struct {
	col   int
	week  Week
	wraps bool // the range spans into the next month
}

// initializeCalendar parses the date rows of the Sheet to initialize the Calendar dates
func (s *sheet) initializeCalendar() (Calendar, error) {
	resp, err := s.getSheet(true, s.dateRange)
	if err != nil {
		return Calendar{}, fmt.Errorf("error getting data from sheet: %w", err)
	}

	if len(resp.Values) != 2 {
		return Calendar{}, fmt.Errorf("expected 2 rows but got %d", len(resp.Values))
	}

	monthCells := resp.Values[0]
	dayCells := resp.Values[1]

	calendar, columns, err := parseCalendarDates(monthCells, dayCells, s.chooseCurrentYear)
	if err != nil {
		return Calendar{}, err
	}
	s.dateColumns = columns

	return calendar, nil
}

func parseCalendarDates(monthCells, dayCells []any, chooseYear func([]time.Time) int) (Calendar, []int, error) {
	months := []time.Time{}
	monthColumns := []int{}
	for i, month := range monthCells {
		m := parseMonth(cellAsString(month))
		if m != nil {
			months = append(months, *m)
			monthColumns = append(monthColumns, i)
		}
	}
	if len(months) == 0 {
		return Calendar{}, nil, fmt.Errorf("no months found in calendar")
	}

	years := make([]int, len(months))
	year := chooseYear(months)
	for i, m := range months {
		if m.Year() != 0 {
			year = m.Year()
		} else if i > 0 && m.Month() < months[i-1].Month() {
			year++
		}
		years[i] = year
	}

	entries := []parsedDateCell{}
	for col, dateCell := range dayCells {
		date := cellAsString(dateCell)
		if date == "" {
			continue
		}

		day, endDay, err := parseDayRange(date)
		if err != nil {
			continue
		}

		monthIndex := -1
		for i, monthCol := range monthColumns {
			if monthCol <= col {
				monthIndex = i
			} else {
				break
			}
		}
		if monthIndex < 0 {
			continue
		}

		entries = append(entries, parsedDateCell{
			col: col,
			week: Week{
				Year:  years[monthIndex],
				Month: months[monthIndex].Month(),
				Day:   day,
			},
			wraps: endDay != 0 && day > endDay,
		})
	}

	// A month header normally marks the first week of that month, but if the
	// first week starts in the previous month (e.g. "30-4" under December),
	// move it back to the previous month when it is out of order.
	for i := range entries {
		if !entries[i].wraps {
			continue
		}

		current := entries[i].week.Time()
		outOfOrder := false
		if i > 0 && !current.After(entries[i-1].week.Time()) {
			outOfOrder = true
		}
		if i+1 < len(entries) && !current.Before(entries[i+1].week.Time()) {
			outOfOrder = true
		}
		if !outOfOrder {
			continue
		}

		previousMonth := time.Date(entries[i].week.Year, entries[i].week.Month-1, entries[i].week.Day, 0, 0, 0, 0, azTime)
		candidate := previousMonth
		if i > 0 && !candidate.After(entries[i-1].week.Time()) {
			continue
		}
		if i+1 < len(entries) && !candidate.Before(entries[i+1].week.Time()) {
			continue
		}

		entries[i].week.Year = previousMonth.Year()
		entries[i].week.Month = previousMonth.Month()
		entries[i].week.Day = previousMonth.Day()
	}

	result := Calendar{Data: make([]Week, 0, len(entries))}
	columns := make([]int, 0, len(entries))
	for _, entry := range entries {
		result.Data = append(result.Data, entry.week)
		columns = append(columns, entry.col)
	}

	return result, columns, nil
}

func parseDayRange(date string) (int, int, error) {
	parts := strings.FieldsFunc(date, func(r rune) bool {
		return r == '-' || r == '/'
	})
	if len(parts) == 0 {
		return 0, 0, fmt.Errorf("invalid date %q", date)
	}

	day, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, err
	}

	endDay := 0
	if len(parts) > 1 {
		if parsedEnd, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
			endDay = parsedEnd
		}
	}
	return day, endDay, nil
}

func (s *sheet) chooseCurrentYear(months []time.Time) int {
	if len(months) > 0 && months[0].Year() != 0 {
		return months[0].Year()
	}
	if s.scheduleYear != 0 {
		return s.scheduleYear
	}
	return chooseCurrentYear(months)
}

// chooseCurrentYear helps decide what year it is. If a parsed year exists in a month use that. Othwise, determine
// best guess based on current month range
func chooseCurrentYear(months []time.Time) int {
	if len(months) > 0 && months[0].Year() != 0 {
		return months[0].Year()
	}

	if len(months) == 0 {
		return getNow().Year()
	}

	now := getNow()
	month1, month2 := months[0].Month(), months[len(months)-1].Month()

	// if first month is > last, then the schedule spans into the next year
	if month1 > month2 {
		if now.Month() >= month1 {
			return now.Year()
		}
		if now.Month() <= month2 {
			return now.Year() - 1
		}
	}

	return now.Year()
}

// NewService is a shortcut for creating a sheets.Service using an API key and a custom HTTP RoundTripper.
// If RoundTripper is not provided, http.DefaultTransport will be used
func NewService(apiKey string, rt http.RoundTripper) (*sheets.Service, error) {
	transport, err := googleHTTP.NewTransport(context.Background(), rt, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("error creating transport: %w", err)
	}
	client := &http.Client{Transport: transport}

	googleClient, _, err := googleHTTP.NewClient(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("error creating client: %w", err)
	}

	srv, err := sheets.NewService(context.Background(), option.WithHTTPClient(googleClient))
	if err != nil {
		return nil, fmt.Errorf("error creating service: %w", err)
	}

	return srv, nil
}

// Get will parse the Google Sheet for the specified Program. If waters are provided, it will only return data
// for these waters. Otherwise, it provides for all
func Get(srv *sheets.Service, program Program, waters []string) (StockingData, error) {
	sheet := newSheet(srv, program)
	if sheet == nil {
		return nil, fmt.Errorf("unable to initialize sheet for program %q", program)
	}

	stockData, err := sheet.getDataForWaters(waters)
	if err != nil {
		return nil, err
	}
	return stockData, nil
}

func cellAsString(cell any) string {
	cellStr, ok := cell.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(cellStr)
}

var monthMap = map[string]time.Month{
	"january":  time.January,
	"february": time.February,
	// Typo in CFP sheet
	"feburary":  time.February,
	"march":     time.March,
	"april":     time.April,
	"may":       time.May,
	"june":      time.June,
	"july":      time.July,
	"august":    time.August,
	"september": time.September,
	"october":   time.October,
	"november":  time.November,
	"december":  time.December,
}

// parseMonth parses a string like "OCTOBER 2025" or "OCTOBER" and returns a Time holding the month/year
func parseMonth(in string) *time.Time {
	parts := strings.Split(in, " ")
	if len(parts) == 0 {
		return nil
	}

	month, ok := monthMap[strings.ToLower(parts[0])]
	if !ok {
		return nil
	}

	// Set day to 15 to avoid rolling over to previous month somehow
	date := time.Date(0, month, 15, 0, 0, 0, 0, time.UTC)
	if len(parts) == 2 {
		year, err := strconv.Atoi(parts[1])
		if err == nil {
			date = date.AddDate(year, 0, 0)
		}
	}

	return &date
}
