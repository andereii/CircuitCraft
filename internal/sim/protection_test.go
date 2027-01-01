package sim

import "testing"

func TestProtectionFollowsInjectedFault(t *testing.T) {
	for _, tc := range []struct{ code, pins int }{{201, 2}, {206, 2}, {304, 6}, {306, 4}, {308, 6}, {312, 6}, {1703, 8}, {1704, 8}, {1705, 10}, {1706, 10}, {1805, 10}} {
		output := tc.pins / 2
		if tc.pins == 10 {
			output = 3
		}
		f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 101, 1, "L"), part(2, tc.code, tc.pins, "F")}, Wires: []Wire{wire(1, 0, 2, 0)}}
		check := func(step string, fault bool) {
			t.Helper()
			s := cycle(t, &f)
			if s.States[2].Fault != fault || s.Outputs["F"] != fault || (s.Signals[2][output] == 1) == fault {
				t.Fatalf("%d %s: %+v %v", tc.code, step, s.States[2], s.Signals[2])
			}
		}
		check("start", false)
		f.Parts[1].On = true
		check("injected", true)
		check("still injected", true)
		f.Parts[1].On = false
		check("released", false)
		f.Parts[1].Value = f.Parts[1].Limit
		check("overload", true)
		f.Parts[1].Value = 0
		check("load removed", false)
	}
}

func TestShortCircuitTripStaysUntilRearmed(t *testing.T) {
	short := wire(2, 1, 1, 1)
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 104, 2, "X"), part(2, 301, 2, "QF")}, Wires: []Wire{wire(1, 0, 2, 0), short}}
	rearm := func() {
		m := f.Previous.States[2]
		m.Fault, m.Latched = false, false
		f.Previous.States[2] = m
	}
	for range 3 {
		if !cycle(t, &f).States[2].Fault {
			t.Fatal("must stay open")
		}
	}
	rearm()
	if !cycle(t, &f).States[2].Fault {
		t.Fatal("must trip again on a persistent short")
	}
	f.Wires = f.Wires[:1]
	if !cycle(t, &f).States[2].Fault {
		t.Fatal("must not reclose by itself")
	}
	rearm()
	if cycle(t, &f).States[2].Fault {
		t.Fatal("must close after rearming")
	}
}
