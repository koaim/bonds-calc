package portfolio

import (
	"github.com/makarychev13/bonds-calc/internal/core/bond"
	"github.com/makarychev13/bonds-calc/internal/core/money"
)

type Portfolio struct {
	Bonds []Item
}

type Item struct {
	ID    bond.ID
	Count uint
}

func (p Portfolio) BondIDs() []bond.ID {
	var uids []bond.ID
	for _, v := range p.Bonds {
		uids = append(uids, v.ID)
	}

	return uids
}

func (p Portfolio) CalcProfit(events map[bond.ID][]bond.Event) Profit {
	prf := Profit{Absolute: money.Money{Currency: money.RUB}}

	for _, b := range p.Bonds {
		for _, e := range events[b.ID] {
			payment := Payment{
				Date:   e.Date,
				Profit: e.Value.Product(b.Count),
				Type:   e.Type,
			}

			prf.Payments = append(prf.Payments, payment)
			prf.Absolute = prf.Absolute.Add(payment.Profit)
		}
	}

	return prf
}
