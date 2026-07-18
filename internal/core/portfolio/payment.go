package portfolio

import (
	"time"

	"github.com/makarychev13/bonds-calc/internal/core/bond"
	"github.com/makarychev13/bonds-calc/internal/core/money"
)

type Profit struct {
	Payments []Payment
	Absolute money.Money
	Relative float32
}

type Payment struct {
	Date   time.Time
	Profit money.Money
	Type   bond.EventType
}
