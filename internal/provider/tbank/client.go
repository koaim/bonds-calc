package tbank

import (
	"context"
	"fmt"
	"slices"

	"github.com/makarychev13/bonds-calc/internal/domain/bond"
	"github.com/makarychev13/bonds-calc/internal/domain/money"
	"opensource.tbank.ru/invest/invest-go/investgo"
	pb "opensource.tbank.ru/invest/invest-go/proto"
)

type Client struct {
	intrumentsCl pb.InstrumentsServiceClient
	pbCl         *investgo.Client
}

func NewClient(ctx context.Context, config investgo.Config, logger investgo.Logger) (*Client, error) {
	client, err := investgo.NewClient(ctx, config, logger)
	if err != nil {
		return nil, err
	}

	pbCl := pb.NewInstrumentsServiceClient(client.Conn)

	return &Client{pbCl, client}, nil
}

func (c *Client) GetCoupons(ctx context.Context, uid string) ([]bond.Coupon, error) {
	res, err := c.intrumentsCl.GetBondCoupons(ctx, &pb.GetBondCouponsRequest{
		InstrumentId: uid,
	})
	if err != nil {
		return nil, err
	}

	coupons := make([]bond.Coupon, len(res.GetEvents()))
	for i, v := range res.GetEvents() {
		coupons[i] = bond.Coupon{
			Date:   v.CouponDate.AsTime(),
			Value:  toMoney(v.PayOneBond),
			Period: v.CouponPeriod,
		}
	}

	return coupons, nil
}

func (c *Client) GetBond(ctx context.Context, uid string) (bond.Bond, error) {
	res, err := c.intrumentsCl.BondBy(ctx, &pb.InstrumentRequest{
		IdType: pb.InstrumentIdType_INSTRUMENT_ID_TYPE_UID,
		Id:     uid,
	})
	if err != nil {
		return bond.Bond{}, err
	}

	return bond.Bond{
		Nominal:      toMoney(res.Instrument.Nominal),
		InitNominal:  toMoney(res.Instrument.InitialNominal),
		Amortization: res.Instrument.AmortizationFlag,
		Currency:     money.RUB,
		MaturityDate: res.Instrument.MaturityDate.AsTime(),
		CallDate:     new(res.Instrument.CallDate.AsTime()),
	}, nil
}

// FindBonds - найти облишации, отсортированные по имени
func (c *Client) FindBonds(ctx context.Context, query string) ([]bond.Info, error) {
	res, err := c.intrumentsCl.FindInstrument(ctx, &pb.FindInstrumentRequest{
		Query:                 query,
		InstrumentKind:        new(pb.InstrumentType_INSTRUMENT_TYPE_BOND),
		ApiTradeAvailableFlag: new(true),
	})
	if err != nil {
		return nil, err
	}

	bonds := make([]bond.Info, len(res.GetInstruments()))
	for i, v := range res.GetInstruments() {
		fmt.Println(v)
		bonds[i] = bond.Info{
			Name:   v.Name,
			UID:    v.Uid,
			ISIN:   v.Isin,
			Ticker: v.Ticker,
		}
	}

	slices.SortFunc(bonds, func(a, b bond.Info) int {
		if a.Name >= b.Name {
			return 1
		}

		return -1
	})

	return bonds, nil
}

func (c *Client) Stop() {
	c.pbCl.Stop()
}
