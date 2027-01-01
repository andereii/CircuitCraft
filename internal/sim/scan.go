package sim

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
)

// Frame is the portable, stateless boundary shared by desktop and virtual plants.
// A caller supplies the last committed frame and advances one virtual scan.
type Frame struct {
	Version  int
	Parts    []Part
	Wires    []Wire
	Inputs   map[string]bool
	Previous Snapshot
	Delta    int
}
type Part struct {
	ID, Code, Pins                             int
	Channels                                   []string
	Ref, Link, Mode                            string
	On                                         bool
	Off, Value, Delay, Limit, Bank, Mask, Days int
}
type Pin [2]int
type Wire struct{ A, B Pin }
type Memory struct {
	Active, Prev, Reset, Fault bool
	// Latched keeps a protection open until the caller clears it.
	Latched                                     bool
	Age, Count, Position, Direction, Bits, Rate int
}
type Snapshot struct {
	Inputs  map[string]bool
	Time    int
	States  map[int]Memory
	Outputs map[string]bool
	Signals map[int][]int
	Error   string
}
type scan struct {
	*Frame
	last, next Snapshot
	sources    map[Pin]int
	roots      map[Pin]Pin
}

const (
	neutral = -1
	earth   = -2
	minus   = -3
	plus    = 4
	high    = 5
)

func (s *scan) root(a Pin) Pin {
	r, ok := s.roots[a]
	if !ok {
		return a
	}
	for {
		next, ok := s.roots[r]
		if !ok {
			break
		}
		r = next
	}
	s.roots[a] = r
	return r
}
func (s *scan) join(a, b Pin) {
	a, b = s.root(a), s.root(b)
	if a != b {
		s.roots[a] = b
	}
}
func (s *scan) solve() {
	levels := map[Pin]int{}
	for p, v := range s.sources {
		if v == 0 {
			continue
		}
		r := s.root(p)
		if old := levels[r]; old != 0 && old != v {
			if old == high && v > 0 {
				levels[r] = v
				continue
			}
			if v == high && old > 0 {
				continue
			}
			levels[r] = 99
		} else {
			levels[r] = v
		}
	}
	for _, p := range s.Parts {
		vals := make([]int, p.Pins)
		for i := range vals {
			vals[i] = levels[s.root(Pin{p.ID, i})]
			if vals[i] == 99 {
				s.next.Error = "short"
			}
		}
		s.next.Signals[p.ID] = vals
	}
}
func equal(a, b Snapshot) bool {
	return maps.Equal(a.Outputs, b.Outputs) && maps.Equal(a.States, b.States) && maps.EqualFunc(a.Signals, b.Signals, slices.Equal[[]int])
}
func empty(t int) Snapshot {
	return Snapshot{Time: t, States: map[int]Memory{}, Outputs: map[string]bool{}, Signals: map[int][]int{}}
}
func Step(f Frame) Snapshot {
	if f.Version != 1 || f.Delta < 1 || f.Delta > 1000 || len(f.Parts) > 1000 || len(f.Wires) > 5000 {
		return Snapshot{Error: "frame"}
	}
	sizes := map[int]int{}
	for _, p := range f.Parts {
		if _, ok := sizes[p.ID]; ok || p.ID < 1 || p.Pins < 0 || p.Pins > 32 || p.Code < 101 || p.Code > 1925 {
			return Snapshot{Error: "part"}
		}
		sizes[p.ID] = p.Pins
	}
	for _, w := range f.Wires {
		for _, a := range []Pin{w.A, w.B} {
			if a[1] < 0 || a[1] >= sizes[a[0]] {
				return Snapshot{Error: "wire"}
			}
		}
	}
	s := scan{Frame: &f, last: f.Previous}
	for pass := 0; pass < min(256, 12+4*len(f.Parts)); pass++ {
		s.next = empty(f.Previous.Time + f.Delta)
		s.next.Inputs = maps.Clone(f.Inputs)
		s.roots = map[Pin]Pin{}
		s.sources = map[Pin]int{}
		for _, w := range f.Wires {
			s.join(w.A, w.B)
		}
		for _, p := range f.Parts {
			d := device{Part: p, scan: &s, old: f.Previous.States[p.ID], m: f.Previous.States[p.ID]}
			d.run()
			s.next.States[p.ID] = d.m
		}
		for k, v := range s.next.Outputs {
			if v && strings.HasPrefix(k, "reset/") {
				s.next.Outputs[k[6:]] = false
			}
		}
		s.solve()
		if equal(s.next, s.last) {
			return s.next
		}
		s.last = s.next
	}
	s.next.Error = "unstable"
	return s.next
}
func Exchange(data []byte) ([]byte, error) {
	var f Frame
	if len(data) > 8<<20 || json.Unmarshal(data, &f) != nil {
		return nil, errors.New("frame")
	}
	return json.Marshal(Step(f))
}

