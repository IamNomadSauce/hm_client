package model

import "sort"


type SlotWrite struct {
	Slot       string  `json:"slot"`
	Kind       string  `json:"kind"`
	Old        Point   `json:"old"`
	New        Point   `json:"new"`
	TrendStart float64 `json:"trendStart,omitempty"`
	Block      bool    `json:"block,omitempty"`
	Direction  string  `json:"direction"`
	SwingStart int64   `json:"swingStart"`
	SwingEnd   int64   `json:"swingEnd"`
	Outcome    string  `json:"outcome,omitempty"`
	Tested     bool    `json:"tested"`
	Reaction   string  `json:"reaction,omitempty"`
}

type M2 struct {
	Kind      string  `json:"kind"`
	Prev      Point   `json:"prev"`
	Swing     Point   `json:"swing"`
	Extreme   Point   `json:"extreme"`
	Price     float64 `json:"price"`
	Close     string  `json:"close,omitempty"`
	CloseTime int64   `json:"closeTime,omitempty"`
	Tested    bool    `json:"tested,omitempty"`
	Reaction  string  `json:"reaction,omitempty"`
	Result    string  `json:"result,omitempty"`
}

type Setup struct {
	Side          string    `json:"side"`
	Reason        string    `json:"reason"`
	Status        string    `json:"status"`
	EntryPrice    float64   `json:"entryPrice"`
	StopPrice     float64   `json:"stopPrice"`
	ProfitTargets []float64 `json:"profitTargets,omitempty"`
	ConfirmTime   int64     `json:"confirmTime"`
	LevelPrice    float64   `json:"levelPrice"`
}

func SeedL2(first Trendline) (Trendline, string) {
	direction := "down"
	if first.Direction == "up" {
		direction = "up"
	}
	current := first
	current.Direction = direction
	if direction == "up" {
		current.L2H = current.Start
		current.L2G = current.End
	} else {
		current.L2H = current.End
		current.L2G = current.Start
	}
	current.SlotWrites = []SlotWrite{
		slotWrite("l2h", "seed", direction, Point{}, current.L2H, first, false),
		slotWrite("l2g", "seed", direction, Point{}, current.L2G, first, false),

	}
	return current, direction
}

func ApplyL2Swing(current *Trendline, swing Trendline, direction string) (string, *Trendline) {
	label := swing.End.Label
	switch {
	case label == "LL" && direction == "down" && swing.End.Point < current.L2H.Point:
		continueDown(current, swing, direction)
		return direction, nil
	case label == "LL" && direction == "up":
		return reverse(current, swing, direction, "down")
	case label == "HH" && direction == "up" && swing.End.Point > current.L2G.Point:
		continueUp(current, swing, direction)
		return direction, nil
	case label == "HH" && direction == "down": 
		return reverse(current, swing, direction, "up")
	case label == "HL" && direction == "up": 
		current.Contained = append(current.Contained, swing.End)
	case label == "LH" && direction == "down": 
		current.Contained = append(current.Contained, swing.End)
	}
	return direction, nil
}

func continueUp(current *Trendline, swing Trendline, direction string) {
	oldH, oldG := current.L2H, current.L2G
	current.End = swing.End
	current.L2G = swing.End
	current.L2H = swing.Start
	current.SlotWrites = append(current.SlotWrites, 
		slotWrite("l2g", "continuation", direction, oldG, current.L2G, swing, true),
		slotWrite("l2h", "continuation", direction, oldH, current.L2H, swing, false),
		)
}

func continueDown(current *Trendline, swing Trendline, direction string) {
	oldH, oldG := current.L2H, current.L2G
	current.End = swing.End
	current.L2H = swing.End
	current.L2G = swing.Start
	current.SlotWrites = append(current.SlotWrites, 
		slotWrite("l2h", "continuation", direction, oldH, current.L2H, swing, true),
		slotWrite("l2g", "continuation", direction, oldG, current.L2G, swing, false),
		)
}

