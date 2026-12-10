package modules

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func marketRig(t *testing.T) (*engine.World, *Market, *engine.Agent, *engine.Agent) {
	t.Helper()
	w := engine.NewWorld(600, 100, engine.NewRNG(1))
	w.AddAgent(engine.Agent{Kind: 0, Alive: true, WTP: 20, Bid: 15})
	w.AddAgent(engine.Agent{Kind: 1, Alive: true, MC: 10, Ask: 12})
	m := NewMarket()
	m.maxWTP = 20
	return w, m, &w.Agents[0], &w.Agents[1]
}

func TestMarketTradeAndSurplus(t *testing.T) {
	w, m, buyer, seller := marketRig(t)
	if !m.execute(w, buyer, seller) {
		t.Fatal("profitable trade did not execute")
	}
	if math.Abs(m.cs-6.5) > 1e-9 || math.Abs(m.ps-3.5) > 1e-9 {
		t.Fatalf("surplus cs=%v ps=%v", m.cs, m.ps)
	}
	if math.Abs(buyer.Surplus-6.5) > 1e-9 || math.Abs(seller.Surplus-3.5) > 1e-9 {
		t.Fatal("agent surplus mismatch")
	}
	if math.Abs(m.volume-1) > 1e-9 {
		t.Fatal("volume not counted")
	}
}

func TestMarketCeilingFloorTaxSubsidy(t *testing.T) {
	cases := []struct {
		name                    string
		params                  engine.Params
		wantCS, wantPS, wantTax float64
	}{
		{"ceiling", engine.Params{"price_ceiling": 10.0}, 10, 0, 0},
		{"floor", engine.Params{"price_floor": 20.0}, 0, 10, 0},
		{"tax", engine.Params{"tax": 2.0}, 4.5, 3.5, 2},
		{"subsidy", engine.Params{"tax": -1.0}, 6.5, 4.5, -1},
	}
	for _, c := range cases {
		w, m, buyer, seller := marketRig(t)
		if err := m.SetParams(c.params); err != nil {
			t.Fatal(err)
		}
		m.maxWTP = 20
		if !m.execute(w, buyer, seller) {
			t.Fatalf("%s: trade rejected", c.name)
		}
		if math.Abs(m.cs-c.wantCS) > 1e-9 || math.Abs(m.ps-c.wantPS) > 1e-9 || math.Abs(m.taxRevenue-c.wantTax) > 1e-9 {
			t.Fatalf("%s: cs=%v ps=%v tax=%v", c.name, m.cs, m.ps, m.taxRevenue)
		}
	}
}

func TestMarketRejectsBadTrade(t *testing.T) {
	w, m, buyer, seller := marketRig(t)
	buyer.WTP = 8
	if m.execute(w, buyer, seller) {
		t.Fatal("trade above WTP accepted")
	}
	buyer.WTP = 20
	seller.MC = 19
	seller.Ask = 12
	if m.execute(w, buyer, seller) {
		t.Fatal("trade below MC accepted")
	}
}

func TestMarketAdaptiveBounds(t *testing.T) {
	w, m, buyer, seller := marketRig(t)
	for i := 0; i < 40; i++ {
		buyer.Bid = 15
		seller.Ask = 12
		m.execute(w, buyer, seller)
	}
	if buyer.Bid < 0 || buyer.Bid > buyer.WTP {
		t.Fatalf("bid escaped bounds: %v", buyer.Bid)
	}
	if seller.Ask < seller.MC {
		t.Fatalf("ask below MC: %v", seller.Ask)
	}
}

func TestMarketEquilibriumAndDWL(t *testing.T) {
	wtp := []float64{50, 40, 30, 20}
	mc := []float64{10, 20, 35, 45}
	q, price, surplus := MarketEquilibrium(wtp, mc)
	if q != 2 || price != 30 || surplus != 60 {
		t.Fatalf("equilibrium q=%d price=%v surplus=%v", q, price, surplus)
	}
	if dwl := DeadweightLoss(wtp, mc, 2); dwl != 0 {
		t.Fatalf("DWL at equilibrium = %v", dwl)
	}
	if dwl := DeadweightLoss(wtp, mc, 1); math.Abs(dwl-20) > 1e-9 {
		t.Fatalf("DWL at q=1 = %v, want 20", dwl)
	}
	if dwl := DeadweightLoss(wtp, mc, 0); dwl < 0 {
		t.Fatal("DWL must be non-negative")
	}
}

func TestMarketShock(t *testing.T) {
	w, m, _, seller := marketRig(t)
	if !m.Intervene("supply_shock") {
		t.Fatal("shock intervention rejected")
	}
	m.applyShock(w)
	if seller.MC <= 10 {
		t.Fatalf("shock did not raise MC: %v", seller.MC)
	}
	if m.shockPending {
		t.Fatal("shock flag not cleared")
	}
	if m.Intervene("nonsense") {
		t.Fatal("unknown intervention accepted")
	}
}

func TestMarketDeterministic(t *testing.T) {
	e1, _ := engine.NewEngine(engine.Config{Seed: 51, TicksPerDay: 40, Bounds: 600}, NewMarket())
	e2, _ := engine.NewEngine(engine.Config{Seed: 51, TicksPerDay: 40, Bounds: 600}, NewMarket())
	for i := 0; i < 3; i++ {
		e1.StepDay()
		e2.StepDay()
	}
	var s1, s2 [32]byte
	e1.View(func(w *engine.World, _ engine.Module) { s1 = w.Signature() })
	e2.View(func(w *engine.World, _ engine.Module) { s2 = w.Signature() })
	if s1 != s2 {
		t.Fatal("market diverged for equal seeds")
	}
	tel := e1.Telemetry()
	if tel.Market == nil {
		t.Fatal("missing market telemetry block")
	}
	if tel.Market.DeadweightLoss < 0 {
		t.Fatal("negative DWL")
	}
}

func TestMarketSellerSteeredOncePerTick(t *testing.T) {
	w := engine.NewWorld(600, 100, engine.NewRNG(7))
	m := NewMarket()
	bi := w.AddAgent(engine.Agent{Kind: 0, X: 50, Y: 50, HomeX: 300, HomeY: 300, WTP: 30, Bid: 25})
	si := w.AddAgent(engine.Agent{Kind: 1, X: 550, Y: 550, HomeX: 300, HomeY: 300, MC: 10, Ask: 15})
	w.Agents[bi].Partner = w.Agents[si].ID
	w.Agents[si].Partner = w.Agents[bi].ID

	bx0, by0 := w.Agents[bi].X, w.Agents[bi].Y
	sx0, sy0 := w.Agents[si].X, w.Agents[si].Y
	m.Step(w)
	bDist := math.Hypot(w.Agents[bi].X-bx0, w.Agents[bi].Y-by0)
	sDist := math.Hypot(w.Agents[si].X-sx0, w.Agents[si].Y-sy0)
	if bDist > 1.9+1e-9 || sDist > 1.9+1e-9 {
		t.Fatalf("agent moved too far in one tick (double steer?): buyer=%.3f seller=%.3f", bDist, sDist)
	}
	if sDist == 0 {
		t.Fatal("seller did not move toward meeting plaza")
	}
}