type device struct {
	Part
	*scan
	old, m Memory
}

func (d *device) v(i int) int {
	a := d.last.Signals[d.ID]
	if i < 0 || i >= len(a) {
		return 0
	}
	return a[i]
}
func (d *device) on(i int) bool { return d.v(i) > 0 && d.v(i) != 99 }
func (d *device) pair(a, b int) bool {
	x, y := d.v(a), d.v(b)
	return x != 0 && y != 0 && x != earth && y != earth && x != y && x != 99 && y != 99 && (x > 0 || y > 0)
}
func (d *device) out(i, v int) {
	if i >= 0 && i < d.Pins {
		d.sources[Pin{d.ID, i}] = v
	}
}
func (d *device) bit(i int, v bool) {
	if v {
		d.out(i, high)
	}
}
func (d *device) bridge(a, b int) {
	if a >= 0 && b >= 0 && max(a, b) < d.Pins {
		d.join(Pin{d.ID, a}, Pin{d.ID, b})
	}
}
func (d *device) through(n int) {
	for i := range n {
		d.bridge(i, i+n)
	}
}
func (d *device) read(key string) bool { return key != "" && (d.Inputs[key] || d.last.Outputs[key]) }
func (d *device) publish(key string, v bool) {
	if key != "" {
		d.next.Outputs[key] = v || d.next.Outputs[key]
	}
}
func (d *device) edge(in bool) bool { d.m.Prev = in; return in && !d.old.Prev }
func (d *device) timer(input bool, kind int) bool {
	t := max(1, d.Delay)
	d.m.Age = d.old.Age + d.Delta
	if input != d.old.Prev {
		d.m.Age = d.Delta
	}
	rise := d.edge(input)
	switch kind {
	case 1:
		return input && d.m.Age >= t
	case 2:
		return input || d.old.Active && d.m.Age < t
	case 3:
		if !input && d.Off > 0 {
			t = d.Off
		}
		if d.m.Age >= t {
			return input
		}
		return d.old.Active
	case 4:
		return input && (d.m.Age-1)/t%2 == 0
	case 5:
		if d.Off > 0 {
			return input && (d.m.Age-1)%(t+d.Off) < t
		}
		return input && (d.m.Age-1)%t < d.Delta
	case 6:
		d.m.Age = max(0, d.old.Age-d.Delta)
		if rise {
			d.m.Age = t
		}
		return d.m.Age > 0
	}
	return input
}
func (d *device) contact(kind int, v bool) {
	switch kind {
	case 0:
		if v {
			d.bridge(0, 1)
		}
	case 1:
		if !v {
			d.bridge(0, 1)
		}
	case 2:
		if v {
			d.bridge(1, 3)
		} else {
			d.bridge(0, 2)
		}
	case 3:
		if v {
			d.bridge(0, 2)
		} else {
			d.bridge(0, 1)
		}
	}
}
func (d *device) threshold() bool {
	if d.m.Count >= d.Limit {
		return true
	}
	return d.Off > 0 && d.m.Count > d.Off && d.old.Active
}
func (d *device) run() {
	c := d.Code
	sizes := [...]int{0, 21, 10, 15, 10, 14, 17, 16, 24, 16, 17, 12, 27, 21, 14, 17, 10, 23, 23, 25}
	if c%100 == 0 || c%100 > sizes[c/100] {
		d.next.Error = "part"
		return
	}
	d.m.Active = false
	switch {
	case c < 700:
		d.power()
	case c < 1000:
		d.contacts()
	case c < 1200:
		d.relays()
	case c < 1400:
		d.logic()
	case c < 1500:
		d.sequence()
	case c < 1600:
		d.io()
	case c < 1700:
		d.motion()
	case c < 1900:
		d.panel()
	case c == 1924:
		d.publish("wire/"+d.Ref, d.on(0))
		d.m.Active = d.on(0)
	case c == 1925:
		for _, p := range d.Parts {
			if p.Code == 1924 && p.Ref == d.Ref {
				d.join(Pin{p.ID, 0}, Pin{d.ID, 0})
			}
		}
		d.m.Active = d.on(0)
	default:
		d.through(d.Pins / 2)
		d.m.Active = d.on(0)
	}
}
func (d *device) link() bool { return d.read(strings.TrimSpace(d.Link)) }
