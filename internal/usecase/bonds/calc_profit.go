package bonds

import (
	"context"
	"fmt"
	"time"

	"github.com/makarychev13/bonds-calc/internal/domain/bond"
	"github.com/makarychev13/bonds-calc/internal/domain/money"
)

type Portfolio struct {
	Bonds []PortfolioItem
}

type PortfolioItem struct {
	Info  bond.Info
	Count uint
}

type Profit struct {
	Payments []Payment
	Absolute money.Money
	Relative float32
}

type Payment struct {
	Date   time.Time
	Profit money.Money
}

type ProfitCalculator struct {
	bonds bondsFinder
}

func NewProfitCalculator(bonds bondsFinder) *ProfitCalculator {
	return &ProfitCalculator{bonds}
}

type bondsFinder interface {
	GetBond(ctx context.Context, uid string) (bond.Bond, error)
	GetCoupons(ctx context.Context, uid string) ([]bond.Coupon, error)
}

func (c *ProfitCalculator) CalcProfit(ctx context.Context, p Portfolio) (Profit, error) {
	b, err := c.bonds.GetBond(ctx, p.Bonds[0].Info.UID)
	if err != nil {
		return Profit{}, fmt.Errorf("getting bond '%v': %w", p.Bonds[0].Info.Ticker, err)
	}

	fmt.Println(b)

	coupons, err := c.bonds.GetCoupons(ctx, p.Bonds[0].Info.UID)
	if err != nil {
		return Profit{}, fmt.Errorf("getting coupons '%v': %w", p.Bonds[0].Info.Ticker, err)
	}

	prf := Profit{
		Absolute: money.Money{money.RUB, 0, 0},
	}

	for _, v := range coupons {
		prf.Payments = append(prf.Payments, Payment{v.Date, v.Value.Product(p.Bonds[0].Count)})
		prf.Absolute = prf.Absolute.Add(v.Value.Product(p.Bonds[0].Count))
	}

	return prf, nil
}
