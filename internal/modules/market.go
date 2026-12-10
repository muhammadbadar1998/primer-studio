package modules

import (
	"fmt"
	"math"
	"sort"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

var marketSpecs = []engine.ParamSpec{
	intSpec("buyer_count", "Buyers", "Presets", "World", 55, 1, 300, engine.ApplyRestart),
	intSpec("seller_count", "Sellers", "Presets", "World", 55, 1, 300, engine.ApplyRestart),
	enumSpec("demand_distribution", "Demand distribution", "Environment", "Demand", "uniform", []string{"uniform", "normal"}, engine.ApplyRestart),
	floatSpec("demand_low", "WTP low", "Environment", "Demand", 10, 1, 200, 1, engine.ApplyLive),
	floatSpec("demand_high", "WTP high", "Environment", "Demand", 60, 1, 200, 1, engine.ApplyLive),
	floatSpec("demand_mean", "WTP mean", "Environment", "Demand", 35, 1, 200, 1, engine.ApplyLive),
	floatSpec("demand_sd", "WTP sd", "Environment", "Demand", 10, 0.1, 100, 0.5, engine.ApplyLive),
	enumSpec("supply_distribution", "Supply distribution", "Environment", "Supply", "uniform", []string{"uniform", "normal"}, engine.ApplyRestart),
	floatSpec("supply_low", "MC low", "Environment", "Supply", 5, 1, 200, 1, engine.ApplyLive),
	floatSpec("supply_high", "MC high", "Environment", "Supply", 45, 1, 200, 1, engine.ApplyLive),
	floatSpec("supply_mean", "MC mean", "Environment", "Supply", 25, 1, 200, 1, engine.ApplyLive),
	floatSpec("supply_sd", "MC sd", "Environment", "Supply", 8, 0.1, 100, 0.5, engine.ApplyLive),
	floatSpec("initial_margin", "Initial reservation margin", "Rules", "Prices", 0.12, 0, 1, 0.01, engine.ApplyLive),
	floatSpec("adjustment_step", "Reservation step", "Rules", "Prices", 0.6, 0.05, 10, 0.05, engine.ApplyLive),
	floatSpec("price_ceiling", "Price ceiling (0 = off)", "Interventions", "Policy", 0, 0, 200, 1, engine.ApplyLive),
	floatSpec("price_floor", "Price floor (0 = off)", "Interventions", "Policy", 0, 0, 200, 1, engine.ApplyLive),
	floatSpec("tax", "Per-unit tax (negative = subsidy)", "Interventions", "Policy", 0, -50, 50, 0.5, engine.ApplyLive),
	floatSpec("shock_multiplier", "Supply shock multiplier", "Interventions", "Shock", 1.4, 1, 5, 0.05, engine.ApplyLive),
	boolSpec("exit_enabled", "Seller exit", "Interventions", "Shock", false, engine.ApplyLive),
	floatSpec("plaza_radius", "Market half-width", "Environment", "Plaza", 220, 20, 360, 5, engine.ApplyLive),
	intSpec("max_agents", "Maximum agents", "Rules", "Limits", 1000, 10, 2000, engine.ApplyLive),
}

// Market implements a double auction with adaptive reservations and policy
// wedges.
type Market struct {
	params       engine.Params
	maxWTP       float64
	attempts     int
	trades       int
	volume       float64
	priceSum     float64
	cs           float64
	ps           float64
	taxRevenue   float64
	revenue      float64
	eqPrice      float64
	eqQ          int
	eqSurplus    float64
	dwl          float64
	shocks       int
	shockPending bool
}

func NewMarket() *Market { return &Market{params: engine.DefaultsOf(marketSpecs)} }

func (m *Market) ID() engine.ModuleID { return engine.ModuleMarket }
func (m *Market) Info() engine.ModuleInfo {
	return engine.ModuleInfo{ID: engine.ModuleMarket, Name: "Supply & Demand", Short: "Market", Description: "Buyers and sellers meet in a plaza; policies distort trade."}
}
func (m *Market) ParamSpecs() []engine.ParamSpec { return marketSpecs }
func (m *Market) DefaultParams() engine.Params   { return engine.DefaultsOf(marketSpecs) }
func (m *Market) Params() engine.Params {
	if m.params == nil {
		return m.DefaultParams()
	}
	return engine.CloneParams(m.params)
}
func (m *Market) SetParams(p engine.Params) error {
	if err := engine.ValidateParams(marketSpecs, p); err != nil {
		return err
	}
	m.params = engine.Merge(engine.DefaultsOf(marketSpecs), p)
	return nil
}
func (m *Market) Clone() engine.Module {
	out := *m
	out.params = m.Params()
	return &out
}

func (m *Market) Init(w *engine.World) {
	p := m.params
	w.MaxAgents = engine.Int(p, "max_agents", w.MaxAgents)
	m.resetDay()
	buyers := engine.Int(p, "buyer_count", 55)
	sellers := engine.Int(p, "seller_count", 55)
	center := w.Bounds / 2
	radius := engine.Float(p, "plaza_radius", 220)
	westLo := 35.0
	westHi := math.Max(55, center-radius-25)
	eastLo := math.Min(w.Bounds-55, center+radius+25)
	eastHi := math.Max(eastLo, w.Bounds-35)
	yLo := math.Min(50, w.Bounds*0.25)
	yHi := math.Max(yLo, w.Bounds-50)
	for i := 0; i < buyers; i++ {
		x := w.RNG.Range(westLo, westHi)
		y := w.RNG.Range(yLo, yHi)
		wtp := m.sample(w, "demand")
		a := engine.Agent{
			X: x, Y: y, HomeX: x, HomeY: y, Size: 1, Speed: 1, Sense: 150,
			Energy: 100, Kind: 0, WTP: wtp, Bid: wtp * (1 - engine.Float(p, "initial_margin", 0.12)),
			Generation: 1,
		}
		idx := w.AddAgent(a)
		w.Agents[idx].Lineage = w.Agents[idx].ID
	}
	for i := 0; i < sellers; i++ {
		x := w.RNG.Range(eastLo, eastHi)
		y := w.RNG.Range(yLo, yHi)
		mc := m.sample(w, "supply")
		a := engine.Agent{
			X: x, Y: y, HomeX: x, HomeY: y, Size: 1, Speed: 1, Sense: 150,
			Energy: 100, Kind: 1, MC: mc, Ask: mc * (1 + engine.Float(p, "initial_margin", 0.12)),
			Generation: 1,
		}
		idx := w.AddAgent(a)
		w.Agents[idx].Lineage = w.Agents[idx].ID
	}
}

func (m *Market) sample(w *engine.World, side string) float64 {
	p := m.params
	if engine.Enum(p, side+"_distribution", "uniform") == "normal" {
		mean := engine.Float(p, side+"_mean", 30)
		sd := engine.Float(p, side+"_sd", 10)
		return math.Max(1, mean+sd*w.RNG.NormFloat64())
	}
	return w.RNG.Range(engine.Float(p, side+"_low", 5), engine.Float(p, side+"_high", 50))
}

func (m *Market) resetDay() {
	m.attempts, m.trades = 0, 0
	m.volume, m.priceSum, m.cs, m.ps, m.taxRevenue, m.revenue = 0, 0, 0, 0, 0, 0
}

func marketGrid(bounds, r float64, n int) (cols, rows int) {
	if n < 1 {
		n = 1
	}
	span := 2 * r
	cols = max(1, int(span/88))
	maxCols := max(1, int(span/56))
	for cols < maxCols && float64((n+cols-1)/cols)*36 > span {
		cols++
	}
	rows = max(1, (n+cols-1)/cols)
	return cols, rows
}

func marketLanes(bounds, r float64, n int) int {
	cols, _ := marketGrid(bounds, r, n)
	return cols
}

// marketStall returns buyer and seller home positions for pair i of n inside a
// square market of half-width r centred on the board.
func marketStall(bounds, r float64, i, n int) (bx, by, sx, sy float64) {
	center := bounds / 2
	span := 2 * r
	cols, rows := marketGrid(bounds, r, n)
	col := i % cols
	row := i / cols
	laneX := center - r + (float64(col)+0.5)*span/float64(cols)
	rowY := center - r + (float64(row)+0.5)*span/float64(rows)
	bx = clamp(laneX-14, 12, bounds-12)
	by = clamp(rowY, 12, bounds-12)
	sx = clamp(laneX+14, 12, bounds-12)
	sy = by
	return bx, by, sx, sy
}

func (m *Market) BeginDay(w *engine.World) {
	p := m.params
	m.applyShock(w)
	m.resetDay()
	m.maxWTP = 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		ResetDaily(a, w.Day)
		a.Partner = 0
		a.LastInteractionTick = 0
		if a.Kind == 0 && a.WTP > m.maxWTP {
			m.maxWTP = a.WTP
		}
	}
	buyers := make([]int, 0)
	sellers := make([]int, 0)
	for i := range w.Agents {
		if !w.Agents[i].Alive {
			continue
		}
		if w.Agents[i].Kind == 0 {
			buyers = append(buyers, w.Agents[i].ID)
		} else {
			sellers = append(sellers, w.Agents[i].ID)
		}
	}
	w.RNG.Shuffle(len(buyers), func(i, j int) { buyers[i], buyers[j] = buyers[j], buyers[i] })
	w.RNG.Shuffle(len(sellers), func(i, j int) { sellers[i], sellers[j] = sellers[j], sellers[i] })
	pairs := min(len(buyers), len(sellers))
	radius := engine.Float(p, "plaza_radius", 220)
	for i := 0; i < pairs; i++ {
		bx, by, sx, sy := marketStall(w.Bounds, radius, i, pairs)
		bi, _ := w.Find(buyers[i])
		si, _ := w.Find(sellers[i])
		w.Agents[bi].Partner = sellers[i]
		w.Agents[si].Partner = buyers[i]
		w.Agents[bi].HomeX, w.Agents[bi].HomeY = bx, by
		w.Agents[si].HomeX, w.Agents[si].HomeY = sx, sy
	}
}

