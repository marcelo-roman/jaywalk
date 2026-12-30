package menu

type Item struct {
	Label   string
	Do      func()
	Items   []Item
	Main    bool
	Checked bool
	Off     bool
}

var Line = Item{}

func (i Item) line() bool { return i.Label == "" }

func Tidy(items []Item) []Item {
	var out []Item
	for _, item := range items {
		if item.line() && (len(out) == 0 || out[len(out)-1].line()) {
			continue
		}
		out = append(out, item)
	}
	if n := len(out); n > 0 && out[n-1].line() {
		out = out[:n-1]
	}
	return out
}