func reverse(current *Trendline, swing Trendline, direction, next string) (string, *Trendline) {
	closed := *current
	if direction == "up" && swing.End.Point < current.L2H.Point {
		closed.SlotWrites = append(closed.SlotWrites, slotWrite("l2h", "reversal", direction, current.L2H, swing.End, swing, true))
	}
	if direction == "down" && swing.End.Point > current.L2G.Point {
		closed.SlotWrites = append(closed.SlotWrites, slotWrite("l2g", "reversal", direction, current.L2G, swing.End, swing, true))
	}
	slot := "l2g"
	old := closed.L2G
	if direction == "down" {
		slot = "l2h"
		old = closed.L2H
	}
	closed.SlotWrites = append(closed.SlotWrites, slotWrite(slot, "reversal", direction, old, swing.End, swing, true))
	prevEnd := current.End
	*current = Trendline{Start: prevEnd, End: swing.End, Direction: next}
	if next == "down" {
		current.L2H = current.End
		current.L2G = current.Start
	} else {
		current.L2G = current.End
		current.L2H = current.Start
	}
	current.SlotWrites = []SlotWrite{
		slotWrite("l2h", "seed", next, Point{}, current.L2H, swing, false),
		slotWrite("l2g", "seed", next, Point{}, current.L2G, swing, false),
	}
	return next, &closed
}

func slotWrite(slot, kind, direction string, old, newPt Point, swing Trendline, block bool) SlotWrite {
	w := SlotWrite{
		Slot: slot, Kind:kind, Old: old, New: newPt, Direction: direction, SwingStart: swing.Start.Time, SwingEnd: swing.End.Time, Block: block,
	}
	if block {
		w.TrendStart = swing.End.TrendStart
	}
	if slot == "l2g" && old.Point != 0 && newPt.Point > old.Point {
		w.Outcome = "gained"
	}
	if slot == "l2h" && old.Point != 0 && newPt.Point < old.Point {
		w.Outcome = "lost"
	}
	return w
}

func AnnotateTrends(roots []Trendline, candles []Candle) {
	for i := range roots {
		annotateTrend(&roots[i], candles)
	}
}

func annotateTrend(t *Trendline, candles[]Candle) {
	for i := range t.TrendLines {
		annotateTrend(&t.TrendLines[i], candles)
	}
		t.M2s = definingM2s(t, findM2s(t.TrendLines))
		levels := levelsFrom(t)
		t.Setups = setupsFrom(t.M2s, levels, candles)
		t.LastGained, t.LastLost = markL2Outcomes(t, candles)
}


type priceLevel struct {
	Price float64
	Time int64
	Close string
	CloseTime int64
	Tested bool
	Reaction string
	Result string
	TrendStart float64
	Role string
}

func lastGainLoss(levels []priceLevel, m2s []M2, candles []Candle) (*LevelMark, *LevelMark) {
	for _, m := range m2s {
		levels = append(levels, priceLevel{
			Price: m.Price,
			Time: m.Extreme.Time,
			Role: m.Kind,
			TrendStart: m.Extreme.TrendStart,
		})
	}
	var gained, lost *LevelMark
	for i := range levels {
		lv := levels[i]
		for _, c := range candles {
			if c.Timestamp <= lv.Time {
				continue
			}
			event := stepPrice(&lv, c)
			if event == "gain" || (event == "bounce" && lv.Close == "gain") {
				if gained == nil || c.Timestamp >= gained.Time {
					gained = &LevelMark{
						Price: lv.Price,
						Time:  c.Timestamp,
						Role:  lv.Role,
					}
				}
			}
			if event == "failure" || event == "reject" {
				if lost == nil || c.Timestamp >= lost.Time {
					lost = &LevelMark{
						Price: lv.Price,
						Time: c.Timestamp,
						Role: lv.Role,
					}
				}
			}
		}
	}
	return gained, lost
}

type LevelMark struct {
	N        int     `json:"n"`
	Outcome  string  `json:"outcome,omitempty"`
	Price    float64 `json:"price"`
	Time     int64   `json:"time"`
	Role     string  `json:"role"`
	Tested   bool    `json:"tested"`
	Reaction string  `json:"reaction,omitempty"`
}

