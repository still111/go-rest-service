package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type YearMonth struct {
	Year  int `json:"year"`
	Month int `json:"month"`
}

type Subscription struct {
	ID                 uuid.UUID
	ServiceName        string
	MonthlyPriceRubles int64
	UserID             uuid.UUID
	Start              YearMonth
	End                *YearMonth
}

func (s Subscription) MarshalJSON() ([]byte, error) {
	w := subscriptionWire{
		ID:          s.ID,
		ServiceName: s.ServiceName,
		Price:       s.MonthlyPriceRubles,
		UserID:      s.UserID,
		StartDate:   formatMonthYear(s.Start),
	}
	if s.End != nil {
		em := formatMonthYear(*s.End)
		w.EndDate = &em
	}
	return json.Marshal(w)
}

func (s *Subscription) UnmarshalJSON(data []byte) error {
	var w subscriptionWire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	start, err := ParseMonthYear(w.StartDate)
	if err != nil {
		return fmt.Errorf("start_date: %w", err)
	}
	var endPtr *YearMonth
	if w.EndDate != nil && strings.TrimSpace(*w.EndDate) != "" {
		end, err := ParseMonthYear(*w.EndDate)
		if err != nil {
			return fmt.Errorf("end_date: %w", err)
		}
		endPtr = &end
	}
	s.ID = w.ID
	s.ServiceName = w.ServiceName
	s.MonthlyPriceRubles = w.Price
	s.UserID = w.UserID
	s.Start = start
	s.End = endPtr
	return nil
}

type subscriptionWire struct {
	ID          uuid.UUID `json:"id,omitempty"`
	ServiceName string    `json:"service_name"`
	Price       int64     `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date"`
	EndDate     *string   `json:"end_date,omitempty"`
}

func formatMonthYear(y YearMonth) string {
	return fmt.Sprintf("%04d-%02d", y.Year, y.Month)
}

func ParseMonthYear(s string) (YearMonth, error) {
	var zero YearMonth
	s = strings.TrimSpace(s)
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return zero, fmt.Errorf("expected YYYY-MM")
	}
	return YearMonth{Year: t.Year(), Month: int(t.Month())}, nil
}

type ErrorBody struct {
	Error string `json:"error"`
}

type PeriodCostResult struct {
	TotalRubles int64     `json:"total_rubles"`
	From        YearMonth `json:"from"`
	To          YearMonth `json:"to"`
}
