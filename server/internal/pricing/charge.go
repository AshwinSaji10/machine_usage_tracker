package pricing

import (
	"fmt"
	"math/big"
	"time"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// Apply sums exact rational amounts over half-open intervals. Round once for the line.
func Apply(run *schema.Session, until time.Time, card schema.RateCard) error {
	run.Currency = card.Currency
	run.Charges = []schema.Charge{}
	run.Amount = nil
	run.Priced = false
	end := until.UTC().Truncate(time.Second)
	start := run.Start.UTC().Truncate(time.Second)
	covered := int64(0)
	total := new(big.Rat)
	matched := false
	for i, r := range card.Versions {
		from := start
		if r.From.After(from) {
			from = r.From
		}
		to := end
		if i+1 < len(card.Versions) && card.Versions[i+1].From.Before(to) {
			to = card.Versions[i+1].From
		}
		if r.Until != nil && r.Until.Before(to) {
			to = *r.Until
		}
		if from.After(to) || !r.From.Before(end.Add(time.Nanosecond)) {
			continue
		}
		if r.Until != nil && !r.Until.After(from) {
			continue
		}
		rate, ok := new(big.Rat).SetString(r.Hourly.String())
		if !ok || rate.Sign() < 0 {
			return fmt.Errorf("invalid hourly rate for agreement %s", r.Agreement)
		}
		matched = true
		ms := to.UnixMilli() - from.UnixMilli()
		if ms == 0 {
			continue
		}
		run.Charges = append(run.Charges, schema.Charge{From: from, To: to, Version: r.ID, Hourly: r.Hourly})
		total.Add(total, new(big.Rat).Mul(rate, big.NewRat(ms, 3600000)))
		covered += ms
	}
	if matched && covered == end.UnixMilli()-start.UnixMilli() {
		run.Priced = true
		amount, err := bson.ParseDecimal128(total.FloatString(2))
		if err != nil {
			return err
		}
		run.Amount = &amount
	}
	return nil
}
