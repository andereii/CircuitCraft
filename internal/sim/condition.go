package sim

import "strings"

// Bounded Boolean grammar for GRAFCET receptivities. No host evaluation.
type condition struct {
	d    *device
	expr string
	bad  bool
}

func (c *condition) take(part string) bool {
	c.expr = strings.TrimSpace(c.expr)
	if !strings.HasPrefix(c.expr, part) {
		return false
	}
	c.expr = c.expr[len(part):]
	return true
}
func (c *condition) factor() bool {
	if c.take("_") || c.take("!") {
		return !c.factor()
	}
	if c.take("(") {
		v := c.sum()
		if !c.take(")") {
			c.bad = true
		}
		return v
	}
	pos, neg := c.take("FP("), false
	if !pos {
		neg = c.take("FN(")
	}
	n := strings.IndexAny(c.expr, " *+()")
	if n < 0 {
		n = len(c.expr)
	}
	if n == 0 {
		c.bad = true
		return false
	}
	key := c.expr[:n]
	c.expr = c.expr[n:]
	now := c.d.read(key) || key == "1"
	if pos || neg {
		if !c.take(")") {
			c.bad = true
		}
		before := c.d.Previous.Outputs[key] || c.d.Previous.Inputs[key]
		if pos {
			return now && !before
		}
		return before && !now
	}
	return now
}
func (c *condition) product() bool {
	v := c.factor()
	for c.take("*") {
		v = c.factor() && v
	}
	return v
}
func (c *condition) sum() bool {
	v := c.product()
	for c.take("+") {
		v = c.product() || v
	}
	return v
}
func (d *device) condition() bool {
	if d.Link == "" {
		return false
	}
	if len(d.Link) > 256 {
		d.next.Error = "condition"
		return false
	}
	c := condition{d: d, expr: d.Link}
	v := c.sum()
	if c.bad || strings.TrimSpace(c.expr) != "" {
		d.next.Error = "condition"
		return false
	}
	return v
}
