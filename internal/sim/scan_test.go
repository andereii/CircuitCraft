package sim

import (
	"encoding/json"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func part(id, code, pins int, ref string) Part {
	return Part{ID: id, Code: code, Pins: pins, Ref: ref, Delay: 100, Limit: 2}
}
func wire(a, i, b, j int) Wire { return Wire{Pin{a, i}, Pin{b, j}} }
func cycle(t *testing.T, f *Frame) Snapshot {
	t.Helper()
	f.Previous = Step(*f)
	if f.Previous.Error != "" {
		t.Fatalf("unexpected %s: %+v", f.Previous.Error, f.Previous.States)
	}
	return f.Previous
}
func TestCatalog(t *testing.T) {
	data, err := os.ReadFile("../../frontend/src/editor/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]json.RawMessage
	if err = json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, r := range rows {
		var code int
		var labels string
		if json.Unmarshal(r[0], &code) != nil || json.Unmarshal(r[3], &labels) != nil || seen[code] {
			t.Fatal(code)
		}
		seen[code] = true
		if code >= 1901 && code <= 1910 || code >= 1912 && code <= 1916 || code == 1226 || code == 1320 || code == 1321 {
			continue
		}
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			p := part(1, code, len(strings.Fields(labels)), "K")
			f := Frame{Version: 1, Delta: 50, Parts: []Part{p}}
			cycle(t, &f)
			f.Parts[0].On = true
			a, b := Step(f), Step(f)
			if a.Error != "" || len(a.Signals[1]) != p.Pins || !reflect.DeepEqual(a, b) {
				t.Fatal(code, a)
			}
		})
	}
	for g, n := range []int{21, 10, 15, 10, 14, 17, 16, 24, 16, 17, 12, 27, 21, 14, 17, 10, 23, 23, 25} {
		for i := 1; i <= n; i++ {
			if !seen[(g+1)*100+i] {
				t.Fatal(g+1, i)
			}
		}
	}
	if len(seen) != 332 {
		t.Fatal(len(seen))
	}
}
func TestHoldingCircuit(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{
		part(1, 104, 2, "X"), part(2, 803, 2, "S0"), part(3, 802, 2, "S1"), part(4, 701, 2, "KM1"), part(5, 1001, 2, "KM1"), part(6, 106, 3, "X2"), part(7, 403, 6, "KM1"), part(8, 501, 4, "M")},
		Wires: []Wire{wire(1, 0, 2, 0), wire(2, 1, 3, 0), wire(2, 1, 4, 0), wire(3, 1, 5, 0), wire(4, 1, 5, 0), wire(1, 1, 5, 1)}}
	for i := range 3 {
		f.Wires = append(f.Wires, wire(6, i, 7, i), wire(7, 3+i, 8, i))
	}
	for _, v := range [][3]bool{{false, false, false}, {true, false, true}, {false, false, true}, {false, true, false}, {false, false, false}} {
		f.Parts[2].On = v[0]
		f.Parts[1].On = v[1]
		s := cycle(t, &f)
		if s.States[8].Active != v[2] || s.Outputs["KM1"] != v[2] {
			t.Fatal(v, s)
		}
	}
}
func TestVirtualIO(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 1501, 8, "IN"), part(2, 1306, 2, "Q0.2"), part(3, 1513, 1, "Q0.2"), part(4, 1221, 1, "probe")}, Wires: []Wire{wire(1, 4, 2, 0), wire(3, 0, 4, 0)}}
	for _, v := range []bool{true, false, true} {
		f.Inputs = map[string]bool{"I0.4": v}
		b, err := json.Marshal(f)
		if err != nil {
			t.Fatal(err)
		}
		out, err := Exchange(b)
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(out, &f.Previous); err != nil {
			t.Fatal(err)
		}
		if f.Previous.Outputs["probe"] != v || f.Previous.Outputs["Q0.2"] != v {
			t.Fatal(f.Previous)
		}
	}
}
func TestTimersAndEdges(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 1220, 1, "I"), part(2, 1209, 2, "T"), part(3, 1214, 4, "C")}, Wires: []Wire{wire(1, 0, 2, 0), wire(1, 0, 3, 1)}}
	for i, v := range []bool{false, true, true, false, true} {
		f.Parts[0].On = v
		s := cycle(t, &f)
		if s.Outputs["T"] != (i == 2) || s.Outputs["C"] != (i == 4) {
			t.Fatal(i, s)
		}
	}
}
func TestGates(t *testing.T) {
	for c, truth := range map[int]int{1201: 8, 1202: 14, 1204: 6, 1205: 7, 1206: 1} {
		for i := range 4 {
			f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 1225, 5, "D"), part(2, c, 3, "Q")}, Wires: []Wire{wire(1, 0, 2, 0), wire(1, 1, 2, 1)}}
			f.Parts[0].Value = i
			if cycle(t, &f).Outputs["Q"] != (truth&(1<<i) != 0) {
				t.Fatal(c, i)
			}
		}
	}
}
func TestFaults(t *testing.T) {
	f := Frame{Version: 1, Delta: 50, Parts: []Part{part(1, 104, 2, "L")}, Wires: []Wire{wire(1, 0, 1, 1)}}
	if Step(f).Error != "short" {
		t.Fatal("short")
	}
	f.Wires[0].A[1] = 3
	if Step(f).Error != "wire" {
		t.Fatal("pin")
	}
	f.Parts[0] = part(1, 1203, 2, "U")
	f.Wires[0].A[1] = 0
	if Step(f).Error != "unstable" {
		t.Fatal("loop")
	}
}
func TestMotionAndSequence(t *testing.T) {
	f := Frame{Version: 1, Delta: 100, Parts: []Part{part(1, 1401, 2, "E0"), part(2, 1403, 3, "T"), part(3, 1402, 2, "E1"), part(4, 1602, 4, "A")}, Wires: []Wire{wire(1, 1, 2, 0), wire(2, 2, 3, 0), wire(3, 1, 4, 0)}}
	f.Parts[1].Link = "I0.0"
	if !cycle(t, &f).Outputs["E0"] {
		t.Fatal("initial")
	}
	f.Inputs = map[string]bool{"I0.0": true}
	cycle(t, &f)
	s := cycle(t, &f)
	if s.Outputs["E0"] || !s.Outputs["E1"] || s.States[4].Position != 50 {
		t.Fatal(s)
	}
}
