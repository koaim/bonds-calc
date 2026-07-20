package tbank

import (
	"github.com/makarychev13/bonds-calc/internal/core/bond"
	"github.com/makarychev13/bonds-calc/internal/core/money"
	investapi "opensource.tbank.ru/invest/invest-go/proto"
	pb "opensource.tbank.ru/invest/invest-go/proto"
)

func toMoney(m *investapi.MoneyValue) money.Money {
	common := m.Units*1_000_000_000 + int64(m.Nano)
	units := common / 1_000_000_000
	nano := (common % 1_000_000_000) / 10_000_000

	return money.Money{
		Units:    uint(units),
		Nano:     uint(nano),
		Currency: m.Currency,
	}
}

func toEventType(t pb.GetBondEventsRequest_EventType) bond.EventType {
	switch t {
	case pb.GetBondEventsRequest_EVENT_TYPE_CPN:
		return bond.EventTypeCoupon
	case pb.GetBondEventsRequest_EVENT_TYPE_CALL:
		return bond.EventTypeCall
	case pb.GetBondEventsRequest_EVENT_TYPE_MTY:
		return bond.EventTypeMaturity
	case pb.GetBondEventsRequest_EVENT_TYPE_CONV:
		return bond.EventTypeConversion
	default:
		return bond.EventTypeUnspecified
	}
}