func (m *Market) Step(w *engine.World) {
	m.applyShock(w)
	center := w.Bounds / 2
	radius := engine.Float(m.params, "plaza_radius", 220)
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Traded {
			targetX := clamp(center-radius*1.35, 30, w.Bounds-30)
			if a.Kind != 0 {
				targetX = clamp(center+radius*1.35, 30, w.Bounds-30)
			}
			targetY := clamp(a.HomeY, 30, w.Bounds-30)
			if dist2(a.X, a.Y, targetX, targetY) > 16*16 {
				Steer(a, targetX, targetY, 1.35)
				Bound(a, w)
			}
			continue
		}
		if a.Partner == 0 {
			Steer(a, w.Bounds/2, w.Bounds/2, 1.7)
			Bound(a, w)
			continue
		}
		pi, ok := w.Find(a.Partner)
		if !ok || !w.Agents[pi].Alive {
			a.Partner = 0
			continue
		}
		partner := &w.Agents[pi]
		if a.Kind == 1 {
			Steer(a, a.HomeX, a.HomeY, 1.9)
			Bound(a, w)
			continue
		}
		if Contact(a.X, a.Y, a.HomeX, a.HomeY, 20) && Contact(partner.X, partner.Y, partner.HomeX, partner.HomeY, 20) {
			m.attempts++
			m.execute(w, a, partner)
			a.Traded = true
			partner.Traded = true
			continue
		}
		Steer(a, a.HomeX, a.HomeY, 1.9)
		Bound(a, w)
	}
}

