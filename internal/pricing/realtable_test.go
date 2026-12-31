package pricing_test

import (
	"math"
	"testing"
	"time"

	"ai-usage-monitor/internal/event"
	"ai-usage-monitor/internal/pricing"
)

func TestRealTableCoversObservedModels(t *testing.T) {
	tb, err := pricing.Load("../../pricing.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"claude-opus-5", "claude-sonnet-5", "claude-fable-5", "claude-fable-5-1", "claude-fable-5-2", "claude-fable-5-2-20261109", "claude-opus-5-5", "claude-opus-5-5-20260922", "claude-opus-5.5", "claude-5-5", "claude-5.5", "claude-sonnet-5-5", "claude-sonnet-5-5-20260928", "claude-sonnet-5.5", "claude-opus-5-6", "claude-opus-5-6-20261221", "claude-opus-5.6", "claude-sonnet-5-6", "claude-sonnet-5-6-20261221", "claude-sonnet-5.6", "claude-mythos-5", "claude-mythos-5-1", "claude-mythos-5-2", "claude-mythos-5-2-20261109", "claude-opus-4-1", "claude-opus-4-1-20250805", "claude-opus-4-20250514", "claude-haiku-4-5", "claude-haiku-4-5-20251001", "gpt-6", "gpt-6-astra", "gpt-6-sol", "gpt-6-sol-2026-09-22", "gpt-6-luna", "gpt-6-luna-2026-09-22", "gpt-6.1-sol", "gpt-6.1-sol-2026-09-29", "gpt-6.1-terra", "gpt-6.2-astra", "gpt-6.2-sol", "gpt-6.2-cyber", "gpt-6.3-astra", "gpt-5.6-terra", "gpt-5.6-sol", "gpt-5.6-luna", "codex-auto-review", "gemini-helium", "gemini-helium-low", "gemini-4-carbon", "gemini-4-carbon-low", "gemini-4-argon", "gemini-4-argon-low", "gemini-3.8-flash", "gemini-3.8-flash-control", "gemini-3.7-flash", "gemini-3.7-flash-control", "gemini-default", "gemini-3-flash-a", "gemini-3-flash-c", "gemini-3.6-flash", "gemini-3.6-flash-exp-a", "gemini-3.1-pro-low", "claude-sonnet-4-6", "claude-opus-4-6-thinking", "antigravity-internal"} {
		c := tb.Cost(event.UsageEvent{Model: m, Timestamp: time.Now(), Input: 1e6, Output: 1e6, CacheRead: 1e6})
		if !c.Known {
			t.Errorf("%s: no price", m)
		}
		t.Logf("%-28s in+out+cache(1M each) = $%.3f estimated=%v", m, c.USD, c.Estimated)
	}
	if th := tb.Thresholds(); len(th) != 3 || th[0] != 100000 || th[1] != 200000 || th[2] != 272000 {
		t.Errorf("thresholds = %v", th)
	}
	// Period rows: the dated price changes must resolve by event date.
	day := func(s string) time.Time { d, _ := time.Parse("2006-01-02", s); return d }
	for _, c := range []struct {
		model, at string
		input     float64
	}{
		{"gemini-3.6-flash", "2026-07-25", 1.50}, {"gemini-3.6-flash", "2026-08-13", 0.75}, {"gemini-3.6-flash", "2027-01-01", 1.50},
		{"gemini-3.6-flash-exp-a", "2026-07-25", 1.50},
		{"gemini-4-argon", "2026-10-13", 2.00}, {"gemini-4-argon", "2026-11-30", 2.00}, {"gemini-4-argon", "2026-12-01", 4.00},
		{"gemini-4-argon-low", "2026-12-01", 4.00},
		{"gemini-4-neon", "2026-11-18", 3.00}, {"gemini-4-neon-low", "2026-12-01", 3.00},
		{"gemini-4-hydrogen", "2026-11-12", 1.50}, {"gemini-4-hydrogen-trial", "2026-12-01", 1.50},
		{"gemini-3.7-flash-control", "2026-09-01", 0.75}, {"gemini-default", "2027-02-01", 1.50},
		{"gpt-5.6-sol", "2026-08-01", 5.00}, {"gpt-5.6-sol", "2026-08-21", 4.00}, {"gpt-5.6-sol", "2026-11-30", 4.00},
		{"gpt-5.6-sol", "2026-12-01", 5.00}, {"codex-auto-review", "2026-08-01", 5.00}, {"codex-auto-review", "2026-12-01", 5.00},
		{"gemini-4-carbon", "2026-11-10", 2.00}, {"gemini-4-carbon", "2026-11-30", 2.00}, {"gemini-4-carbon", "2026-12-01", 4.00},
		{"gemini-4-carbon-low", "2026-12-01", 4.00},
		{"gpt-6.1-terra", "2026-10-27", 1.00}, {"gpt-6.2-astra", "2026-11-18", 8.00}, {"gpt-6.2-sol", "2026-11-18", 2.00},
		{"gpt-6.3-astra", "2026-12-12", 8.00},
		{"claude-mythos-5-2", "2026-11-10", 8.00}, {"claude-mythos-5-1", "2026-09-02", 10.00}, {"claude-mythos-5", "2026-07-01", 10.00},
		{"claude-opus-4-1", "2026-12-01", 15.00}, {"claude-opus-4-20250514", "2026-12-01", 15.00}, {"claude-opus-4-8", "2026-12-01", 5.00},
		{"gpt-5.6-terra", "2026-07-15", 2.50}, {"gpt-5.6-terra", "2026-07-30", 2.00},
		{"gpt-5.6-luna", "2026-07-15", 1.00}, {"gpt-5.6-luna", "2026-08-01", 0.20},
		{"gpt-6-astra", "2026-09-09", 10.00}, {"gpt-6-astra-2026-09-03", "2026-09-09", 10.00},
		{"gpt-6-sol", "2026-09-24", 2.00}, {"gpt-6-sol-2026-09-22", "2026-09-24", 2.00},
		{"gpt-6-luna", "2026-09-24", 0.10}, {"gpt-6-luna-2026-09-22", "2026-09-24", 0.10},
		{"gpt-6.1-sol", "2026-10-01", 2.00}, {"gpt-6.1-sol-2026-09-29", "2026-10-01", 2.00},
		{"claude-sonnet-5-5", "2026-10-01", 2.00}, {"claude-sonnet-5-5-20260928", "2026-10-01", 2.00},
		{"claude-opus-5-5", "2026-09-24", 4.00}, {"claude-opus-5-5-20260922", "2026-09-24", 4.00},
		{"claude-sonnet-5", "2026-07-01", 2.00}, {"claude-sonnet-5", "2026-10-01", 2.00},
	} {
		r, ok := tb.Lookup(c.model, day(c.at))
		if !ok || r.Input == nil || *r.Input != c.input {
			t.Errorf("%s @ %s: got %v ok=%v, want input %v", c.model, c.at, r.Input, ok, c.input)
		}
	}
	// gpt-6-* glob should NOT match unknown gpt-6 models
	if _, ok := tb.Lookup("gpt-6-unknown", time.Now()); ok {
		t.Errorf("gpt-6-unknown should not match any gpt-6 glob")
	}

	// Standard (prompt <= 272K) vs Long-context (>272K) pricing for GPT-6 models
	for _, tc := range []struct {
		model    string
		stdInput float64
		stdOut   float64
		stdCache float64
		lcInput  float64
		lcOut    float64
		lcCache  float64
	}{
		{"gpt-6-astra", 10.00, 50.00, 1.00, 20.00, 75.00, 2.00},
		{"gpt-6-sol", 2.00, 10.00, 0.20, 4.00, 15.00, 0.40},
		{"gpt-6-luna", 0.10, 0.50, 0.01, 0.20, 0.75, 0.02},
		{"gpt-6.1-sol", 2.00, 10.00, 0.10, 4.00, 15.00, 0.20},
		{"gpt-6.1-terra", 1.00, 5.00, 0.05, 2.00, 7.50, 0.10},
		{"gpt-6.2-astra", 8.00, 40.00, 0.40, 16.00, 60.00, 0.80},
		{"gpt-6.2-sol", 2.00, 10.00, 0.10, 4.00, 15.00, 0.20},
		{"gpt-6.2-cyber", 40.00, 200.00, 2.00, 80.00, 300.00, 4.00},
		{"gpt-6.3-astra", 8.00, 40.00, 0.40, 16.00, 60.00, 0.80},
	} {
		// Prompt = 200k (under 272k)
		cStd := tb.Cost(event.UsageEvent{Model: tc.model, Timestamp: time.Now(), Input: 100_000, Output: 100_000, CacheRead: 100_000})
		wantStd := (tc.stdInput + tc.stdOut + tc.stdCache) * 0.1
		if diff := cStd.USD - wantStd; diff < -1e-6 || diff > 1e-6 {
			t.Errorf("%s standard cost = %v, want %v", tc.model, cStd.USD, wantStd)
		}

		// Prompt = 300k (over 272k)
		cLong := tb.Cost(event.UsageEvent{Model: tc.model, Timestamp: time.Now(), Input: 200_000, Output: 100_000, CacheRead: 100_000})
		wantLong := tc.lcInput*0.2 + tc.lcOut*0.1 + tc.lcCache*0.1
		if diff := cLong.USD - wantLong; diff < -1e-6 || diff > 1e-6 {
			t.Errorf("%s long context cost = %v, want %v", tc.model, cLong.USD, wantLong)
		}
	}

	// gpt-6.1-sol bills cache writes ($2.50/1M) separately from input
	if c := tb.Cost(event.UsageEvent{Model: "gpt-6.1-sol", Timestamp: time.Now(), CacheWrite: 100_000}); c.USD < 0.25-1e-6 || c.USD > 0.25+1e-6 {
		t.Errorf("gpt-6.1-sol cache write cost = %v, want 0.25", c.USD)
	}
	for _, tc := range []struct {
		model string
		want  float64 // 100K cache-write tokens at the 30-minute rate
	}{
		{"gpt-6.2-cyber", 5.00}, {"gpt-6.3-astra", 1.00}, {"gpt-6.2-astra", 1.00}, {"gpt-6.2-sol", 0.25}, {"gpt-6.1-terra", 0.125}, {"gpt-6-luna", 0.0125},
	} {
		if c := tb.Cost(event.UsageEvent{Model: tc.model, Timestamp: time.Now(), CacheWrite: 100_000}); math.Abs(c.USD-tc.want) > 1e-9 {
			t.Errorf("%s cache write cost = %v, want %v", tc.model, c.USD, tc.want)
		}
	}

	// Sonnet 5.5 cache reads dropped from $0.20 to $0.10 on 2026-10-07.
	for _, tc := range []struct {
		model, at string
		want      float64
	}{
		{"claude-sonnet-5-5", "2026-10-06", 0.20}, {"claude-sonnet-5-5", "2026-10-07", 0.10},
		{"claude-sonnet-5-5-20260928", "2026-10-06", 0.20}, {"claude-sonnet-5.5", "2026-10-07", 0.10},
	} {
		r, ok := tb.Lookup(tc.model, day(tc.at))
		if !ok || r.CacheRead == nil || *r.CacheRead != tc.want {
			t.Errorf("%s @ %s cache_read = %v ok=%v, want %v", tc.model, tc.at, r.CacheRead, ok, tc.want)
		}
	}
}

