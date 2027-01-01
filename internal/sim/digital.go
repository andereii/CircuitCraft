package sim

import "strconv"

func (d *device) binary(n int) int {
	v := 0
	for i := range n {
		if d.on(i) {
			v |= 1 << i
		}
	}
	return v
}
func (d *device) bits(start, n, value int) {
	for i := range n {
		d.bit(start+i, value&(1<<i) != 0)
	}
}
func (d *device) count(up, down, reset, reverse bool, mod int) {
	if d.edge(up) {
		if reverse {
			d.m.Count--
		} else {
			d.m.Count++
		}
	}
	if down && !d.old.Reset {
		d.m.Count--
	}
	d.m.Reset = down
	if mod > 0 {
		d.m.Count = (d.m.Count + mod) % mod
	} else {
		d.m.Count = max(0, d.m.Count)
	}
	if reset {
		d.m.Count = 0
	}
}

var segments = []int{63, 6, 91, 79, 102, 109, 125, 7, 127, 111, 119, 124, 57, 94, 121, 113}

func (d *device) logic() {
	c := d.Code
	if c >= 1309 && c <= 1317 {
		c -= 102
	}
	in := d.on(0)
	q := false
	switch {
	case c >= 1201 && c <= 1206:
		n := d.Pins - 1
		if n < 1 {
			return
		}
		mask := d.binary(n)
		switch c {
		case 1201:
			q = mask == (1<<n)-1
		case 1202:
			q = mask != 0
		case 1203:
			q = !in
		case 1204:
			for mask != 0 {
				q = !q
				mask &= mask - 1
			}
		case 1205:
			q = mask != (1<<n)-1
		case 1206:
			q = mask == 0
		}
	case c == 1207:
		q = (in || d.old.Active) && !d.on(1)
	case c == 1208:
		q = (d.old.Active != d.edge(in)) && !d.on(1)
	case c >= 1209 && c <= 1213:
		q = d.timer(in, []int{1, 6, 2, 4, 5}[c-1209])
	case c == 1214 || c == 1215:
		if c == 1214 {
			d.count(d.on(1), false, in, d.on(2), 0)
		} else {
			d.count(in, d.on(1), d.on(2), false, 0)
		}
		q = d.threshold()
	case c >= 1216 && c <= 1219:
		mod := 16
		if d.Mode == "BCD" || c == 1219 {
			mod = 10
		}
		if c == 1218 {
			d.count(in, d.on(1), d.on(2), false, mod)
		} else {
			d.count(in, false, d.on(1), false, mod)
		}
		d.bits(d.Pins-4, 4, d.m.Count)
		d.m.Active = d.m.Count > 0
		return
	case c == 1220:
		q = d.On || d.link()
	case c == 1221:
		d.m.Active = in
		d.publish(d.Ref, in)
		return
	case c == 1222 || c == 1223:
		d.m.Count = d.binary(4)
		d.m.Bits = segments[d.m.Count]
		if c == 1222 {
			d.bits(4, 7, d.m.Bits)
		}
		d.m.Active = true
		return
	case c == 1224:
		d.m.Bits = d.binary(8)
		d.m.Active = d.m.Bits != 0
		return
	case c == 1225:
		d.m.Count = d.Value & 15
		d.bits(0, 4, d.m.Count)
		d.bit(4, d.On)
		d.m.Active = true
		return
	case c == 1227:
		d.m.Active = in
		return
	case c >= 1301 && c <= 1305:
		v := d.On || d.read(d.Ref) || d.link()
		switch c {
		case 1301:
			q = v
		case 1302:
			q = !v
		case 1303:
			q = d.edge(v)
		case 1304:
			q = d.old.Prev && !v
			d.m.Prev = v
		case 1305:
			q = d.Previous.Time == 0
		}
		if q {
			d.bridge(0, 1)
		}
		d.m.Active = q && in
		return
	case c >= 1306 && c <= 1308:
		q = in
		if c == 1307 {
			q = d.Previous.Outputs[d.Ref] || in
		}
		if c == 1308 {
			q = d.Previous.Outputs[d.Ref] && !in
			if in {
				d.next.Outputs[d.Ref] = false
				d.next.Outputs["reset/"+d.Ref] = true
				return
			}
		}
	case c == 1318:
		d.out(0, plus)
		d.m.Active = true
		return
	case c == 1319:
		d.out(0, minus)
		d.m.Active = true
		return
	}
	d.m.Active = q
	if c < 1306 || c > 1308 || d.v(d.Pins-1) != minus {
		d.bit(d.Pins-1, q)
	}
	d.publish(d.Ref, q)
}