// execute prices one pair and applies adaptive reservations. It returns true
// when a trade happened.
func (m *Market) execute(w *engine.World, buyer, seller *engine.Agent) bool {
	p := m.params
	price := (buyer.Bid + seller.Ask) / 2
	if ceiling := engine.Float(p, "price_ceiling", 0); ceiling > 0 && price > ceiling {
		price = ceiling
	}
	if floor := engine.Float(p, "price_floor", 0); floor > 0 && price < floor {
		price = floor
	}
	buyerPays, sellerGets := price, price
	tax := engine.Float(p, "tax", 0)
	if tax >= 0 {
		buyerPays = price + tax
	} else {
		sellerGets = price - tax
	}
	ok := buyer.Bid >= seller.Ask && buyer.WTP >= buyerPays && sellerGets >= seller.MC
	step := engine.Float(p, "adjustment_step", 0.6)
	if ok {
		cs := buyer.WTP - buyerPays
		ps := sellerGets - seller.MC
		buyer.Surplus += cs
		seller.Surplus += ps
		buyer.Wealth -= buyerPays
		seller.Wealth += sellerGets
		buyer.Bid = clamp(buyer.Bid-step, 0, buyer.WTP)
		seller.Ask = clamp(seller.Ask+step, seller.MC, math.Max(m.maxWTP, seller.MC))
		m.trades++
		m.volume++
		m.priceSum += price
		m.cs += cs
		m.ps += ps
		m.revenue += buyerPays
		m.taxRevenue += tax
		buyer.DailyPayoff = price
		seller.DailyPayoff = price
		buyer.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogTrade, Other: int32(seller.ID), Value: float32(price)})
		seller.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogTrade, Other: int32(buyer.ID), Value: float32(price)})
		w.AddRichEvent(engine.Event{
			Kind:     engine.EventTrade,
			Outcome:  engine.OutcomeTradeDeal,
			X:        buyer.X,
			Y:        buyer.Y,
			X2:       seller.X,
			Y2:       seller.Y,
			HasLink:  true,
			Value:    price,
			TargetID: buyer.ID,
		})
		return true
	}
	buyer.Bid = clamp(buyer.Bid+step, 0, buyer.WTP)
	seller.Ask = clamp(seller.Ask-step, seller.MC, math.Max(m.maxWTP, seller.MC))
	w.AddRichEvent(engine.Event{
		Kind:     engine.EventTrade,
		Outcome:  engine.OutcomeNoDeal,
		X:        buyer.X,
		Y:        buyer.Y,
		X2:       seller.X,
		Y2:       seller.Y,
		HasLink:  true,
		Value:    price,
		TargetID: buyer.ID,
		TTL:      45,
	})
	return false
}

