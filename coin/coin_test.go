package coin

import (
	"testing"

	sdkmath "cosmossdk.io/math"
)

func TestNewDerivesBase(t *testing.T) {
	cases := []struct {
		display string
		exp     uint32
		base    string
	}{
		{"demo", 6, "udemo"},
		{"demo", 9, "ndemo"},
		{"demo", 18, "ademo"},
		{"demo", 3, "mdemo"},
		{"demo", 0, "demo"},
	}
	for _, c := range cases {
		m, err := New("Demo Coin", "DEMO", c.display, c.exp)
		if err != nil {
			t.Fatalf("New(%d): %v", c.exp, err)
		}
		if m.Base != c.base {
			t.Errorf("exp %d: base = %q, want %q", c.exp, m.Base, c.base)
		}
	}
	if _, err := New("Demo", "DEMO", "demo", 7); err == nil {
		t.Error("exponent 7 has no SI prefix and must fail")
	}
}

func TestValidate(t *testing.T) {
	good := Metadata{Name: "Demo", Symbol: "DEMO", Base: "udemo", Display: "demo", Exponent: 6}
	if err := good.Validate(); err != nil {
		t.Fatalf("good metadata rejected: %v", err)
	}
	bad := map[string]func(*Metadata){
		"empty name":       func(m *Metadata) { m.Name = " " },
		"lower symbol":     func(m *Metadata) { m.Symbol = "demo" },
		"short symbol":     func(m *Metadata) { m.Symbol = "D" },
		"digit symbol":     func(m *Metadata) { m.Symbol = "1DEMO" },
		"bad base":         func(m *Metadata) { m.Base = "u d" },
		"bad display":      func(m *Metadata) { m.Display = "" },
		"huge exponent":    func(m *Metadata) { m.Exponent = 19 },
		"zero exp differs": func(m *Metadata) { m.Exponent = 0 },
		"same with exp":    func(m *Metadata) { m.Base = "demo" },
	}
	for name, mutate := range bad {
		m := good
		mutate(&m)
		if err := m.Validate(); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestConversions(t *testing.T) {
	m, _ := New("Demo", "DEMO", "demo", 6)
	toBase := map[string]string{
		"1":         "1000000",
		"1.5":       "1500000",
		"0.000001":  "1",
		"0":         "0",
		"123.45":    "123450000",
		" 2 ":       "2000000",
		"1000000.1": "1000000100000",
	}
	for in, want := range toBase {
		got, err := m.ToBase(in)
		if err != nil {
			t.Errorf("ToBase(%q): %v", in, err)
			continue
		}
		if got.String() != want {
			t.Errorf("ToBase(%q) = %s, want %s", in, got, want)
		}
	}
	for _, in := range []string{"0.0000001", "-1", "abc", ""} {
		if _, err := m.ToBase(in); err == nil {
			t.Errorf("ToBase(%q) must fail", in)
		}
	}

	toDisplay := map[string]string{
		"1500000":  "1.5",
		"1":        "0.000001",
		"0":        "0",
		"1000000":  "1",
		"123456":   "0.123456",
		"-2500000": "-2.5",
	}
	for in, want := range toDisplay {
		n, _ := sdkmath.NewIntFromString(in)
		if got := m.ToDisplay(n); got != want {
			t.Errorf("ToDisplay(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestZeroExponentConversions(t *testing.T) {
	m, _ := New("Point", "PNT", "point", 0)
	n, err := m.ToBase("42")
	if err != nil || n.String() != "42" {
		t.Fatalf("ToBase = %v, %v", n, err)
	}
	if _, err := m.ToBase("1.5"); err == nil {
		t.Error("fractions must fail when exponent is 0")
	}
	if got := m.ToDisplay(n); got != "42" {
		t.Errorf("ToDisplay = %q", got)
	}
}

func TestRoundTrip(t *testing.T) {
	m, _ := New("Demo", "DEMO", "demo", 18)
	for _, s := range []string{"1", "0.000000000000000001", "123456789.123456789", "0.5"} {
		n, err := m.ToBase(s)
		if err != nil {
			t.Fatalf("ToBase(%q): %v", s, err)
		}
		if back := m.ToDisplay(n); back != s {
			t.Errorf("round trip %q -> %q", s, back)
		}
	}
}

func TestBankRoundTrip(t *testing.T) {
	m, _ := New("Demo Coin", "DEMO", "demo", 6)
	m.Description = "A demo coin"
	b := m.Bank()
	if err := b.Validate(); err != nil {
		t.Fatalf("bank metadata invalid: %v", err)
	}
	if len(b.DenomUnits) != 2 || b.DenomUnits[0].Denom != "udemo" || b.DenomUnits[1].Exponent != 6 {
		t.Fatalf("unexpected denom units: %+v", b.DenomUnits)
	}
	back, err := FromBank(b)
	if err != nil {
		t.Fatal(err)
	}
	if back != m {
		t.Errorf("round trip changed metadata: %+v vs %+v", back, m)
	}

	zero, _ := New("Point", "PNT", "point", 0)
	zb := zero.Bank()
	if err := zb.Validate(); err != nil {
		t.Fatalf("zero exponent bank metadata invalid: %v", err)
	}
	if len(zb.DenomUnits) != 1 {
		t.Errorf("zero exponent must have one unit, got %d", len(zb.DenomUnits))
	}
}

func TestCoin(t *testing.T) {
	m, _ := New("Demo", "DEMO", "demo", 6)
	c := m.Coin(sdkmath.NewInt(5))
	if c.Denom != "udemo" || c.Amount.Int64() != 5 {
		t.Errorf("unexpected coin %s", c)
	}
}
