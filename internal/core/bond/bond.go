package bond

import (
	"time"

	"github.com/makarychev13/bonds-calc/internal/core/money"
)

const (
	RiskLevelUnknown RiskLevel = iota
	RiskLevelLow
	RiskLevelMedium
	RiskLevelHigh
)

type ID string
type RiskLevel int

type Info struct {
	Name   string
	UID    ID
	ISIN   string
	Ticker string
}

type Bond struct {
	ID           ID
	Nominal      money.Money
	InitNominal  money.Money
	Amortization bool
	RiskLevel    RiskLevel
	Currency     money.Currency
	MaturityDate time.Time
	CallDate     *time.Time
}

type Coupon struct {
	Date   time.Time
	Value  money.Money
	Period int32
}
