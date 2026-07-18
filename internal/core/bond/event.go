package bond

import (
	"time"

	"github.com/makarychev13/bonds-calc/internal/core/money"
)

type EventType string

const (
	EventTypeCoupon      EventType = "coupon"
	EventTypeMaturity    EventType = "maturity"
	EventTypeCall        EventType = "call"
	EventTypeConversion  EventType = "conversion"
	EventTypeUnspecified EventType = "unspecified"
)

type Event struct {
	Date  time.Time
	Value money.Money
	Type  EventType
}
