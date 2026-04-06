package bonds

import (
	"github.com/makarychev13/bonds-calc/internal/domain/bond"
	"github.com/makarychev13/bonds-calc/internal/usecase/bonds"
)

func toPortfolio(req profitRequest) bonds.Portfolio {
	var b []bonds.PortfolioItem

	for _, v := range req.Bonds {
		b = append(b, bonds.PortfolioItem{
			Info: bond.Info{
				Name: v.Info.Name,
				UID:  v.Info.UID,
				ISIN: v.Info.ISIN,
			},
			Count: v.Count,
		})
	}

	return bonds.Portfolio{b}
}

func toProfitResponse(p bonds.Profit) profitResponse {
	res := profitResponse{nil, p.Absolute, p.Relative}

	for _, v := range p.Payments {
		res.Payments = append(res.Payments, payment{v.Date, v.Profit})
	}

	return res
}