func markL2Outcomes(t *Trendline, candles []Candle) (*LevelMark, *LevelMark) {
	var stack []LevelMark
	note := func(outcome string, price float64, when int64, role, reaction string) {
		stack = append(stack, LevelMark{
			Outcome: outcome, Price: price, Time: when, Role: role,
			Tested: reaction != "", Reaction: reaction,
		})
	}
	for i := range t.SlotWrites {
		w := &t.SlotWrites[i]
		if w.Outcome == "" || w.Old.Point == 0 {
			continue
		}
		w.Reaction = testReaction(w.Old.Point, w.SwingEnd, candles)
		w.Tested = w.Reaction != ""
		note(w.Outcome, w.Old.Point, w.SwingEnd, w.Slot, w.Reaction)
	}
	if t.L2H.Point != 0 {
		if when, ok := crossed(t.L2H.Point, t.L2H.Time, candles, false); ok {
			note("lost", t.L2H.Point, when, "l2h", testReaction(t.L2H.Point, when, candles))
		}
	}
	if t.L2G.Point != 0 {
		if when, ok := crossed(t.L2G.Point, t.L2G.Time, candles, true); ok {
			note("gained", t.L2G.Point, when, "l2g", testReaction(t.L2G.Point, when, candles))
		}
	}
	sort.SliceStable(stack, func(i, j int) bool {
		return stack[i].Time > stack[j].Time
	})
	for i := range stack {
		stack[i].N = i + 1
	}
	t.Stack = stack
	var gained, lost *LevelMark
	for i := range stack {
		mark := stack[i]
		if mark.Outcome == "gained" && gained == nil {
			gained = &mark
		}
		if mark.Outcome == "lost" && lost == nil {
			lost = &mark
		}
	}
	return gained, lost
}

func crossed(price float64, after int64, candles []Candle, above bool) (int64, bool) {
	for _, c := range candles {
		if c.Timestamp <= after {
			continue
		}
		if above && c.High > price {
			return c.Timestamp, true
		}
		if !above && c.Low < price {
			return c.Timestamp, true
		}
	}
	return 0, false
}

func testReaction(price float64, after int64, candles []Candle) string {
	returned := false
	for _, c := range candles {
		if c.Timestamp <= after {
			continue
		}
		if c.Low <= price && c.High >= price {
			returned = true
		}
		if !returned {
			continue
		}
		if c.Close > price {
			return "regained"
		}
		if c.Close < price {
			return "rejected"
		}
	}
	return ""
}

func levelsFrom(t *Trendline) []priceLevel {
	var out []priceLevel
	for _, w := range t.SlotWrites {
		if w.Old.Point == 0 {
			continue
		}
		lv := priceLevel{Price: w.Old.Point, Time: w.Old.Time}
		if w.Block {
			lv.TrendStart = w.TrendStart
		}
		out = append(out, lv)
	}
	if t.L2H.Point != 0 {
		out = append(out, priceLevel{Price: t.L2H.Point, Time: t.L2H.Time})
	}
	if t.L2G.Point != 0 {
		out = append(out, priceLevel{Price: t.L2G.Point, Time: t.L2G.Time})
	}
	return out
}

// definingM2s keeps the M2L that made this trend's low and the M2H that made its high.
func definingM2s(t *Trendline, all []M2) []M2 {
	if len(all) == 0 {
		return nil
	}
	low, high := trendExtremes(t)
	var bestL, bestH *M2
	for i := range all {
		m := &all[i]
		switch m.Kind {
		case "m2l":
			if betterExtreme(m, bestL, low, true) {
				cp := *m
				bestL = &cp
			}
		case "m2h":
			if betterExtreme(m, bestH, high, false) {
				cp := *m
				bestH = &cp
			}
		}
	}
	var out []M2
	if bestL != nil {
		out = append(out, *bestL)
	}
	if bestH != nil {
		out = append(out, *bestH)
	}
	return out
}

