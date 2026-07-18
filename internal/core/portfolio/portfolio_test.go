package portfolio_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/makarychev13/bonds-calc/internal/core/bond"
	"github.com/makarychev13/bonds-calc/internal/core/portfolio"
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
		if !cmp.Equal(prf, portfolio.Profit{}) {
			t.Fatal(cmp.Diff(prf, portfolio.Profit{}))
		}
	})
}