// Models launched 2026-12-18..21: every token class at 100K tokens each.
func TestRealTableLateDecember2026Models(t *testing.T) {
	tb, err := pricing.Load("../../pricing.yaml")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		model                         string
		input, output, read, w5m, w1h float64 // USD per 1M; zero writes = not listed
	}{
		{"claude-opus-5-6", 4.00, 20.00, 0.20, 5.00, 8.00},
		{"claude-sonnet-5-6", 2.00, 10.00, 0.10, 2.50, 4.00},
		{"gemini-helium", 1.50, 7.50, 0.075, 0, 0},
	} {
		for name, c := range map[string]struct {
			e    event.UsageEvent
			rate float64
		}{
			"input":          {event.UsageEvent{Input: 100_000}, tc.input},
			"output":         {event.UsageEvent{Output: 100_000}, tc.output},
			"cache_read":     {event.UsageEvent{CacheRead: 100_000}, tc.read},
			"cache_write_5m": {event.UsageEvent{CacheWrite5m: 100_000}, tc.w5m},
			"cache_write_1h": {event.UsageEvent{CacheWrite1h: 100_000}, tc.w1h},
		} {
			if c.rate == 0 {
				continue
			}
			c.e.Model, c.e.Timestamp = tc.model, at
			if got := tb.Cost(c.e); !got.Known || got.Estimated || math.Abs(got.USD-c.rate/10) > 1e-9 {
				t.Errorf("%s %s cost = %+v, want %v known and exact", tc.model, name, got, c.rate/10)
			}
		}
	}
}

