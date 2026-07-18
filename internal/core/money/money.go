package money

import (
	"errors"
	"fmt"
)

const (
	RUB Currency = iota + 1
)

var (
	Empty = Money{0, 0, 0}

	ErrNegativeValue = errors.New("negative money")
)

type Currency int

type Money struct {
	Currency Currency
	Units    uint //рубли
	Nano     uint //копейки
}

func New(r, p uint, c Currency) Money {
	return Money{c, r, p}
}

func (m Money) Add(sum Money) Money {
	units := m.Units + sum.Units
	nano := m.Nano + sum.Nano
	if nano > 99 {
		units++
		nano = nano - 100
	}

	return New(units, nano, m.Currency)
}

func (m Money) Sub(sum Money) (Money, error) {
	units := int(m.Units) - int(sum.Units)
	nano := int(m.Nano) - int(sum.Nano)
	if nano < 0 {
		units--
		nano = 100 - (-nano)
	}

	if units < 0 {
		return Money{}, ErrNegativeValue
	}

	return New(uint(units), uint(nano), m.Currency), nil
}

func (m Money) Product(n uint) Money {
	sum := m
	for range n - 1 {
		sum = sum.Add(m)
	}

	return sum
}

func (m Money) String() string {
	return fmt.Sprintf("%v.%vр", m.Units, m.Nano)
}
