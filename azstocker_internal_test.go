package azstocker

import (
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/calvinmclean/azstocker/internal/transport"
	"github.com/stretchr/testify/assert"
	"google.golang.org/api/sheets/v4"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/cassette"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/recorder"
)

const (
	cfpFixture    = "cfp_schedule"
	winterFixture = "winter_schedule"
)

func TestParseMonth(t *testing.T) {
	month := func(m time.Month) *time.Month {
		return &m
	}

	tests := []struct {
		input    string
		expected *time.Month
	}{
		{"OCTOBER 2025", month(time.October)},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			out := parseMonth(tt.input)
			if tt.expected == nil && out != nil {
				t.Errorf("expected nil but got %v", *out)
			}
			if tt.expected != nil && out == nil {
				t.Errorf("expected %v but got nil", *tt.expected)
			}
			if *tt.expected != out.Month() {
				t.Errorf("expected %v but got %v", *tt.expected, *out)
			}
		})
	}
}

func TestSortNext(t *testing.T) {
	srv, r := createTestService(t, cfpFixture)
	defer func() {
		assert.NoError(t, r.Stop())
	}()

	stockData, err := Get(srv, CFProgram, []string{
		"Tempe - Kiwanis Lake",
		"Tempe - Tempe Town Lake",
		"Payson - Green Valley Lakes",
	})
	assert.NoError(t, err)

	getNow = func() time.Time {
		return time.Date(2024, time.November, 2, 13, 0, 0, 0, time.UTC)
	}
	defer func() { getNow = time.Now }()

	stockData.SortNext()
	assert.Equal(t, StockingData{
		Calendar{
			WaterName: "Tempe - Kiwanis Lake",
			Data: []Week{
				{Month: 10, Day: 7, Year: 2024, Stock: "Unknown"},
				{Month: 10, Day: 14, Year: 2024, Stock: "None"},
				{Month: 10, Day: 21, Year: 2024, Stock: "Catfish"},
				{Month: 10, Day: 28, Year: 2024, Stock: "None"},
				{Month: 11, Day: 4, Year: 2024, Stock: "Catfish"},
				{Month: 11, Day: 11, Year: 2024, Stock: "None"},
				{Month: 11, Day: 18, Year: 2024, Stock: "None"},
				{Month: 11, Day: 25, Year: 2024, Stock: "None"},
				{Month: 12, Day: 2, Year: 2024, Stock: "None"},
				{Month: 12, Day: 9, Year: 2024, Stock: "Trout"},
				{Month: 12, Day: 16, Year: 2024, Stock: "None"},
				{Month: 12, Day: 23, Year: 2024, Stock: "None"},
				{Month: 12, Day: 30, Year: 2024, Stock: "Trout"},
			},
		},
		Calendar{
			WaterName: "Payson - Green Valley Lakes",
			Data: []Week{
				{Month: 10, Day: 7, Year: 2024, Stock: "None"},
				{Month: 10, Day: 14, Year: 2024, Stock: "Trout"},
				{Month: 10, Day: 21, Year: 2024, Stock: "None"},
				{Month: 10, Day: 28, Year: 2024, Stock: "Trout"},
				{Month: 11, Day: 4, Year: 2024, Stock: "None"},
				{Month: 11, Day: 11, Year: 2024, Stock: "None"},
				{Month: 11, Day: 18, Year: 2024, Stock: "Trout"},
				{Month: 11, Day: 25, Year: 2024, Stock: "None"},
				{Month: 12, Day: 2, Year: 2024, Stock: "Trout"},
				{Month: 12, Day: 9, Year: 2024, Stock: "None"},
				{Month: 12, Day: 16, Year: 2024, Stock: "Trout"},
				{Month: 12, Day: 23, Year: 2024, Stock: "None"},
				{Month: 12, Day: 30, Year: 2024, Stock: "None"},
			},
		},
		Calendar{
			WaterName: "Tempe - Tempe Town Lake",
			Data: []Week{
				{Month: 10, Day: 7, Year: 2024, Stock: "None"},
				{Month: 10, Day: 14, Year: 2024, Stock: "None"},
				{Month: 10, Day: 21, Year: 2024, Stock: "None"},
				{Month: 10, Day: 28, Year: 2024, Stock: "Catfish"},
				{Month: 11, Day: 4, Year: 2024, Stock: "None"},
				{Month: 11, Day: 11, Year: 2024, Stock: "None"},
				{Month: 11, Day: 18, Year: 2024, Stock: "None"},
				{Month: 11, Day: 25, Year: 2024, Stock: "None"},
				{Month: 12, Day: 2, Year: 2024, Stock: "None"},
				{Month: 12, Day: 9, Year: 2024, Stock: "None"},
				{Month: 12, Day: 16, Year: 2024, Stock: "None"},
				{Month: 12, Day: 23, Year: 2024, Stock: "None"},
				{Month: 12, Day: 30, Year: 2024, Stock: "None"},
			},
		},
	}, stockData)
}