func (m *Market) EndDay(w *engine.World) {
	p := m.params
	if engine.Bool(p, "exit_enabled", false) {
		for i := range w.Agents {
			a := &w.Agents[i]
			if a.Alive && a.Kind == 1 && !a.Traded && w.RNG.Float64() < 0.05 {
				Kill(w, a, engine.EventDied)
			}
		}
	}
	wtp, mc := m.curves(w)
	m.eqQ, m.eqPrice, m.eqSurplus = MarketEquilibrium(wtp, mc)
	actual := int(math.Round(m.volume))
	if actual > len(wtp) {
		actual = len(wtp)
	}
	if actual > len(mc) {
		actual = len(mc)
	}
	actualSurplus := 0.0
	for i := 0; i < actual; i++ {
		d := wtp[i] - mc[i]
		if d > 0 {
			actualSurplus += d
		}
	}
	m.dwl = math.Max(0, m.eqSurplus-actualSurplus)
}

func (m *Market) curves(w *engine.World) ([]float64, []float64) {
	wtp := make([]float64, 0)
	mc := make([]float64, 0)
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Kind == 0 {
			wtp = append(wtp, a.WTP)
		} else {
			mc = append(mc, a.MC)
		}
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(wtp)))
	sort.Float64s(mc)
	return wtp, mc
}

