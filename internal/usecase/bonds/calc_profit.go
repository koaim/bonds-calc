package bonds

import (
	"context"
	"fmt"

	"github.com/makarychev13/bonds-calc/internal/core/bond"
	"github.com/makarychev13/bonds-calc/internal/core/portfolio"
)

type ProfitCalculator struct {
	bonds bondsFinder
}

func NewProfitCalculator(bonds bondsFinder) *ProfitCalculator {
	return &ProfitCalculator{bonds}
}

type bondsFinder interface {
	GetEvents(ctx context.Context, uids []bond.ID) (map[bond.ID][]bond.Event, error)
}

func (c *ProfitCalculator) CalcProfit(ctx context.Context, p portfolio.Portfolio) (portfolio.Profit, error) {
	events, err := c.bonds.GetEvents(ctx, p.BondIDs())
	if err != nil {
		return portfolio.Profit{}, fmt.Errorf("getting events: %w", err)
	}

	prf := p.CalcProfit(events)

	return prf, nil
}