func TestSortLast(t *testing.T) {
	srv, r := createTestService(t, cfpFixture)
	defer func() {
		assert.NoError(t, r.Stop())
	}()

	stockData, err := Get(srv, CFProgram, []string{
		"St. Johns - Patterson Ponds",
		"Phoenix - Roadrunner Pond",
		"Buckeye - Sundance Park Lake",
	})
	assert.NoError(t, err)

	getNow = func() time.Time {
		return time.Date(2024, time.November, 2, 13, 0, 0, 0, time.UTC)
	}
	defer func() { getNow = time.Now }()

	stockData.SortLast()
	assert.Equal(t, StockingData{
		Calendar{
			WaterName: "Phoenix - Roadrunner Pond",
			Data: []Week{
				{Month: 10, Day: 7, Year: 2024, Stock: "None"},
				{Month: 10, Day: 14, Year: 2024, Stock: "None"},
				{Month: 10, Day: 21, Year: 2024, Stock: "None"},
				{Month: 10, Day: 28, Year: 2024, Stock: "Catfish"},
				{Month: 11, Day: 4, Year: 2024, Stock: "None"},
				{Month: 11, Day: 11, Year: 2024, Stock: "None"},
				{Month: 11, Day: 18, Year: 2024, Stock: "None"},
				{Month: 11, Day: 25, Year: 2024, Stock: "None"},
				{Month: 12, Day: 2, Year: 2024, Stock: "Trout"},
				{Month: 12, Day: 9, Year: 2024, Stock: "None"},
				{Month: 12, Day: 16, Year: 2024, Stock: "None"},
				{Month: 12, Day: 23, Year: 2024, Stock: "Trout"},
				{Month: 12, Day: 30, Year: 2024, Stock: "None"},
			},
		},
		Calendar{
			WaterName: "Buckeye - Sundance Park Lake",
			Data: []Week{
				{Month: 10, Day: 7, Year: 2024, Stock: "Catfish"},
				{Month: 10, Day: 14, Year: 2024, Stock: "None"},
				{Month: 10, Day: 21, Year: 2024, Stock: "Catfish"},
				{Month: 10, Day: 28, Year: 2024, Stock: "None"},
				{Month: 11, Day: 4, Year: 2024, Stock: "Catfish"},
				{Month: 11, Day: 11, Year: 2024, Stock: "None"},
				{Month: 11, Day: 18, Year: 2024, Stock: "None"},
				{Month: 11, Day: 25, Year: 2024, Stock: "None"},
				{Month: 12, Day: 2, Year: 2024, Stock: "Trout"},
				{Month: 12, Day: 9, Year: 2024, Stock: "None"},
				{Month: 12, Day: 16, Year: 2024, Stock: "Trout"},
				{Month: 12, Day: 23, Year: 2024, Stock: "None"},
				{Month: 12, Day: 30, Year: 2024, Stock: "None"},
			},
		},
		Calendar{
			WaterName: "St. Johns - Patterson Ponds",
			Data: []Week{
				{Month: 10, Day: 7, Year: 2024, Stock: "None"},
				{Month: 10, Day: 14, Year: 2024, Stock: "Trout"},
				{Month: 10, Day: 21, Year: 2024, Stock: "None"},
				{Month: 10, Day: 28, Year: 2024, Stock: "None"},
				{Month: 11, Day: 4, Year: 2024, Stock: "None"},
				{Month: 11, Day: 11, Year: 2024, Stock: "None"},
				{Month: 11, Day: 18, Year: 2024, Stock: "Trout"},
				{Month: 11, Day: 25, Year: 2024, Stock: "None"},
				{Month: 12, Day: 2, Year: 2024, Stock: "None"},
				{Month: 12, Day: 9, Year: 2024, Stock: "None"},
				{Month: 12, Day: 16, Year: 2024, Stock: "None"},
				{Month: 12, Day: 23, Year: 2024, Stock: "None"},
				{Month: 12, Day: 30, Year: 2024, Stock: "None"},
			},
		},
	}, stockData)
}

