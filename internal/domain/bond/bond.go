package bond

import (
	"time"

	"github.com/makarychev13/bonds-calc/internal/domain/money"
)

const (
	RiskLevelUnknown RiskLevel = iota
	RiskLevelLow
	RiskLevelMedium
	RiskLevelHigh
)

type RiskLevel int

type Info struct {
	Name   string
	UID    string
	ISIN   string
	Ticker string
}

type Bond struct {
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
