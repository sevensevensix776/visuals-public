package doc

import "testing"

// A doc with a data block is wide unless its front matter says otherwise; a :::chart shown inside a code fence does not count.
func TestMdWideDefault(t *testing.T) {
	chart := ":::chart line\nsrc=a.csv\n:::\n"
	cases := []struct {
		name string
		vals map[string]string
		body string
		want bool
	}{
		{"chart, no layout", nil, chart, true},
		{"chart, layout reading", map[string]string{"layout": "reading"}, chart, false},
		{"no data block", nil, "# Title\n\ntext\n", false},
		{"chart only inside a code fence", nil, "```\n" + chart + "```\n", false},
		{"layout wide, no data block", map[string]string{"layout": "wide"}, "text\n", true},
	}
	for _, c := range cases {
		if got := mdWide(c.vals, c.body); got != c.want {
			t.Errorf("%s: mdWide = %v, want %v", c.name, got, c.want)
		}
	}
}