func TestNextLast(t *testing.T) {
	srv, r := createTestService(t, cfpFixture)
	defer func() {
		assert.NoError(t, r.Stop())
	}()

	stockData, err := Get(srv, CFProgram, []string{"Queen Creek - Mansel Carter Oasis Lake"})
	assert.NoError(t, err)

	getNow = func() time.Time {
		return time.Date(2024, time.November, 2, 13, 0, 0, 0, time.UTC)
	}
	defer func() { getNow = time.Now }()

	t.Run("Last", func(t *testing.T) {
		last := stockData[0].Last()
		assert.Equal(t, Week{
			Month: time.October,
			Day:   21,
			Year:  2024,
			Stock: Catfish,
		}, last)
	})

	t.Run("Last", func(t *testing.T) {
		next := stockData[0].Next()
		assert.Equal(t, Week{
			Month: time.November,
			Day:   4,
			Year:  2024,
			Stock: Catfish,
		}, next)
	})
}

func createTestService(t *testing.T, cassetteName string) (*sheets.Service, *recorder.Recorder) {
	t.Helper()

	r, err := recorder.New(
		"internal/testdata/fixtures/"+cassetteName,
		recorder.WithSkipRequestLatency(true),
		// Don't save API Key in fixtures
		recorder.WithHook(func(i *cassette.Interaction) error {
			parsedURL, err := url.Parse(i.Request.URL)
			if err != nil {
				return err
			}

			query := parsedURL.Query()
			query.Del("key")

			parsedURL.RawQuery = query.Encode()
			i.Request.URL = parsedURL.String()
			return nil
		}, recorder.BeforeSaveHook),
		// Ignore API key in matching. All requests are simple GET requests so we just need to match URL
		recorder.WithMatcher(func(r *http.Request, i cassette.Request) bool {
			query := r.URL.Query()
			query.Del("key")

			r.URL.RawQuery = query.Encode()
			return r.Method == i.Method && r.URL.String() == i.URL
		}),
	)
	assert.NoError(t, err)

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		apiKey = "PLACEHOLDER"
	} else {
		recorder.WithMode(recorder.ModeRecordOnly)(r)
	}

	cacheControl := transport.NewCacheControl(time.Minute, r)
	srv, err := NewService(apiKey, cacheControl)
	assert.NoError(t, err)

	return srv, r
}

