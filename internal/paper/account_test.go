package paper

import (
	"testing"
	"time"

	"tg-recs-audit/internal/contract"
)

type fakeStrat struct {
	mark func(string, time.Time) (float64, bool)
}

func (fakeStrat) Name() string                                 { return "x" }
func (fakeStrat) Title() string                                { return "x" }
func (fakeStrat) Benchmark() string                            { return "B" }
func (fakeStrat) Capital() float64                             { return 1000 }
func (fakeStrat) Start() time.Time                             { return day("2026-10-12") }
func (fakeStrat) Ops(time.Time, Memory) ([]contract.Op, error) { return nil, nil }
func (f fakeStrat) Mark(s string, d time.Time) (float64, bool) {
	if f.mark != nil {
		return f.mark(s, d)
	}
	return 0, false
}

func TestОперацияБезБараБенчмаркаВсёРавноВСчёте(t *testing.T) {
	bench := []contract.Bar{{Day: day("2026-10-14"), Close: 100}, {Day: day("2026-10-15"), Close: 101}}
	ops := []contract.Op{{Day: "2026-10-16", Kind: "dividend", Amount: 50}} // бара 16-го ещё нет
	c := Curve(fakeStrat{}, ops, bench, day("2026-10-17"))
	if last := c[len(c)-1]; last.Equity() != 1050 {
		t.Fatalf("%+v", c)
	}
}

func TestПозицияБезОценкиДержитсяПоСебестоимости(t *testing.T) {
	bench := []contract.Bar{
		{Day: day("2026-12-09"), Close: 100},
		{Day: day("2026-12-10"), Close: 101},
		{Day: day("2026-12-11"), Close: 102},
	}
	ops := []contract.Op{
		{Day: "2026-12-09", Kind: "buy", SecID: "SU29030RMFS2", Qty: 10, Amount: -900},
		{Day: "2026-12-10", Kind: "sell", SecID: "SU29030RMFS2", Qty: 4, Amount: 400},
		{Day: "2026-12-11", Kind: "sell", SecID: "SU29030RMFS2", Qty: 6, Amount: 610},
	}
	s := fakeStrat{mark: func(_ string, d time.Time) (float64, bool) {
		if d.Equal(day("2026-12-10")) {
			return 95, true
		}
		return 0, false
	}}
	c := Curve(s, ops, bench, day("2026-12-12"))
	if len(c) != 3 {
		t.Fatalf("len=%d %+v", len(c), c)
	}
	// 2026-12-09: оценки ещё нет — позиция держится по себестоимости 900 (а не 0).
	if c[0].Cash != 100 || c[0].Positions != 900 || c[0].Equity() != 1000 {
		t.Fatalf("день 1: %+v", c[0])
	}
	// 2026-12-10: оценка есть (95 × 6 = 570).
	if c[1].Cash != 500 || c[1].Positions != 570 || c[1].Equity() != 1070 {
		t.Fatalf("день 2: %+v", c[1])
	}
	// 2026-12-11: позиция закрыта, всё в кэше.
	if c[2].Cash != 1110 || c[2].Positions != 0 || c[2].Equity() != 1110 {
		t.Fatalf("день 3: %+v", c[2])
	}
}

func TestЧастичнаяАмортизацияУменьшаетСебестоимостьБезОценки(t *testing.T) {
	bench := []contract.Bar{{Day: day("2026-12-09"), Close: 100}, {Day: day("2026-12-10"), Close: 101}}
	ops := []contract.Op{
		{Day: "2026-12-09", Kind: "buy", SecID: "BOND", Qty: 10, Amount: -900},
		{Day: "2026-12-10", Kind: "amortization", SecID: "BOND", Qty: 10, Amount: 200},
	}
	c := Curve(fakeStrat{}, ops, bench, day("2026-12-11"))
	if c[1].Cash != 300 || c[1].Positions != 700 || c[1].Equity() != 1000 {
		t.Fatalf("ожидали 300 + 700 = 1000, получили %+v", c[1])
	}
}
