package tbank

import (
	"github.com/makarychev13/bonds-calc/internal/domain/money"
	investapi "opensource.tbank.ru/invest/invest-go/proto"
)

func toMoney(m *investapi.MoneyValue) money.Money {
	common := m.Units*1_000_000_000 + int64(m.Nano)
	units := common / 1_000_000_000
	nano := (common % 1_000_000_000) / 10_000_000

	return money.Money{
		Units:    uint(units),
		Nano:     uint(nano),
		Currency: money.RUB,
	}
}