// Specialized GPT-6 models, GPT-6 cache writes, and the Gemini Helium ID that
// Antigravity writes to its logs.
func TestRealTableDecember31Gaps(t *testing.T) {
	tb, err := pricing.Load("../../pricing.yaml")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		model                      string
		input, output, read, write float64 // USD per 1M; zero write = not listed
	}{
		{"gpt-6-astra", 10.00, 50.00, 1.00, 12.50},
		{"gpt-6-sol", 2.00, 10.00, 0.20, 2.50},
		{"gpt-6-cyber", 20.00, 100.00, 2.00, 25.00},
		{"gpt-6-rosalind", 10.00, 50.00, 1.00, 12.50},
		{"gemini-4-helium", 1.50, 7.50, 0.075, 0},
		{"gemini-4-helium-low", 1.50, 7.50, 0.075, 0},
	} {
		r, ok := tb.Lookup(tc.model, at)
		if !ok || r.Input == nil || *r.Input != tc.input || r.Output == nil || *r.Output != tc.output || r.CacheRead == nil || *r.CacheRead != tc.read {
			t.Errorf("%s = %+v ok=%v, want %+v", tc.model, r, ok, tc)
			continue
		}
		if tc.write != 0 && (r.CacheWrite == nil || *r.CacheWrite != tc.write) {
			t.Errorf("%s cache_write = %v, want %v", tc.model, r.CacheWrite, tc.write)
		}
	}
}

