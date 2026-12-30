package gui

import "math"

type value struct {
	at   float64
	seen bool
}

type motion struct {
	values map[string]*value
	clock  float64
	step   float64
	still  bool
	moving bool
	loops  bool
}

const (
	longestStep = 0.05
	usualStep   = 1.0 / 60

	quick = 22.0
	calm  = 13.0
	slow  = 5.0
)

func (m *motion) begin(now float64) {
	if m.values == nil {
		m.values = map[string]*value{}
	}
	m.step = now - m.clock
	if m.step <= 0 || m.step > longestStep {
		m.step = usualStep
	}
	m.clock, m.moving, m.loops = now, false, false
}

func (m *motion) end() {
	for id, v := range m.values {
		if !v.seen {
			delete(m.values, id)
		}
		v.seen = false
	}
}

func (m *motion) glide(id string, start, target, speed, near float64) float64 {
	v := m.values[id]
	if v == nil {
		if m.values == nil {
			m.values = map[string]*value{}
		}
		v = &value{at: start}
		m.values[id] = v
	}
	v.seen = true
	if m.still || math.Abs(target-v.at) <= near {
		v.at = target
		return target
	}
	v.at += (target - v.at) * (1 - math.Exp(-speed*m.step))
	m.moving = true
	return v.at
}

func (m *motion) fade(id string, on bool, speed float64) float64 {
	target := 0.0
	if on {
		target = 1
	}
	return m.glide(id, target, target, speed, 0.004)
}

func (m *motion) slide(id string, target, speed float64) float64 {
	return m.glide(id, target, target, speed, 0.3)
}

func (m *motion) appear(id string, speed float64) float64 { return m.glide(id, 0, 1, speed, 0.004) }

func (m *motion) put(id string, at float64) {
	if v := m.values[id]; v != nil {
		v.at = at
	}
}

func (m *motion) loop(seconds float64) float64 {
	if m.still {
		return 0
	}
	m.loops = true
	return math.Mod(m.clock, seconds) / seconds
}

func smooth(t float64) float64 {
	t = min(max(t, 0), 1)
	return t * t * (3 - 2*t)
}

func between(t, from, to float64) float64 { return smooth((t - from) / (to - from)) }