// A transition consumes upstream steps once per scan. Walk through links and
// forks, but never consume another step on the far side of a transition.
func (d *device) consumed() bool {
	queue := []Pin{{d.ID, 1}}
	seen := map[Pin]bool{}
	for len(queue) > 0 {
		a := queue[0]
		queue = queue[1:]
		if seen[a] {
			continue
		}
		seen[a] = true
		for _, w := range d.Wires {
			b := w.B
			if a == w.B {
				b = w.A
			} else if a != w.A {
				continue
			}
			for _, p := range d.Parts {
				if p.ID != b[0] {
					continue
				}
				if p.Code == 1403 && b[1] == 0 && d.last.States[p.ID].Active {
					return true
				}
				if p.Code >= 1405 && p.Code <= 1411 && b[1] < p.Pins-1 {
					queue = append(queue, Pin{p.ID, p.Pins - 1})
					if p.Code == 1406 || p.Code == 1409 {
						queue = append(queue, Pin{p.ID, 1})
					}
				}
			}
		}
	}
	return false
}
func (d *device) sequence() {
	in := d.on(0)
	q := in
	switch d.Code {
	case 1401, 1402, 1414:
		q = d.old.Active || d.Code == 1401 && d.Previous.Time == 0
		// Only consume on the following scan to keep the firing pulse visible.
		if d.consumed() {
			d.m.Reset = true
		} else {
			d.m.Reset = false
		}
		if d.old.Reset {
			q = false
		}
		if d.old.Prev {
			q = true
		}
		d.m.Prev = in
		if d.Code == 1414 {
			d.publish(d.Ref+".start", q)
			d.m.Active = q
			d.bit(1, q && (d.Link == "" || d.link()))
			d.publish(d.Ref, q)
			return
		}
	case 1403:
		q = in && (d.On || d.on(1) || d.condition()) && !d.old.Active
	case 1404:
		if d.Link != "" {
			in = in && d.condition()
			q = in
		}
		switch d.Mode {
		case "D":
			q = d.timer(in, 1)
		case "L":
			q = d.timer(in, 6) && in
		case "S":
			q = in || d.Previous.Outputs[d.Ref]
		case "R":
			q = !in && d.Previous.Outputs[d.Ref]
			if in {
				d.next.Outputs["reset/"+d.Ref] = true
			}
		}
	case 1405, 1407:
		q = in || d.on(1)
	case 1408, 1410:
		q = in && d.on(1)
	case 1406:
		q = in && (d.On || d.condition())
		d.bit(1, in && !q)
	case 1409:
		d.bit(1, in)
	case 1412:
		q = d.read("step/" + d.Ref)
	case 1413:
		d.publish("step/"+d.Ref, in)
		d.m.Active = in
		return
	}
	d.bit(d.Pins-1, q)
	d.m.Active = q
	if d.Code <= 1404 || d.Code == 1414 {
		d.publish(d.Ref, q)
	}
}
func address(prefix string, n int) string {
	return prefix + strconv.Itoa(n/8) + "." + strconv.Itoa(n%8)
}
func (d *device) io() {
	c := d.Code
	if c == 1515 || c == 1516 {
		if c == 1515 {
			d.out(0, minus)
		} else {
			d.out(0, plus)
		}
		d.m.Active = true
		return
	}
	if c == 1512 {
		d.m.Active = d.on(0) || d.On || d.Inputs[d.Ref]
		d.publish(d.Ref, d.m.Active)
		return
	}
	if c == 1513 {
		d.m.Active = d.read(d.Ref) || d.On
		d.bit(0, d.m.Active)
		return
	}
	d.m.Bits = 0
	for i := range d.Pins {
		n := d.Bank*8 + i
		output := i >= d.Pins/2
		if c == 1501 || c == 1510 {
			output = false
		}
		if c == 1502 || c == 1511 {
			output = true
		}
		if c == 1517 {
			output = d.Mask&(1<<i) != 0
		}
		v := false
		if output {
			if c != 1517 && c != 1502 && c != 1511 {
				n -= d.Pins / 2
			}
			k := address("Q", n)
			if i < len(d.Channels) && d.Channels[i] != "" {
				k = d.Channels[i]
			}
			v = d.read(k)
			if c == 1502 {
				v = d.on(i) || d.Inputs[k]
				d.publish(k, v)
			} else {
				d.bit(i, v)
			}
		} else {
			k := address("I", n)
			if i < len(d.Channels) && d.Channels[i] != "" {
				k = d.Channels[i]
			}
			v = d.Inputs[k] || d.Value&(1<<i) != 0
			if c == 1501 {
				d.bit(i, v)
			} else {
				v = v || d.on(i)
			}
			d.publish(k, v)
		}
		if v {
			d.m.Bits |= 1 << i
		}
	}
	d.m.Active = d.m.Bits != 0
}