// MarketEquilibrium derives discrete equilibrium quantity, price, and total
// surplus from sorted demand and supply curves.
func MarketEquilibrium(wtpDesc, mcAsc []float64) (int, float64, float64) {
	q := min(len(wtpDesc), len(mcAsc))
	for i := 0; i < len(wtpDesc) && i < len(mcAsc); i++ {
		if wtpDesc[i] < mcAsc[i] {
			q = i
			break
		}
	}
	if q == 0 {
		return 0, 0, 0
	}
	price := (wtpDesc[q-1] + mcAsc[q-1]) / 2
	surplus := 0.0
	for i := 0; i < q; i++ {
		surplus += wtpDesc[i] - mcAsc[i]
	}
	return q, price, surplus
}

// DeadweightLoss returns lost surplus relative to equilibrium for actualQ trades.
func DeadweightLoss(wtpDesc, mcAsc []float64, actualQ int) float64 {
	q, _, surplus := MarketEquilibrium(wtpDesc, mcAsc)
	if actualQ >= q {
		return 0
	}
	if actualQ < 0 {
		actualQ = 0
	}
	actual := 0.0
	for i := 0; i < actualQ && i < len(wtpDesc) && i < len(mcAsc); i++ {
		if d := wtpDesc[i] - mcAsc[i]; d > 0 {
			actual += d
		}
	}
	return math.Max(0, surplus-actual)
}

func (m *Market) Intervene(action string) bool {
	if action != "supply_shock" {
		return false
	}
	m.shocks++
	m.shockPending = true
	return true
}

func (m *Market) applyShock(w *engine.World) {
	if !m.shockPending {
		return
	}
	m.shockPending = false
	mult := engine.Float(m.params, "shock_multiplier", 1.4)
	for i := range w.Agents {
		a := &w.Agents[i]
		if a.Alive && a.Kind == 1 {
			a.MC *= mult
			a.Ask = math.Max(a.Ask, a.MC)
		}
	}
}

func (m *Market) Telemetry(w *engine.World) engine.Telemetry {
	t := engine.Telemetry{Population: w.AliveCount()}
	buyers, sellers := 0, 0
	for i := range w.Agents {
		if !w.Agents[i].Alive {
			continue
		}
		if w.Agents[i].Kind == 0 {
			buyers++
		} else {
			sellers++
		}
	}
	t.AddGroup("buyer", "Buyers", buyers)
	t.AddGroup("seller", "Sellers", sellers)
	price := 0.0
	if m.volume > 0 {
		price = m.priceSum / m.volume
	}
	dwl := math.Max(0, m.dwl)
	t.AddMetric("price", "Mean price", price)
	t.AddMetric("eq_price", "Equilibrium price", m.eqPrice)
	t.AddMetric("volume", "Volume", m.volume)
	t.AddMetric("eq_volume", "Equilibrium quantity", float64(m.eqQ))
	t.AddMetric("consumer_surplus", "Consumer surplus", m.cs)
	t.AddMetric("producer_surplus", "Producer surplus", m.ps)
	t.AddMetric("tax_revenue", "Tax revenue", m.taxRevenue)
	t.AddMetric("revenue", "Revenue", m.revenue)
	t.AddMetric("dwl", "Deadweight loss", dwl)
	t.AddMetric("trades", "Trades", float64(m.trades))
	t.AddMetric("attempts", "Pair attempts", float64(m.attempts))
	t.Market = &engine.MarketTelemetry{
		Volume: m.volume, Price: price, EquilibriumPrice: m.eqPrice,
		EquilibriumQuantity: float64(m.eqQ), ConsumerSurplus: m.cs,
		ProducerSurplus: m.ps, TaxRevenue: m.taxRevenue, DeadweightLoss: dwl,
		Revenue: m.revenue, GovernmentCost: math.Max(0, -m.taxRevenue),
	}
	return t
}

