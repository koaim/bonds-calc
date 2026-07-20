package portfolio_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/makarychev13/bonds-calc/internal/core/bond"
	"github.com/makarychev13/bonds-calc/internal/core/money"
	"github.com/makarychev13/bonds-calc/internal/core/portfolio"
)

var (
	prtfl = portfolio.Portfolio{
		Bonds: []portfolio.Item{
			{ID: bond.ID("1"), Count: 1},
			{ID: bond.ID("2"), Count: 3},
		},
	}

	events = map[bond.ID][]bond.Event{
		bond.ID("1"): {
			{
				Date:  time.Now().UTC(),
				Value: money.Money{Currency: "RUB", Units: 10, Nano: 90},
				Type:  bond.EventTypeCoupon,
			},
			{
				Date:  time.Now().UTC(),
				Value: money.Money{Currency: "RUB", Units: 20, Nano: 35},
				Type:  bond.EventTypeCoupon,
			},
			{
				Date:  time.Now().UTC(),
				Value: money.Money{Currency: "RUB", Units: 90, Nano: 30},
				Type:  bond.EventTypeCoupon,
			},
		},
		bond.ID("2"): {
			{
				Date:  time.Now().UTC(),
				Value: money.Money{Currency: "RUB", Units: 10, Nano: 90},
				Type:  bond.EventTypeCoupon,
			},
			{
				Date:  time.Now().UTC(),
				Value: money.Money{Currency: "RUB", Units: 20, Nano: 30},
				Type:  bond.EventTypeCoupon,
			},
			{
				Date:  time.Now().UTC(),
				Value: money.Money{Currency: "RUB", Units: 90, Nano: 30},
				Type:  bond.EventTypeCoupon,
			},
		},
	}
)

func TestCalcProfit(t *testing.T) {
	t.Parallel()

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		prtfl := portfolio.Portfolio{
			Bonds: []portfolio.Item{},
		}

		events := map[bond.ID][]bond.Event{}

		prf := prtfl.CalcProfit(events)
		want := portfolio.Profit{Absolute: money.Money{Currency: "RUB"}}

		if !cmp.Equal(prf, want) {
			t.Fatal(cmp.Diff(prf, want))
		}
	})

	t.Run("check absolute", func(t *testing.T) {
		t.Parallel()

		profit := prtfl.CalcProfit(events)

		want := money.Money{
			Currency: "RUB",
			Units:    486,
			Nano:     5,
		}

		if !cmp.Equal(profit.Absolute, want) {
			t.Fatal(cmp.Diff(profit.Absolute, want))
		}
	})
}
