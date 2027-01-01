package sim

func (d *device) travel(dir int) {
	speed := d.Value
	if dir < 0 {
		speed = d.Limit
	}
	if speed <= 0 {
		speed = 50
	}
	d.m.Position = min(1000, max(0, d.old.Position+dir*d.Delta*min(speed, 100)/100))
	d.publish(d.Ref+".0", d.m.Position == 0)
	d.publish(d.Ref+".1", d.m.Position == 1000)
}
func (d *device) motion() {
	forward := d.on(0) || d.On || d.read(d.Ref+"+") || d.link()
	back := d.on(1) || d.read(d.Ref+"-")
	dir := 0
	if forward && !back {
		dir = 1
	} else if back && !forward {
		dir = -1
	} else if !back && !forward {
		if d.Mode == "memory" {
			dir = d.old.Direction
		} else if d.Mode == "spring" && d.Code < 1609 {
			dir = -1
		}
	}
	if d.Code == 1609 && dir < 0 {
		dir = 0
	}
	d.m.Direction = dir
	if d.Code >= 1609 {
		d.m.Active = dir != 0
		speed := d.Value
		if dir < 0 {
			speed = d.Limit
		}
		d.m.Rate = min(100, max(0, speed))
		d.m.Position = (1000 + d.old.Position + dir*d.Delta*d.m.Rate/100) % 1000
	} else {
		d.travel(dir)
		d.m.Active = d.m.Position > 0
	}
	d.bit(2, d.m.Position == 0)
	d.bit(3, d.m.Position == 1000)
	d.publish(d.Ref, d.m.Active)
}
func (d *device) panel() {
	c := d.Code % 100
	v := d.On || d.link()
	switch c {
	case 1, 2:
		d.Code = 500 + c
		d.motor(d.phase(0))
		return
	case 3, 4:
		d.protection()
		return
	case 5, 6:
		v = v || d.old.Fault || d.last.States[d.ID].Fault
		for i := 0; i < 6; i++ {
			v = v || d.v(i) == 99
		}
		d.m.Fault = v
		if !v {
			d.through(3)
			d.bridge(8, 9)
		} else {
			d.bridge(6, 7)
		}
		d.publish(d.Ref, v)
	case 7, 8:
		if v {
			d.through(4)
		}
	case 9:
		v = v || d.pair(0, 1)
		if v {
			d.bridge(2, 3)
			d.bridge(4, 5)
			d.bridge(6, 7)
			d.bridge(8, 9)
		} else {
			d.bridge(10, 11)
		}
		d.publish(d.Ref, v)
	case 10:
		v = v || d.read(d.Ref)
		if v {
			d.bridge(0, 1)
		} else {
			d.bridge(2, 3)
		}
	case 11, 12:
		v = d.timer(v || d.read(d.Ref), c-10)
		d.contact(0, v)
	case 13, 14, 15:
		v = v || d.pair(0, 1)
		if c == 14 {
			v = d.timer(v, 1)
		}
		if v {
			d.bridge(2, 4)
		} else {
			d.bridge(2, 3)
		}
		d.publish(d.Ref, v)
	case 16:
		d.contact(2, v)
		d.publish(d.Ref, v)
	case 17:
		v = d.pair(0, 1)
	case 18:
		v = d.on(0) && d.v(1) < 0 && d.v(1) != earth
	case 19:
		for i := range 4 {
			down := d.Value&(1<<i) != 0
			if down != (i == 2) {
				d.bridge(2*i, 2*i+1)
			}
		}
		v = d.Value != 0
	case 20:
		d.bridge(0, 1)
		v = d.on(0)
	default:
		v = d.read(d.Ref)
	}
	d.m.Active = v
}