func (m *Market) Charts() []engine.ChartSpec {
	out := BaseCharts()
	out = append(out, engine.ChartSpec{Kind: engine.ChartMarket, Title: "Market", XLabel: "Quantity", YLabel: "Price"})
	return out
}

func (m *Market) Formulas() []engine.FormulaLine {
	p := m.params
	return []engine.FormulaLine{
		{Label: "Pre-policy price", Expression: "P = (bid + ask) / 2, then clamped by ceiling/floor"},
		{Label: "Trade condition", Expression: "bid ≥ ask, WTP ≥ buyerCost, sellerRevenue ≥ MC"},
		{Label: "Surplus", Expression: "CS = WTP − buyerCost, PS = sellerRevenue − MC"},
		{Label: "Tax / subsidy", Expression: fmt.Sprintf("tax = %.2g; buyer pays P+tax, seller receives P when positive", engine.Float(p, "tax", 0))},
		{Label: "Equilibrium", Expression: "sort WTP descending and MC ascending; q* is the last index with WTP ≥ MC"},
		{Label: "DWL", Expression: "lost surplus = max(0, total surplus at q* − realized surplus)"},
	}
}

func (m *Market) DescribeAgent(w *engine.World, a *engine.Agent) engine.AgentInfo {
	role := "Buyer"
	if a.Kind == 1 {
		role = "Seller"
	}
	dealStatus := "Heading to plaza"
	if a.Traded {
		if a.DailyPayoff > 0 {
			dealStatus = fmt.Sprintf("Traded at $%.2f", a.DailyPayoff)
		} else {
			dealStatus = "No deal"
		}
	}
	partner := "Unpaired"
	if a.Partner != 0 {
		partner = fmt.Sprintf("#%d", a.Partner)
	}
	fields := []engine.InfoField{
		{Label: "Role", Value: role},
		{Label: "Today's deal", Value: dealStatus},
	}
	if a.Kind == 0 {
		fields = append(fields,
			engine.InfoField{Label: "WTP", Value: fmt.Sprintf("%.2f", a.WTP)},
			engine.InfoField{Label: "Bid", Value: fmt.Sprintf("%.2f", a.Bid)},
		)
	} else {
		fields = append(fields,
			engine.InfoField{Label: "Marginal cost", Value: fmt.Sprintf("%.2f", a.MC)},
			engine.InfoField{Label: "Ask", Value: fmt.Sprintf("%.2f", a.Ask)},
		)
	}
	fields = append(fields,
		engine.InfoField{Label: "Surplus", Value: fmt.Sprintf("%.2f", a.Surplus)},
		engine.InfoField{Label: "Wealth", Value: fmt.Sprintf("%.2f", a.Wealth)},
		engine.InfoField{Label: "Partner", Value: partner},
	)
	return engine.AgentInfo{
		Title:  fmt.Sprintf("%s #%d", role, a.ID),
		Fields: fields,
		Log:    describeLog(a),
	}
}

func (m *Market) Visual(w *engine.World, a *engine.Agent) engine.AgentVisual {
	v := engine.AgentVisual{Role: engine.RolePrimary, Alpha: 1}
	if a.Kind != 0 {
		v.Role = engine.RoleSecondary
		v.Accessory = engine.AccessoryCrown
	}
	if a.Traded {
		if a.DailyPayoff > 0 {
			v.Ring = engine.RingRecovered
		} else {
			v.Alpha = 0.58
		}
	}
	return v
}