// Haiku 5.5 charges the higher tier for the whole request only when the
// prompt, including every cache class, exceeds 100K. Output does not count.
func TestRealTableHaiku55Pricing(t *testing.T) {
	tb, err := pricing.Load("../../pricing.yaml")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 10, 23, 0, 0, 0, 0, time.UTC)
	for _, model := range []string{"claude-haiku-5-5", "claude-haiku-5-5-20261007", "claude-haiku-5.5"} {
		for _, tc := range []struct {
			name  string
			input int64
			want  float64
		}{
			{"at_100k", 10_000, 0.0161},
			{"above_100k", 10_001, 0.0805005},
		} {
			t.Run(model+"/"+tc.name, func(t *testing.T) {
				e := event.UsageEvent{
					Model: model, Timestamp: at, Input: tc.input, Output: 20_000,
					CacheRead: 60_000, CacheWrite5m: 20_000, CacheWrite1h: 10_000,
				}
				c := tb.Cost(e)
				if !c.Known || math.Abs(c.USD-tc.want) > 1e-9 {
					t.Fatalf("cost = %+v, want %v known", c, tc.want)
				}
				if c.Estimated != (model != "claude-haiku-5-5") {
					t.Fatalf("estimated = %v for %s", c.Estimated, model)
				}
				// Aggregation must price each request's tier, not the sum's size.
				if c := tb.CostFor(e, 100_000); !c.Known || math.Abs(c.USD-(float64(tc.input)*0.10/1e6+0.0151)) > 1e-9 {
					t.Fatalf("aggregate standard tier = %+v", c)
				}
			})
		}
	}
	c := tb.Cost(event.UsageEvent{Model: "claude-haiku-5-5", Timestamp: at, Input: 1, Output: 1_000_000})
	if !c.Known || c.Estimated || math.Abs(c.USD-0.5000001) > 1e-9 {
		t.Fatalf("output must not trigger the long-context tier: %+v", c)
	}
	if _, ok := tb.Lookup("claude-haiku-5-unknown", at); ok {
		t.Fatal("unlisted Haiku models must remain unknown")
	}
}

// Fable 5.2 standard rates cover all token classes, including both cache TTLs,
// across the full context window. Earlier Fable models retain their own rates.
func TestRealTableFable52Pricing(t *testing.T) {
	tb, err := pricing.Load("../../pricing.yaml")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	for _, model := range []string{"claude-fable-5-2", "claude-fable-5-2-20261109"} {
		for _, tc := range []struct {
			name string
			e    event.UsageEvent
			want float64
		}{
			{"input", event.UsageEvent{Input: 100_000}, 0.80},
			{"output", event.UsageEvent{Output: 100_000}, 4.00},
			{"cache_read", event.UsageEvent{CacheRead: 100_000}, 0.02},
			{"cache_write_5m", event.UsageEvent{CacheWrite5m: 100_000}, 1.00},
			{"cache_write_1h", event.UsageEvent{CacheWrite1h: 100_000}, 1.60},
			{"mixed_large_prompt", event.UsageEvent{Input: 100_000, Output: 100_000, CacheRead: 100_000, CacheWrite5m: 100_000, CacheWrite1h: 100_000}, 7.42},
		} {
			t.Run(model+"/"+tc.name, func(t *testing.T) {
				tc.e.Model, tc.e.Timestamp = model, at
				c := tb.Cost(tc.e)
				if !c.Known || math.Abs(c.USD-tc.want) > 1e-9 {
					t.Fatalf("cost = %+v, want %v known", c, tc.want)
				}
				if c.Estimated != (model != "claude-fable-5-2") {
					t.Fatalf("estimated = %v for %s", c.Estimated, model)
				}
			})
		}
	}
	for _, tc := range []struct {
		model string
		want  float64
	}{
		{"claude-fable-5", 9.35},
		{"claude-fable-5-1", 9.275},
	} {
		e := event.UsageEvent{Model: tc.model, Timestamp: at, Input: 100_000, Output: 100_000, CacheRead: 100_000, CacheWrite5m: 100_000, CacheWrite1h: 100_000}
		if c := tb.Cost(e); !c.Known || c.Estimated || math.Abs(c.USD-tc.want) > 1e-9 {
			t.Errorf("%s cost = %+v, want %v known and exact", tc.model, c, tc.want)
		}
	}
	for _, model := range []string{"claude-fable-5-20", "claude-fable-5-2x", "claude-fable-5-3"} {
		if _, ok := tb.Lookup(model, at); ok {
			t.Errorf("unlisted model %s must remain unknown", model)
		}
	}
}
