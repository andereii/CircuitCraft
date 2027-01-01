package sim

var feeds = [][]int{nil, {1}, {neutral}, {earth}, {1, neutral}, {1, neutral, earth}, {1, 2, 3}, {1, 2, 3, earth}, {1, 2, 3, neutral}, {1, 2, 3, neutral, earth}, {plus}, {minus}, {plus, minus}, {earth}}

func (d *device) phase(i int) int {
	a, b, c := d.v(i), d.v(i+1), d.v(i+2)
	if a < 1 || a > 3 || b < 1 || b > 3 || c < 1 || c > 3 || a == b || b == c || a == c {
		return 0
	}
	if (a%3)+1 == b {
		return 1
	}
	return -1
}

// trip reports whether a protection is open. An injected fault or load follows
// its input. A short circuit or trip signal may vanish as soon as the device
// opens, so it stays latched until the caller clears Latched.
func (d *device) trip(poles int) bool {
	latched := d.link() || d.old.Latched || d.last.States[d.ID].Latched
	for i := range min(poles, d.Pins) {
		latched = latched || d.v(i) == 99
	}
	d.m.Latched = latched
	// Value is an injected load or residual current in the same units as Limit.
	return latched || d.On || d.Limit > 0 && d.Value >= d.Limit
}
func (d *device) protection() {
	trip := d.trip(d.Pins)
	d.m.Fault = trip
	d.m.Active = !trip
	if !trip {
		d.through(d.Pins / 2)
	}
	d.publish(d.Ref, trip)
}
func (d *device) power() {
	c := d.Code
	ok := d.pair(0, 1)
	abc := d.phase(0)
	switch {
	case c <= 113:
		if c < 101 {
			return
		}
		for i, v := range feeds[c-100] {
			d.out(i, v)
		}
		d.m.Active = true
	case c == 114:
		if ok {
			d.out(2, 1)
			d.out(3, neutral)
		}
		d.m.Active = ok
	case c == 115:
		if abc != 0 {
			for i := range 3 {
				d.out(i+3, d.v(i))
			}
		}
		d.m.Active = abc != 0
	case c == 116:
		if d.on(0) {
			d.out(1, d.v(0))
			d.m.Active = true
		}
	case c >= 117 && c <= 120:
		if c == 119 {
			ok = abc != 0
		}
		if c == 120 {
			ok = true
		}
		if ok {
			i := map[int]int{117: 2, 118: 2, 119: 3, 120: 0}[c]
			d.out(i, plus)
			d.out(i+1, minus)
		}
		d.m.Active = ok
	case c == 121:
		d.m.Active = ok
	case c == 314 || c == 315:
		d.m.Active = d.On || d.link() || d.Value > d.Limit
		d.publish(d.Ref, d.m.Active)
	case c < 400:
		d.protection()
	case c < 406:
		d.m.Active = d.read(d.Ref) || d.On || d.link()
		for _, p := range d.Parts {
			if p.Code == 410 && d.m.Active {
				if p.Link == d.Ref && d.read(p.Ref) && !d.Previous.Outputs[p.Link] {
					d.m.Active = false
				}
				if p.Ref == d.Ref && d.read(p.Link) && d.Previous.Outputs[p.Link] {
					d.m.Active = false
				}
			}
		}
		if d.m.Active {
			d.through(d.Pins / 2)
		}
	case c < 410:
		d.m.Active = d.On || d.link()
		if d.m.Active {
			d.through(d.Pins / 2)
		}
	case c == 410:
		d.m.Active = d.read(d.Link) && d.read(d.Ref)
	case c < 600:
		d.motor(abc)
	case c == 601:
		d.m.Active = ok
	case c == 602:
		for i := range 3 {
			d.m.Active = d.m.Active || d.pair(i, 3+i)
		}
	case c == 603:
		if abc != 0 {
			for i := range 3 {
				d.out(i+3, d.v(i))
				d.out(i+6, d.v(i))
			}
			d.m.Active = true
		}
	case c == 605 || c == 606 || c == 609 || c == 614:
		a, b := d.on(0), d.on(1)
		if c == 605 {
			a = a && d.pair(1, 2)
			b = false
		}
		if c == 606 {
			a = a && d.pair(2, 3)
			b = b && d.pair(2, 3)
		}
		if c == 609 || c == 614 {
			d.out(4, plus)
			a = d.on(2)
			b = c == 609 && d.on(3)
			if a || b {
				d.bridge(0, 1)
			}
		}
		d.m.Active = (a != b || d.On || d.link()) && ((c != 609 && c != 614) || d.Value > 0)
		d.publish(d.Ref, d.m.Active)
		d.publish(d.Ref+"/rev", b && !a)
	case c >= 615:
		d.driver()
	default:
		if c == 604 || c == 608 || c >= 612 {
			ok = abc != 0
		}
		enabled := d.On || d.read(d.Ref) || d.link()
		if c == 604 {
			for _, p := range d.Parts {
				if p.Code == 605 && p.Ref == d.Ref {
					if enabled {
						d.m.Age = d.old.Age + d.Delta
					} else {
						d.m.Age = 0
					}
					d.m.Rate = min(100, d.m.Age*100/max(p.Delay, 1))
				}
			}
		} else {
			rate := d.Value
			for _, p := range d.Parts {
				if p.Ref == d.Ref && (p.Code == 609 || p.Code == 614) {
					rate = p.Value
				}
			}
			if !enabled && d.Mode != "ramp" {
				rate = 0
			}
			if d.Delay > 0 && d.Mode == "ramp" {
				delta := max(1, d.Delta*max(rate, d.old.Rate)/d.Delay)
				if !enabled {
					rate = 0
				}
				rate = min(d.old.Rate+delta, max(d.old.Rate-delta, rate))
				enabled = rate > 0
			}
			if rate <= 0 {
				enabled = false
			}
			d.m.Rate = rate
		}
		d.m.Active = ok && enabled
		if !d.m.Active {
			return
		}
		rev := d.read(d.Ref+"/rev") || d.Mode == "reverse"
		if c <= 608 {
			start := d.Pins - 4
			for j := range 3 {
				v := j + 1
				if rev && j < 2 {
					v = 2 - j
				}
				d.out(start+j, v)
			}
		} else {
			i := 3
			if c >= 612 {
				i = 4
			}
			a, b := plus, minus
			if rev {
				a, b = b, a
			}
			d.out(i, a)
			d.out(i+1, b)
			d.out(i+2, plus)
			d.out(i+3, minus)
		}
	}
}
func (d *device) motor(abc int) {
	dir := abc
	d.m.Rate = 0
	if abc != 0 || d.pair(0, 1) {
		for _, p := range d.Parts {
			if p.Code == 607 || p.Code == 608 || p.Code >= 610 && p.Code <= 613 {
				start := 3
				if p.Code == 608 || p.Code >= 612 {
					start = 4
				}
				if d.root(Pin{p.ID, start}) == d.root(Pin{d.ID, 0}) {
					d.m.Rate = d.last.States[p.ID].Rate
				}
			}
		}
	}
	switch d.Code {
	case 502:
		r := func(i int) Pin { return d.root(Pin{d.ID, i}) }
		star := r(4) == r(5) && r(5) == r(6)
		delta := abc != 0 && d.phase(4) != 0 && d.v(0) != d.v(5) && d.v(1) != d.v(6) && d.v(2) != d.v(4)
		if !star && !delta {
			dir = 0
		}
	case 504:
		dir = 0
		if d.pair(0, 1) {
			dir = 1
			if d.pair(3, 4) && d.v(3) == d.v(1) {
				dir = -1
			}
		}
	case 508:
		if d.root(Pin{d.ID, 4}) != d.root(Pin{d.ID, 5}) || d.root(Pin{d.ID, 5}) != d.root(Pin{d.ID, 6}) {
			if !(d.pair(4, 5) && d.pair(5, 6)) {
				dir = 0
			}
		}
	case 503, 505, 513:
		dir = 0
		if d.pair(0, 1) {
			dir = 1
		}
	case 506, 507:
		if v := d.phase(4); v != 0 {
			dir = v * 2
		}
	case 509, 510, 514:
		dir = 0
		if d.pair(0, 1) && (d.Code != 510 || d.pair(3, 4)) {
			dir = 1
			if d.v(0) < 0 {
				dir = -1
			}
		}
		if d.Code == 514 {
			d.travel(dir)
		}
	case 511, 512:
		bits := d.binary(4)
		if bits != 0 && bits != d.old.Bits {
			phase := map[int]int{1: 0, 3: 1, 2: 2, 6: 3, 4: 4, 12: 5, 8: 6, 9: 7}
			newPhase, ok := phase[bits]
			if ok {
				dir = 1
				if (newPhase-phase[d.old.Bits]+8)%8 > 4 && d.old.Bits != 0 {
					dir = -1
				}
			}
			d.m.Count = d.old.Count + dir
		}
		d.m.Bits = bits
	}
	d.m.Direction = dir
	d.m.Active = dir != 0
	d.publish(d.Ref, d.m.Active)
}
func (d *device) driver() {
	offset := d.Pins - 5
	if d.Code == 615 {
		for i := range 4 {
			d.bit(offset+i, d.on(i))
			d.m.Active = d.m.Active || d.on(i)
		}
	} else {
		if d.edge(d.on(0)) {
			if d.Code == 617 && d.on(1) {
				d.m.Count--
			} else {
				d.m.Count++
			}
		}
		if d.Code == 616 && d.on(1) && !d.old.Reset {
			d.m.Count--
		}
		d.m.Reset = d.on(1)
		d.m.Active = !d.on(2)
		if d.m.Active {
			phase := d.m.Count & 3
			pattern := 1 << phase
			if d.Mode == "half" {
				pattern = []int{1, 3, 2, 6, 4, 12, 8, 9}[d.m.Count&7]
			}
			if d.Mode == "dual" {
				pattern = []int{3, 6, 12, 9}[phase]
			}
			d.bits(offset, 4, pattern)
		}
	}
	d.out(d.Pins-1, plus)
}
func (d *device) contacts() {
	c := d.Code
	input := d.On || d.link()
	switch {
	case c < 800:
		input = input || d.read(d.Ref)
		d.m.Active = d.timer(input, []int{0, 1, 2, 3}[(c-701)/4])
		d.contact((c-701)%4, d.m.Active)
	case c == 814 || c == 815:
		pos := d.Value % 3
		if pos < 0 {
			pos = 0
		}
		if c == 815 {
			d.bridge(0, pos+1)
		} else if pos > 0 {
			d.bridge(0, pos)
		}
		d.m.Active = pos > 0
	case c == 816:
		if input {
			d.bridge(0, 3)
			d.bridge(1, 2)
		} else {
			d.through(2)
		}
		d.m.Active = input
	case c < 900:
		if c >= 821 || c >= 802 && c <= 805 {
			input = input || d.read(d.Ref)
		}
		d.m.Active = input
		if c == 801 {
			d.contact(0, input)
		} else if c >= 817 {
			d.contact((c-817)%4, input)
		} else {
			d.contact((c-802)%4, input)
		}
		if c < 821 {
			if c >= 802 && c <= 805 {
				d.publish(d.Ref, d.On || d.link())
			} else {
				d.publish(d.Ref, input)
			}
		}
	case c == 908:
		d.m.Active = d.pair(0, 1)
		d.publish(d.Ref, d.m.Active)
	default:
		if c == 907 || c == 909 || c == 910 {
			input = input || d.read(d.Ref)
		}
		if c >= 911 && d.Limit > 0 && d.Value >= d.Limit {
			input = true
		}
		if c%2 == 0 {
			input = !input
		}
		d.m.Active = input
		if c == 907 {
			if d.pair(0, 1) {
				if input {
					d.bridge(2, 4)
				} else {
					d.bridge(2, 3)
				}
			}
		} else if d.Pins == 3 {
			if input && d.pair(0, 1) {
				if d.Mode == "NPN" {
					d.bridge(1, 2)
				} else {
					d.bridge(0, 2)
				}
			}
		} else if input {
			d.bridge(0, 1)
		}
		d.publish(d.Ref+"/Q", input)
	}
}
func (d *device) relays() {
	c := d.Code
	v := d.pair(0, 1)
	switch {
	case c == 1002:
		v = (d.old.Active || d.pair(0, 2)) && !d.pair(1, 2)
	case c == 1003:
		v = d.old.Active != d.edge(v)
	case c >= 1005 && c <= 1009:
		v = d.timer(v, c-1004)
	case c == 1010:
		minute := ((d.Value+d.next.Time/60000)%10080 + 10080) % 10080
		day := minute / 1440
		minute %= 1440
		v = v && d.Days&(1<<day) != 0 && ((d.Delay <= d.Limit && minute >= d.Delay && minute < d.Limit) || (d.Delay > d.Limit && (minute >= d.Delay || minute < d.Limit)))
	case c == 1011:
		d.count(d.on(1), false, d.on(3), d.on(2), 0)
		v = d.pair(0, 4) && d.threshold()
	case c == 1013:
		v = d.timer(v, 4)
	case c == 1101 || c == 1102 || c == 1111:
		if c == 1101 {
			v = v && d.v(2) == plus
		}
		if c == 1102 {
			v = v && d.v(2) >= 1 && d.v(2) <= 3
		}
		if v {
			d.bridge(2, 3)
		}
	case c == 1103 || c == 1104:
		v = d.pair(6, 7)
		back := c == 1104 && d.pair(8, 7)
		if back && !v {
			d.bridge(0, 4)
			d.bridge(1, 3)
			d.bridge(2, 5)
		} else if v && !back {
			d.through(3)
		}
		v = v != back
	case c >= 1105 && c <= 1108:
		v = d.phase(0) != 0 && (c <= 1106 || d.phase(0) > 0) && (c%2 == 0 || d.v(3) == neutral)
	case c == 1109 || c == 1110:
		v = d.On || d.link() || d.Value > d.Limit
		if !v {
			if c == 1109 {
				d.through(2)
			} else {
				d.through(4)
			}
		}
	case c == 1112:
		if v {
			d.bridge(3, 4)
		} else {
			d.bridge(3, 2)
		}
	}
	d.m.Active = v
	d.publish(d.Ref, v)
}