func (m *Market) Overlays(w *engine.World) []engine.Overlay {
	center := w.Bounds / 2
	radius := engine.Float(m.params, "plaza_radius", 220)
	buyers, sellers := 0, 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Kind == 0 {
			buyers++
		} else {
			sellers++
		}
	}
	pairs := max(1, min(buyers, sellers))
	cols := marketLanes(w.Bounds, radius, pairs)
	span := 2 * radius
	out := make([]engine.Overlay, 0, cols+3)
	out = append(out, engine.Overlay{
		Kind:  engine.OverlayRect,
		X:     center - radius,
		Y:     center - radius,
		X2:    center + radius,
		Y2:    center + radius,
		Color: engine.RoleYellow,
		Label: "Market lanes",
	})
	for col := 0; col < cols; col++ {
		laneX := center - radius + (float64(col)+0.5)*span/float64(cols)
		out = append(out, engine.Overlay{
			Kind:  engine.OverlayRect,
			X:     laneX - 30,
			Y:     center - radius,
			X2:    laneX + 30,
			Y2:    center + radius,
			Color: engine.RoleYellow,
		})
	}
	out = append(out,
		engine.Overlay{Kind: engine.OverlayLabel, X: clamp(center-radius-58, 30, w.Bounds-30), Y: center, Color: engine.RolePrimary, Label: "Buyers"},
		engine.Overlay{Kind: engine.OverlayLabel, X: clamp(center+radius+58, 30, w.Bounds-30), Y: center, Color: engine.RoleSecondary, Label: "Sellers"},
	)
	return out
}

func (m *Market) Story(w *engine.World) engine.StageStory {
	buyers, sellers, paired := 0, 0, 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Kind == 0 {
			buyers++
			if a.Partner != 0 {
				paired++
			}
		} else {
			sellers++
		}
	}
	phase := "Entering Plaza"
	if m.attempts > 0 && m.attempts < paired {
		phase = "Double Auction"
	} else if paired > 0 && m.attempts >= paired {
		phase = "Market Cleared"
	}
	p := m.params
	prefix := ""
	if ceiling := engine.Float(p, "price_ceiling", 0); ceiling > 0 {
		prefix = fmt.Sprintf("Ceiling $%.0f · ", ceiling)
	} else if floor := engine.Float(p, "price_floor", 0); floor > 0 {
		prefix = fmt.Sprintf("Floor $%.0f · ", floor)
	} else if tax := engine.Float(p, "tax", 0); tax != 0 {
		prefix = fmt.Sprintf("Tax %+.1f · ", tax)
	}
	noDeal := max(0, m.attempts-m.trades)
	summary := fmt.Sprintf("%d/%d pairs met · %d no-deal", m.attempts, paired, noDeal)
	if m.trades > 0 {
		summary = fmt.Sprintf("%d trades · %d no-deal · avg $%.1f", m.trades, noDeal, m.priceSum/float64(m.trades))
	}
	legend := []engine.LegendItem{
		{Label: "Buyer", Detail: "bids up to willingness to pay (WTP)", Role: engine.RolePrimary, Swatch: engine.SwatchBlob, Count: buyers, HasCount: true},
		{Label: "Seller", Detail: "asks above marginal cost (MC)", Role: engine.RoleSecondary, Accessory: engine.AccessoryCrown, Swatch: engine.SwatchBlob, Count: sellers, HasCount: true},
	}
	if m.trades > 0 {
		legend = append(legend, engine.LegendItem{
			Label:    "Traded today",
			Detail:   "agreed on a price in the plaza",
			Role:     engine.RoleTertiary,
			Ring:     engine.RingRecovered,
			Swatch:   engine.SwatchRing,
			Count:    m.trades * 2,
			HasCount: true,
		})
	}
	return engine.StageStory{
		Phase:   phase,
		Summary: prefix + summary,
		Legend:  legend,
	}
}

func (m *Market) BriefLabel(w *engine.World, a *engine.Agent) string {
	if a.Kind == 0 {
		return fmt.Sprintf("Buyer #%d · bid %.0f (WTP %.0f)", a.ID, a.Bid, a.WTP)
	}
	return fmt.Sprintf("Seller #%d · ask %.0f (MC %.0f)", a.ID, a.Ask, a.MC)
}
