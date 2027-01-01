package sim

import "testing"

func TestSwitchingVariants(t *testing.T) {
	for _, c := range []int{701, 702, 703, 704, 802, 803, 804, 805, 806, 807, 808, 809, 810, 811, 812, 813, 817, 818, 819, 820, 821, 822, 823, 824} {
		first := 701
		if c >= 802 {
			first = 802
		}
		if c >= 817 {
			first = 817
		}
		kind := (c - first) % 4
		n := []int{2, 2, 4, 3}[kind]
		f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 101, 1, "L"), part(2, c, n, "S")}, Wires: []Wire{wire(1, 0, 2, 0)}}
		if kind == 2 {
			f.Wires = append(f.Wires, wire(1, 0, 2, 1))
		}
		for _, on := range []bool{false, true, false} {
			f.Parts[1].On = on
			got := cycle(t, &f).Signals[2]
			if (got[n-1] > 0) != (on != (kind == 1)) || kind >= 2 && (got[n-2] > 0) == on {
				t.Fatal(c, on, got)
			}
		}
	}
}
func TestFusedShort(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 104, 2, "X"), part(2, 201, 2, "F")}, Wires: []Wire{wire(1, 0, 2, 0), wire(2, 1, 1, 1)}}
	s := cycle(t, &f)
	if !s.States[2].Fault || s.Signals[2][1] != neutral {
		t.Fatal(s)
	}
}
func TestDCConversion(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 104, 2, "X"), part(2, 117, 4, "G"), part(3, 116, 2, "D"), part(4, 509, 3, "M")}, Wires: []Wire{wire(1, 0, 2, 0), wire(1, 1, 2, 1), wire(2, 2, 3, 0), wire(3, 1, 4, 0), wire(2, 3, 4, 1)}}
	if cycle(t, &f).States[4].Direction != 1 {
		t.Fatal("motor")
	}
	f.Wires[2].B[1] = 1
	f.Wires[3].A[1] = 0
	f.Previous = Snapshot{}
	if cycle(t, &f).States[4].Active {
		t.Fatal("diode")
	}
}
func TestPhaseOrderAndDrive(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 106, 3, "L"), part(2, 608, 8, "G1"), part(3, 501, 4, "M"), part(4, 1108, 3, "R")}}
	for i := range 3 {
		f.Wires = append(f.Wires, wire(1, i, 2, i), wire(2, 4+i, 3, i), wire(2, 4+i, 4, i))
	}
	f.Parts[1].On = true
	f.Parts[1].Value = 45
	s := cycle(t, &f)
	if s.States[3].Rate != 45 || !s.Outputs["R"] {
		t.Fatal(s)
	}
	f.Parts[1].Mode = "reverse"
	s = cycle(t, &f)
	if s.States[3].Direction != -1 || s.Outputs["R"] {
		t.Fatal(s)
	}
}
func TestVirtualPinMapping(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 1501, 8, "in"), part(2, 1502, 8, "out")}, Wires: []Wire{wire(1, 0, 2, 0)}}
	f.Parts[0].Channels = []string{"I4.2"}
	f.Parts[1].Channels = []string{"Q3.1"}
	for _, level := range []bool{true, false} {
		f.Inputs = map[string]bool{"I4.2": level}
		if cycle(t, &f).Outputs["Q3.1"] != level {
			t.Fatal(f.Previous)
		}
	}
}
func TestReceptivity(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 1401, 2, "E"), part(2, 1403, 3, "T")}, Wires: []Wire{wire(1, 1, 2, 0)}}
	f.Parts[1].Link = "FP(I0.1) * (_I0.2 + Q0.4)"
	cycle(t, &f)
	f.Inputs = map[string]bool{"I0.1": true}
	if !cycle(t, &f).Outputs["T"] {
		t.Fatal(f.Previous)
	}
	f.Parts[1].Link = "(A*"
	f.Previous = Snapshot{}
	if Step(f).Error != "condition" {
		t.Fatal("invalid expression")
	}
}
func TestPanelAndLinks(t *testing.T) {
	for _, c := range []int{1709, 1809} {
		f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 104, 2, "X"), part(2, c, 12, "KM"), part(3, 1924, 1, "Z"), part(4, 1925, 1, "Z")}, Wires: []Wire{wire(1, 0, 2, 0), wire(1, 1, 2, 1), wire(1, 0, 2, 2), wire(2, 3, 3, 0)}}
		if cycle(t, &f).Signals[4][0] != 1 {
			t.Fatal(c, f.Previous)
		}
	}
}
func TestDisplay(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 1225, 5, "P"), part(2, 1222, 11, "D"), part(3, 1224, 8, "H")}}
	for i := range 4 {
		f.Wires = append(f.Wires, wire(1, i, 2, i))
	}
	for i := range 7 {
		f.Wires = append(f.Wires, wire(2, i+4, 3, i))
	}
	for i := range 16 {
		f.Parts[0].Value = i
		if cycle(t, &f).States[3].Bits != segments[i] {
			t.Fatal(i)
		}
	}
}

func TestStepperDirection(t *testing.T) {
	for _, mode := range []string{"", "dual", "half"} {
		f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 1220, 1, "CLK"), part(2, 1220, 1, "DIR"), part(3, 617, 8, "D"), part(4, 512, 4, "M")}, Wires: []Wire{wire(1, 0, 3, 0), wire(2, 0, 3, 1)}}
		f.Parts[2].Mode = mode
		for i := range 4 {
			f.Wires = append(f.Wires, wire(3, i+3, 4, i))
		}
		cycle(t, &f)
		f.Parts[0].On = true
		if cycle(t, &f).States[4].Direction != 1 {
			t.Fatal("forward", mode)
		}
		f.Parts[0].On = false
		f.Parts[1].On = true
		cycle(t, &f)
		f.Parts[0].On = true
		if cycle(t, &f).States[4].Direction != -1 {
			t.Fatal("reverse", mode, f.Previous)
		}
	}
}
func TestLadderRails(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 1318, 1, "+"), part(2, 1301, 2, "I0.0"), part(3, 1306, 2, "Q0.0"), part(4, 1319, 1, "-")}, Wires: []Wire{wire(1, 0, 2, 0), wire(2, 1, 3, 0), wire(3, 1, 4, 0)}, Inputs: map[string]bool{"I0.0": true}}
	if !cycle(t, &f).Outputs["Q0.0"] {
		t.Fatal(f.Previous)
	}
}
func TestDriveAndInjectedFault(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 104, 2, "L"), part(2, 306, 4, "Q"), part(3, 607, 7, "G")}, Wires: []Wire{wire(1, 0, 2, 0), wire(1, 1, 2, 1), wire(2, 2, 3, 0), wire(2, 3, 3, 1)}}
	f.Parts[2].Mode = "ramp"
	f.Parts[2].On = true
	f.Parts[2].Value = 50
	if cycle(t, &f).States[3].Rate != 25 {
		t.Fatal(f.Previous)
	}
	if cycle(t, &f).States[3].Rate != 50 {
		t.Fatal(f.Previous)
	}
	f.Parts[1].Value = 5
	if cycle(t, &f).States[3].Active || !f.Previous.States[2].Fault {
		t.Fatal(f.Previous)
	}
}