func TestParseCalendarDates(t *testing.T) {
	getNow = func() time.Time {
		return time.Date(2026, time.December, 23, 23, 39, 41, 0, time.UTC)
	}
	defer func() { getNow = time.Now }()

	chooseYear := func(months []time.Time) int {
		return chooseCurrentYear(months)
	}

	t.Run("CFP with shifted month columns and date ranges", func(t *testing.T) {
		monthCells := []any{
			"December", "", "", "", "",
			"January", "", "", "",
			"Feburary", "", "", "",
			"March",
		}
		dayCells := []any{
			"30-4", "7-11", "14-18", "21-25", "28-1",
			"4-8", "11/15", "18-22", "25-29",
			"1-5", "8-12", "15-19", "22-26",
			"1-5", "8-12", "15-19", "22-26", "29-2",
		}

		calendar, columns, err := parseCalendarDates(monthCells, dayCells, chooseYear)
		assert.NoError(t, err)
		assert.Equal(t, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17}, columns)
		assert.Equal(t, []Week{
			{Year: 2026, Month: time.November, Day: 30},
			{Year: 2026, Month: time.December, Day: 7},
			{Year: 2026, Month: time.December, Day: 14},
			{Year: 2026, Month: time.December, Day: 21},
			{Year: 2026, Month: time.December, Day: 28},
			{Year: 2027, Month: time.January, Day: 4},
			{Year: 2027, Month: time.January, Day: 11},
			{Year: 2027, Month: time.January, Day: 18},
			{Year: 2027, Month: time.January, Day: 25},
			{Year: 2027, Month: time.February, Day: 1},
			{Year: 2027, Month: time.February, Day: 8},
			{Year: 2027, Month: time.February, Day: 15},
			{Year: 2027, Month: time.February, Day: 22},
			{Year: 2027, Month: time.March, Day: 1},
			{Year: 2027, Month: time.March, Day: 8},
			{Year: 2027, Month: time.March, Day: 15},
			{Year: 2027, Month: time.March, Day: 22},
			{Year: 2027, Month: time.March, Day: 29},
		}, calendar.Data)
	})

	t.Run("Winter with blank separator columns", func(t *testing.T) {
		monthCells := []any{
			"OCTOBER", "", "", "", "", "",
			"NOVEMBER", "", "", "", "",
			"DECEMBER", "", "", "",
			"JANUARY", "", "", "",
			"FEBRUARY", "", "", "",
			"MARCH",
		}
		dayCells := []any{
			"5", "12", "19", "26", "", "",
			"2", "9", "16", "23", "30",
			"7", "14", "21", "28",
			"4", "11", "18", "25",
			"1", "8", "15", "22",
			"1", "8", "15", "22", "29",
		}

		calendar, columns, err := parseCalendarDates(monthCells, dayCells, chooseYear)
		assert.NoError(t, err)
		assert.Equal(t, []int{0, 1, 2, 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27}, columns)
		assert.Equal(t, []Week{
			{Year: 2026, Month: time.October, Day: 5},
			{Year: 2026, Month: time.October, Day: 12},
			{Year: 2026, Month: time.October, Day: 19},
			{Year: 2026, Month: time.October, Day: 26},
			{Year: 2026, Month: time.November, Day: 2},
			{Year: 2026, Month: time.November, Day: 9},
			{Year: 2026, Month: time.November, Day: 16},
			{Year: 2026, Month: time.November, Day: 23},
			{Year: 2026, Month: time.November, Day: 30},
			{Year: 2026, Month: time.December, Day: 7},
			{Year: 2026, Month: time.December, Day: 14},
			{Year: 2026, Month: time.December, Day: 21},
			{Year: 2026, Month: time.December, Day: 28},
			{Year: 2027, Month: time.January, Day: 4},
			{Year: 2027, Month: time.January, Day: 11},
			{Year: 2027, Month: time.January, Day: 18},
			{Year: 2027, Month: time.January, Day: 25},
			{Year: 2027, Month: time.February, Day: 1},
			{Year: 2027, Month: time.February, Day: 8},
			{Year: 2027, Month: time.February, Day: 15},
			{Year: 2027, Month: time.February, Day: 22},
			{Year: 2027, Month: time.March, Day: 1},
			{Year: 2027, Month: time.March, Day: 8},
			{Year: 2027, Month: time.March, Day: 15},
			{Year: 2027, Month: time.March, Day: 22},
			{Year: 2027, Month: time.March, Day: 29},
		}, calendar.Data)
	})
}

func TestGetDataFromRowWithColumns(t *testing.T) {
	s := &sheet{dateColumns: []int{0, 1, 2, 3, 6, 7, 8, 9}}
	calendar := Calendar{Data: []Week{
		{Year: 2026, Month: time.October, Day: 5},
		{Year: 2026, Month: time.October, Day: 12},
		{Year: 2026, Month: time.October, Day: 19},
		{Year: 2026, Month: time.October, Day: 26},
		{Year: 2026, Month: time.November, Day: 2},
		{Year: 2026, Month: time.November, Day: 9},
		{Year: 2026, Month: time.November, Day: 16},
		{Year: 2026, Month: time.November, Day: 23},
	}}

	// trailing empty cells are omitted and blank separator columns are not
	// present in the calendar, so mapping must use the original column indexes
	row := []any{"", "", "", "", "", "", "", "", "", "X"}

	data, err := s.getDataFromRow(row, calendar)
	assert.NoError(t, err)
	assert.Equal(t, Trout, data.Data[7].Stock)
	for _, week := range data.Data[:7] {
		assert.Equal(t, NoneFish, week.Stock)
	}
}
