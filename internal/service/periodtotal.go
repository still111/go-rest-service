package service

import "go-rest-service/internal/model"

func TotalRublesInPeriod(subs []model.Subscription, from, to model.YearMonth) int64 {
	var sum int64
	for i := range subs {
		sum += subRublesInPeriod(&subs[i], from, to)
	}
	return sum
}

func subRublesInPeriod(sub *model.Subscription, from, to model.YearMonth) int64 {
	if ymBefore(to, from) {
		return 0
	}
	var total int64
	for m := from; ; m = ymAddMonth(m) {
		if subCoversMonth(sub, m) {
			total += sub.MonthlyPriceRubles
		}
		if ymEqual(m, to) {
			break
		}
	}
	return total
}

func subCoversMonth(sub *model.Subscription, m model.YearMonth) bool {
	if ymBefore(m, sub.Start) {
		return false
	}
	if sub.End != nil && ymAfter(m, *sub.End) {
		return false
	}
	return true
}

func ymKey(y model.YearMonth) int {
	return y.Year*12 + y.Month
}

func ymBefore(a, b model.YearMonth) bool {
	return ymKey(a) < ymKey(b)
}

func ymAfter(a, b model.YearMonth) bool {
	return ymKey(a) > ymKey(b)
}

func ymEqual(a, b model.YearMonth) bool {
	return ymKey(a) == ymKey(b)
}

func ymAddMonth(y model.YearMonth) model.YearMonth {
	if y.Month == 12 {
		return model.YearMonth{Year: y.Year + 1, Month: 1}
	}
	return model.YearMonth{Year: y.Year, Month: y.Month + 1}
}
