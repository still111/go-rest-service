package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"go-rest-service/internal/model"
)

var allowedPatchKeys = map[string]struct{}{
	"service_name": {},
	"price":        {},
	"user_id":      {},
	"start_date":   {},
	"end_date":     {},
}

func applySubscriptionPatch(cur *model.Subscription, patch map[string]json.RawMessage) error {
	if len(patch) == 0 {
		return errors.New("patch body must contain at least one field")
	}
	for k := range patch {
		if k == "id" {
			return errors.New("id cannot be patched")
		}
		if _, ok := allowedPatchKeys[k]; !ok {
			return fmt.Errorf("unknown field: %s", k)
		}
	}

	if raw, ok := patch["service_name"]; ok {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return fmt.Errorf("service_name: invalid JSON type")
		}
		cur.ServiceName = strings.TrimSpace(s)
	}
	if raw, ok := patch["price"]; ok {
		var p int64
		if err := json.Unmarshal(raw, &p); err != nil {
			return fmt.Errorf("price: invalid JSON type")
		}
		cur.MonthlyPriceRubles = p
	}
	if raw, ok := patch["user_id"]; ok {
		var u uuid.UUID
		if err := json.Unmarshal(raw, &u); err != nil {
			return fmt.Errorf("user_id: invalid UUID")
		}
		cur.UserID = u
	}
	if raw, ok := patch["start_date"]; ok {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return fmt.Errorf("start_date: invalid JSON type")
		}
		ym, err := model.ParseMonthYear(s)
		if err != nil {
			return err
		}
		cur.Start = ym
	}
	if raw, ok := patch["end_date"]; ok {
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("end_date: invalid JSON")
		}
		if v == nil {
			cur.End = nil
		} else {
			s, ok := v.(string)
			if !ok {
				return fmt.Errorf("end_date: must be string or null")
			}
			s = strings.TrimSpace(s)
			if s == "" {
				cur.End = nil
			} else {
				ym, err := model.ParseMonthYear(s)
				if err != nil {
					return err
				}
				cur.End = &ym
			}
		}
	}
	return nil
}
