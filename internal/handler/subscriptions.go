package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"go-rest-service/internal/model"
	"go-rest-service/internal/service"
	"go-rest-service/internal/store"
)

type SubscriptionsAPI struct {
	Store store.Store
}

func (a *SubscriptionsAPI) Create(w http.ResponseWriter, r *http.Request) {
	var sub model.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		writeErr(r, w, http.StatusBadRequest, err.Error())
		return
	}
	if sub.ID == uuid.Nil {
		sub.ID = uuid.New()
	}
	if err := validateSubscription(&sub); err != nil {
		writeErr(r, w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.Store.Create(r.Context(), sub); err != nil {
		slog.ErrorContext(r.Context(), "handler", "op", "Create", "err", err)
		writeErr(r, w, http.StatusInternalServerError, "failed to save")
		return
	}
	slog.InfoContext(r.Context(), "subscription_created",
		"id", sub.ID.String(),
		"user_id", sub.UserID.String(),
		"service_name", sub.ServiceName,
	)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(&sub)
}

func (a *SubscriptionsAPI) PeriodTotalCost(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fromYM, toYM, err := parseYearMonthRange(q.Get("from_year"), q.Get("from_month"), q.Get("to_year"), q.Get("to_month"))
	if err != nil {
		writeErr(r, w, http.StatusBadRequest, err.Error())
		return
	}
	if periodAfter(fromYM, toYM) {
		writeErr(r, w, http.StatusBadRequest, "period: from is after to")
		return
	}
	userFilter, err := optionalQueryUUID(q, "user_id")
	if err != nil {
		writeErr(r, w, http.StatusBadRequest, err.Error())
		return
	}
	serviceName := strings.TrimSpace(q.Get("service_name"))
	all, err := a.Store.List(r.Context(), userFilter)
	if err != nil {
		slog.ErrorContext(r.Context(), "handler", "op", "PeriodTotalCost_list", "err", err)
		writeErr(r, w, http.StatusInternalServerError, "failed to read")
		return
	}
	var filtered []model.Subscription
	for i := range all {
		if serviceName != "" && !strings.EqualFold(all[i].ServiceName, serviceName) {
			continue
		}
		filtered = append(filtered, all[i])
	}
	total := service.TotalRublesInPeriod(filtered, fromYM, toYM)
	slog.InfoContext(r.Context(), "period_total_cost_computed",
		"total_rubles", total,
		"from_year", fromYM.Year, "from_month", fromYM.Month,
		"to_year", toYM.Year, "to_month", toYM.Month,
		"matched_subscriptions", len(filtered),
	)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(model.PeriodCostResult{
		TotalRubles: total,
		From:        fromYM,
		To:          toYM,
	})
}

func (a *SubscriptionsAPI) List(w http.ResponseWriter, r *http.Request) {
	filter, err := optionalQueryUUID(r.URL.Query(), "user_id")
	if err != nil {
		writeErr(r, w, http.StatusBadRequest, err.Error())
		return
	}
	items, err := a.Store.List(r.Context(), filter)
	if err != nil {
		slog.ErrorContext(r.Context(), "handler", "op", "List", "err", err)
		writeErr(r, w, http.StatusInternalServerError, "failed to read")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

func (a *SubscriptionsAPI) Read(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeErr(r, w, http.StatusBadRequest, "id must be a UUID")
		return
	}
	sub, ok, err := a.Store.Get(r.Context(), id)
	if err != nil {
		slog.ErrorContext(r.Context(), "handler", "op", "Read", "subscription_id", id.String(), "err", err)
		writeErr(r, w, http.StatusInternalServerError, "failed to read")
		return
	}
	if !ok {
		writeErr(r, w, http.StatusNotFound, "not found")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(&sub)
}

func (a *SubscriptionsAPI) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeErr(r, w, http.StatusBadRequest, "id must be a UUID")
		return
	}
	var body model.Subscription
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(r, w, http.StatusBadRequest, err.Error())
		return
	}
	body.ID = id
	if err := validateSubscription(&body); err != nil {
		writeErr(r, w, http.StatusBadRequest, err.Error())
		return
	}
	ok, err := a.Store.Replace(r.Context(), body)
	if err != nil {
		slog.ErrorContext(r.Context(), "handler", "op", "Update", "subscription_id", id.String(), "err", err)
		writeErr(r, w, http.StatusInternalServerError, "failed to save")
		return
	}
	if !ok {
		writeErr(r, w, http.StatusNotFound, "not found")
		return
	}
	slog.InfoContext(r.Context(), "subscription_updated", "id", id.String())
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(&body)
}

