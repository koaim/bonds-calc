package tbank

import (
	"context"
	"slices"
	"sync"

	"github.com/makarychev13/bonds-calc/internal/core/bond"
	"github.com/makarychev13/bonds-calc/internal/core/money"
	"golang.org/x/sync/errgroup"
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

func (c *Client) GetCoupons(ctx context.Context, uid bond.ID) ([]bond.Coupon, error) {
	res, err := c.intrumentsCl.GetBondCoupons(ctx, &pb.GetBondCouponsRequest{
		InstrumentId: string(uid),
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

func (c *Client) GetEvents(ctx context.Context, uids []bond.ID) (map[bond.ID][]bond.Event, error) {
	var events sync.Map

	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(5)

	for _, uid := range uids {
		g.Go(func() error {
			res, err := c.intrumentsCl.GetBondEvents(gCtx, &pb.GetBondEventsRequest{
				InstrumentId: string(uid),
			})
			if err != nil {
				return err
			}

			var items []bond.Event
			for _, v := range res.GetEvents() {
				if v.GetEventType() != pb.GetBondEventsRequest_EVENT_TYPE_MTY {
					continue
				}

				pay := toMoney(v.GetPayOneBond())
				if pay.Units == 0 && pay.Nano == 0 {
					continue
				}

				items = append(items, bond.Event{
					Date:  v.GetEventDate().AsTime(),
					Value: pay,
					Type:  mapEventType(v.GetEventType()),
				})
			}

			events.Store(bond.ID(uid), items)

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	result := make(map[bond.ID][]bond.Event, len(uids))
	events.Range(func(key, value any) bool {
		result[key.(bond.ID)] = value.([]bond.Event)
		return true
	})

	return result, nil
}

func mapEventType(t pb.GetBondEventsRequest_EventType) bond.EventType {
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

// GetBonds - получить облигации по массиву uid.
func (c *Client) GetBonds(ctx context.Context, uids []bond.ID) (map[bond.ID]bond.Bond, error) {
	var bonds sync.Map

	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(5)

	for _, uid := range uids {
		g.Go(func() error {
			res, err := c.intrumentsCl.BondBy(gCtx, &pb.InstrumentRequest{
				IdType: pb.InstrumentIdType_INSTRUMENT_ID_TYPE_UID,
				Id:     string(uid),
			})
			if err != nil {
				return err
			}

			b := bond.Bond{
				Nominal:      toMoney(res.Instrument.Nominal),
				InitNominal:  toMoney(res.Instrument.InitialNominal),
				Amortization: res.Instrument.AmortizationFlag,
				RiskLevel:    bond.RiskLevel(res.Instrument.RiskLevel),
				Currency:     money.RUB,
				MaturityDate: res.Instrument.MaturityDate.AsTime(),
				CallDate:     new(res.Instrument.CallDate.AsTime()),
			}

			bonds.Store(bond.ID(uid), b)

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	result := make(map[bond.ID]bond.Bond, len(uids))
	bonds.Range(func(key, value any) bool {
		result[key.(bond.ID)] = value.(bond.Bond)
		return true
	})

	return result, nil
}

// FindBonds - найти облигации, отсортированные по имени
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
		bonds[i] = bond.Info{
			Name:   v.Name,
			UID:    bond.ID(v.Uid),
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
