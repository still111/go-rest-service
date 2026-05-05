package handler

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"go-rest-service/internal/model"
)

func validateYearMonthField(ym model.YearMonth, field string) error {
	if ym.Month < 1 || ym.Month > 12 {
		return fmt.Errorf("%s: month must be 1-12", field)
	}
	return nil
}

func endBeforeStart(end, start model.YearMonth) bool {
	return end.Year*12+end.Month < start.Year*12+start.Month
}

func validateSubscription(sub *model.Subscription) error {
	sub.ServiceName = strings.TrimSpace(sub.ServiceName)
	if sub.ServiceName == "" {
		return errors.New("service_name is required")
	}
	if sub.UserID == uuid.Nil {
		return errors.New("user_id is required")
	}
	if sub.MonthlyPriceRubles < 0 {
		return errors.New("price must be a non-negative integer (whole rubles)")
	}
	if err := validateYearMonthField(sub.Start, "start_date"); err != nil {
		return err
	}
	if sub.End != nil {
		if err := validateYearMonthField(*sub.End, "end_date"); err != nil {
			return err
		}
		if endBeforeStart(*sub.End, sub.Start) {
			return errors.New("end_date must not be before start_date")
		}
	}
	return nil
}