func (a *SubscriptionsAPI) Patch(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeErr(r, w, http.StatusBadRequest, "id must be a UUID")
		return
	}
	cur, ok, err := a.Store.Get(r.Context(), id)
	if err != nil {
		slog.ErrorContext(r.Context(), "handler", "op", "Patch_get", "subscription_id", id.String(), "err", err)
		writeErr(r, w, http.StatusInternalServerError, "failed to read")
		return
	}
	if !ok {
		writeErr(r, w, http.StatusNotFound, "not found")
		return
	}

	var patch map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeErr(r, w, http.StatusBadRequest, err.Error())
		return
	}
	if err := applySubscriptionPatch(&cur, patch); err != nil {
		writeErr(r, w, http.StatusBadRequest, err.Error())
		return
	}

	cur.ID = id
	if err := validateSubscription(&cur); err != nil {
		writeErr(r, w, http.StatusBadRequest, err.Error())
		return
	}

	replaced, err := a.Store.Replace(r.Context(), cur)
	if err != nil {
		slog.ErrorContext(r.Context(), "handler", "op", "Patch", "subscription_id", id.String(), "err", err)
		writeErr(r, w, http.StatusInternalServerError, "failed to save")
		return
	}
	if !replaced {
		writeErr(r, w, http.StatusNotFound, "not found")
		return
	}
	slog.InfoContext(r.Context(), "subscription_patched", "id", id.String())
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(&cur)
}

func (a *SubscriptionsAPI) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeErr(r, w, http.StatusBadRequest, "id must be a UUID")
		return
	}
	ok, err := a.Store.Delete(r.Context(), id)
	if err != nil {
		slog.ErrorContext(r.Context(), "handler", "op", "Delete", "subscription_id", id.String(), "err", err)
		writeErr(r, w, http.StatusInternalServerError, "failed to delete")
		return
	}
	if !ok {
		writeErr(r, w, http.StatusNotFound, "not found")
		return
	}
	slog.InfoContext(r.Context(), "subscription_deleted", "id", id.String())
	w.WriteHeader(http.StatusNoContent)
}

func writeErr(r *http.Request, w http.ResponseWriter, code int, msg string) {
	if code >= 400 && code < 500 {
		slog.WarnContext(r.Context(), "client_error", "status", code, "msg", msg)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(model.ErrorBody{Error: msg})
}

func parseYearMonthRange(fy, fm, ty, tm string) (model.YearMonth, model.YearMonth, error) {
	var zero model.YearMonth
	from, err := parseYearMonth(fy, fm)
	if err != nil {
		return zero, zero, err
	}
	to, err := parseYearMonth(ty, tm)
	if err != nil {
		return zero, zero, err
	}
	return from, to, nil
}

func parseYearMonth(ys, ms string) (model.YearMonth, error) {
	var zero model.YearMonth
	y, err := strconv.Atoi(ys)
	if err != nil {
		return zero, errPeriodQuery
	}
	m, err := strconv.Atoi(ms)
	if err != nil {
		return zero, errPeriodQuery
	}
	if m < 1 || m > 12 {
		return zero, errPeriodQuery
	}
	return model.YearMonth{Year: y, Month: m}, nil
}

var errPeriodQuery = errors.New("expected from_year, from_month, to_year, to_month (month 1–12)")

func periodAfter(a, b model.YearMonth) bool {
	return a.Year*12+a.Month > b.Year*12+b.Month
}