func trendExtremes(t *Trendline) (Point, Point) {
	low, high := t.Start, t.Start
	for _, p := range []Point{t.Start, t.End, t.L2H, t.L2G} {
		if p.Point == 0 {
			continue
		}
		if low.Point == 0 || p.Point < low.Point {
			low = p
		}
		if high.Point == 0 || p.Point > high.Point {
			high = p
		}
	}
	return low, high
}

func betterExtreme(m, best *M2, extreme Point, wantLow bool) bool {
	if best == nil {
		return true
	}
	mHit := m.Extreme.Point == extreme.Point
	bHit := best.Extreme.Point == extreme.Point
	if mHit != bHit {
		return mHit
	}
	if m.Extreme.Point != best.Extreme.Point {
		if wantLow {
			return m.Extreme.Point < best.Extreme.Point
		}
		return m.Extreme.Point > best.Extreme.Point
	}
	return abs64(m.Extreme.Time-extreme.Time) < abs64(best.Extreme.Time-extreme.Time)
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func findM2s(swings []Trendline) []M2 {
	var low, high m2Build
	var out []M2
	for _, sw := range swings {
		if m := low.low(sw.End); m != nil {
			m.Price = m.Extreme.Point
			out = append(out, *m)
		}
		if m := high.high(sw.End); m != nil {
			m.Price = m.Extreme.Point
			out = append(out, *m)
		}
	}
	return out
}

type m2Build struct {
	phase string
	prev Point
	swing Point
}

func (m *m2Build) low(end Point) *M2 {
	switch end.Label {
	case "HH":
		*m = m2Build{}
	case "HL", "LL":
		if m.phase == "swing" && end.Label == "LL" && end.Point < m.prev.Point {
			got := &M2{Kind: "m2l", Prev: m.prev, Swing: m.swing, Extreme: end}
			m.phase, m.prev, m.swing = "prev", end, Point{}
			return got
		}
		m.phase, m.prev, m.swing = "prev", end, Point{}
	case "LH":
		if m.phase != "idle" {
			m.phase, m.swing = "swing", end
		}
	}
	return nil
}

func (m *m2Build) high(end Point) *M2 {
	switch end.Label {
	case "LL":
		*m = m2Build{}
	case "LH", "HH":
		if m.phase == "swing" && end.Label == "HH" && end.Point > m.prev.Point {
			got := &M2{Kind: "m2h", Prev: m.prev, Swing: m.swing, Extreme: end}
			m.phase, m.prev, m.swing = "prev", end, Point{}
			return got
		}
	m.phase, m.prev, m.swing = "prev", end, Point{}
	case "HL":
		if m.phase != "idle" {
			m.phase, m.swing = "swing", end
		}
	}
	return nil
}

func setupsFrom(m2s []M2, levels []priceLevel, candles []Candle) []Setup {
	var out []Setup
	for i := range m2s {
		if s, ok := setupFor(&m2s[i], levels, candles); ok {
			out = append(out, s)
		}
	}
	return out
}

func setupFor(m *M2, levels []priceLevel, candles []Candle) (Setup, bool) {
	lv := priceLevel{Price: m.Price, Time: m.Extreme.Time, TrendStart: m.Extreme.TrendStart			}
	var armed bool
	var setup Setup
	gainTime := int64(0)
	for _, c := range candles {
		if c.Timestamp <= m.Extreme.Time {
			continue
		}
		prior := lv.Close
		event := stepPrice(&lv, c)
		if event == "gain" {
			gainTime = c.Timestamp
		}
		if event == "bounce" && prior == "gain" && m.Kind == "m2l" {
			entry := c.Close
			stop := riskStop("long", lv)
			if stop == 0 || stop == entry {
				continue
			}
			setup = Setup{
				Side: "long", 
				Reason: "m2l_bounce", 
				Status: "potential",
				EntryPrice: entry,
				StopPrice: stop,
				ConfirmTime: c.Timestamp,
				LevelPrice: m.Price,
				ProfitTargets: targetsAt(levels, candles, gainTime, c.Timestamp, "long", entry),
			}
			armed = true
		}
		if event == "reject" && prior == "failure" && m.Kind == "m2h" {
			entry := c.Close
			stop := riskStop("short", lv)
			if stop == 0 || stop == entry {
				continue
			}
			setup = Setup{
				Side: "short",
				Reason: "m2h_reject", 
				Status: "potential",
				EntryPrice: entry,
				StopPrice: stop,
				ConfirmTime: c.Timestamp,
				LevelPrice: m.Price,
				ProfitTargets: targetsAt(levels, candles, lv.CloseTime, c.Timestamp, "short", entry),
			}
			armed = true
		}
		if armed && invalidated(setup, c) {
			armed = false
		}
	}
	m.Close, m.CloseTime = lv.Close, lv.CloseTime
	m.Tested, m.Reaction, m.Result = lv.Tested, lv.Reaction, lv.Result
	if !armed {
		return Setup{}, false
	}
	return setup, true
}

func stepPrice(lv *priceLevel, c Candle) string {
	if c.Timestamp <= lv.Time {
		return ""
	}
	touched := c.Low <= lv.Price && c.High >= lv.Price
	if lv.Close != "" && c.Timestamp > lv.CloseTime && touched {
		lv.Tested = true
		if c.Close > lv.Price {
			lv.Reaction, lv.Result = "bounce", "gained"
			if lv.Close != "gain" {
				lv.Close, lv.CloseTime, lv.Tested = "gain", c.Timestamp, false
			}
			return "bounce"
		}
		if c.Close < lv.Price {
			lv.Reaction, lv.Result = "reject", "lost"
			lv.Close, lv.CloseTime, lv.Tested = "failure", c.Timestamp, false
			return "reject"
		}
		lv.Reaction, lv.Result = "", ""
		return "tested"
	}
	if c.Close > lv.Price && lv.Close != "gain" {
		lv.Close, lv.CloseTime, lv.Tested, lv.Reaction, lv.Result = "gain", c.Timestamp, false, "", ""
		return "gain"
	}
	if c.Close < lv.Price && lv.Close != "failure" {
		lv.Close, lv.CloseTime, lv.Tested, lv.Reaction, lv.Result = "failure", c.Timestamp, false, "", ""
		return "failure"
	}
	return ""
}

func riskStop(side string, lv priceLevel) float64 {
	if lv.TrendStart == 0 {
		return lv.Price
	}
	if side == "long" {
		if lv.TrendStart < lv.Price{
			return lv.TrendStart
		}
		return lv.Price
	}
	if lv.TrendStart > lv.Price {
		return lv.TrendStart
	}
	return lv.Price
}

func invalidated(s Setup, c Candle) bool {
	if c.Timestamp <= s.ConfirmTime {
		return false
	}
	if s.Side == "long" {
		return c.Close < s.StopPrice
	}
	return c.Close > s.StopPrice
}

func targetsAt(levels []priceLevel, candles []Candle, trendStart, asOf int64, side string, entry float64) []float64 {
	snapped := append([]priceLevel(nil), levels...)
	for i := range snapped {
		for _, c := range candles {
			if c.Timestamp > asOf {
				break
			}
			stepPrice(&snapped[i], c)
		}
	}
	var picked []priceLevel
	for _, lv := range snapped {
		if lv.Close != "" || lv.Tested || lv.Price == 0 {
			continue
		}
		if trendStart != 0 && lv.Time < trendStart {
			continue
		}
		if lv.Time > asOf {
			continue
		}
		if side == "long" && lv.Price <= entry {
			continue
		}
		if side == "short" && lv.Price >= entry {
			continue
		}
		picked = append(picked, lv)
	}
	for i := 1; i < len(picked); i++ {
		j := i
		for j > 0 && picked[j].Time > picked[j-1].Time {
			picked[j], picked[j-1] = picked[j-1], picked[j]
			j--
		}
	}
	out := make([]float64, len(picked))
	for i := range picked {
		out[i] = picked[i].Price
	}
	return out
}

