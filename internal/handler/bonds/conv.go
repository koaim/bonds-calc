package bonds

import (
	"github.com/makarychev13/bonds-calc/internal/core/portfolio"
)

func toPortfolio(req profitRequest) portfolio.Portfolio {
	var b []portfolio.Item

	for _, v := range req.Bonds {
		b = append(b, portfolio.Item{
			ID:    v.Info,
			Count: v.Count,
		})
	}

	return portfolio.Portfolio{Bonds: b}
}

func toProfitResponse(p portfolio.Profit) profitResponse {
	res := profitResponse{Payments: nil, Absolute: p.Absolute, Relative: p.Relative}

	for _, v := range p.Payments {
		res.Payments = append(res.Payments, payment{Date: v.Date, Profit: v.Profit, Type: v.Type})
	}

	return res
}
