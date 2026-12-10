package doc

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var anchorRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

var filterKeyRe = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

var printSizeRe = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?(in|mm|cm) [0-9]+(\.[0-9]+)?(in|mm|cm)$`)

// Spec is the page data. A session writes only this JSON; the look is fixed in the binary.
type Spec struct {
	V       int    `json:"v"`
	Title   string `json:"title"`
	Eyebrow string `json:"eyebrow"`
	Heading string `json:"heading"`
	Lede    string `json:"lede"`
	Tiles   []Tile `json:"tiles"`
	// Stats is one compact row of facts under the heading ("8 meetings · 16 overdue · 73 / 55 Mostly cloudy"); a stat with an Href is a link.
	Stats    []Stat    `json:"stats"`
	Sections []Section `json:"sections"`
	Foot     string    `json:"foot"`
	// Generated marks a spec a job builds from live data (the morning page, the decision log). Its list items come from
	// rows nobody edits before the render, so the density rule warns on stderr instead of failing the page: a 34-word
	// line must not cost the user the whole morning page (2026-12-07: it did, and the print went out without it).
	Generated bool `json:"generated,omitempty"`
	// Dense puts the meat on the first screen: a half-size heading, and Expand all on the first section's own line.
	Dense bool `json:"dense,omitempty"`
	// PrintSize sets the printed page size, e.g. "8.5in 14.8in" (width height). Empty means US Letter.
	// Use it for a tall figure that must stay on one page when printed to PDF.
	PrintSize string `json:"print_size"`
	// Brand is "" or "776" for work pages (the 776 mark) and "family" for personal records: your own seal
	// in the header and the navy and gold accents. The seal image is read at render time (see familyMarkSource) and is never
	// committed.
	Brand string `json:"brand,omitempty"`
	// Theme is the look by its plan name (phase 2 of the one-renderer plan): "776" (the work look) or "house" (the family look,
	// the same as brand "family"). ParseSpec folds it into Brand, so the renderer has one switch.
	Theme string `json:"theme,omitempty"`
}

// Detail is popover text: one string or a list of paragraphs.
// Stat is one fact in the stats row.
type Stat struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Href  string `json:"href"`
	Hot   bool   `json:"hot"`
	Icon  string `json:"icon"`
	// Spark: a mini line of values (the day's hourly temperatures) drawn after the label; SparkNow is the index of now (-1 none).
	Spark    []int `json:"spark,omitempty"`
	SparkNow int   `json:"spark_now,omitempty"`
	// SparkMarks names points under the line, one entry per value ("" = no mark): "6a", "12p".
	SparkMarks []string `json:"spark_marks,omitempty"`
}

type Detail []string

func (d *Detail) UnmarshalJSON(b []byte) error {
	var one string
	if err := json.Unmarshal(b, &one); err == nil {
		*d = Detail{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return fmt.Errorf("detail must be a string or a list of strings")
	}
	*d = many
	return nil
}

type Tile struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Hot   bool   `json:"hot"`
	// Icon names one embedded weather icon (assets/weather) drawn by the tile value.
	Icon   string `json:"icon"`
	Detail Detail `json:"detail"`
}

type Decision struct {
	// N is the number shown on the row; 0 = its place in the section. Lets split sections keep one running count.
	N       int      `json:"n"`
	Title   string   `json:"title"`
	Sub     string   `json:"sub"`
	Pick    string   `json:"pick"`
	State   string   `json:"state"`
	Why     []string `json:"why"`
	Example []string `json:"example"`
	Risk    string   `json:"risk"`
	Proof   []string `json:"proof"`
	Open    bool     `json:"open"`
	// Tags are filter labels (one pill on the row); a section with filter_by "tags" turns them into chips.
	Tags []string `json:"tags"`
	// Facet is a second, independent filter value (one per row); a section with facet_tags turns the values into a
	// second chip group that combines with the tag chips.
	Facet string `json:"facet"`
	// PillDetail is the popover on the right-hand pill.
	PillDetail Detail `json:"pill_detail"`
	// Ask makes the item answerable: one link per option opens that ask in the Cortana app (see README, "Decision buttons").
	Ask *Ask `json:"ask"`
}

// Ask names the Cortana domain-session ask a decision answers: the session pin, the order id and the option texts.
type Ask struct {
	Name    string   `json:"name"`
	ID      string   `json:"id"`
	Options []string `json:"options"`
	// Choices is the choice number each option posts, one per option (optional; default 1, 2, 3 ...). It lets the pick
	// be the first button without renumbering the ask.
	Choices []int `json:"choices,omitempty"`
}

type Reply struct {
	Text string `json:"text"`
}

type Table struct {
	Columns    []string   `json:"columns"`
	Rows       [][]string `json:"rows"`
	RowDetails []Detail   `json:"row_details"`
}

type AccItem struct {
	Title string   `json:"title"`
	Sub   string   `json:"sub"`
	Pill  string   `json:"pill"`
	Body  []string `json:"body_md"`
	Table *Table   `json:"table"`
	Open  bool     `json:"open"`
	// PillDetail is the popover on the pill.
	PillDetail Detail `json:"pill_detail"`
}

type Card struct {
	Title string   `json:"title"`
	Body  []string `json:"body_md"`
}

// Shot is one shipped feature on a "shots" section: what it looked like before, after, and a clip of it
// in use. Paths are relative to the page (served next to it) or absolute URLs. Any of the three may be empty;
// Missing says why (e.g. "backend only: the 409 message is the after").
// Hour is one cell of the hours strip: a time, a weather icon, a temperature and an optional rain chance.
// Hot draws the cell in the accent colour (a rain hour).
type Hour struct {
	Label string `json:"label"`
	Icon  string `json:"icon"`
	// Spark: a mini line of values (the day's hourly temperatures) drawn after the label; SparkNow is the index of now (-1 none).
	Spark    []int  `json:"spark,omitempty"`
	SparkNow int    `json:"spark_now,omitempty"`
	Temp     string `json:"temp"`
	Rain     string `json:"rain"`
	Hot      bool   `json:"hot"`
}

type Shot struct {
	Title   string   `json:"title"`
	Sub     string   `json:"sub"`
	When    string   `json:"when"`
	Before  string   `json:"before"`
	After   string   `json:"after"`
	Clip    string   `json:"clip"`
	Body    []string `json:"body_md"`
	Missing string   `json:"missing"`
}

// ReceiptRow is one dotted-leader line of a receipt section. Sum marks the total line (a rule above, larger type).
type ReceiptRow struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Note  string `json:"note"`
	Sum   bool   `json:"sum"`
}

type Shade struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label"`
}

type Event struct {
	Lane  string `json:"lane"`
	At    string `json:"at"`
	Label string `json:"label"`
	Tone  string `json:"tone"`
	// Detail shows when you hover or tap the dot or its label.
	Detail Detail `json:"detail"`
}

// Section holds the fields of every kind; Check enforces which ones the kind may use.
// "items" has a different shape per kind, so UnmarshalJSON decodes it by kind.
type Section struct {
	Heading string
	Note    string
	Kind    string
	// FilterBy "tags" adds filter chips over a decisions section. FilterKey names the URL hash key (default "tag").
	FilterBy, FilterKey string
	// FilterTags fixes the chip order (and shows a chip with 0 rows); tags not listed follow in order of first use.
	FilterTags []string
	// FacetTags are the chips of the second group, in order (a row whose facet is not listed shows under All only).
	// FacetKey names its URL hash key (default "facet"). Needs filter_by "tags".
	FacetTags []string
	FacetKey  string
	// Anchor is the section id (a link target such as "#overdue"); empty = none.
	Anchor string
	// Line and Now belong to the wxstrip kind: the words above the strip and the hour label of now.
	Line, Now string
	// Fold (wxstrip) shows the words alone; the strip opens under them.
	Fold bool

	Decisions []Decision
	Reply     *Reply
	Accordion []AccItem
	Cards     []Card
	Hours     []Hour
	Receipt   []ReceiptRow
	Shots     []Shot
	// Figure kind: one image (Src, relative to the page or https), its alt text and an optional caption.
	Src, Alt, Caption string
	List              []string
	Columns           []string
	Rows              [][]string
	RowDetails        []Detail
	Lanes             []string
	Start             string
	End               string
	Shade             []Shade
	Events            []Event
	// Lines is the notes kind's count of ruled lines; nil means the default (8).
	Lines *int
}

func strict(raw json.RawMessage, v any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

func (s *Section) UnmarshalJSON(b []byte) error {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	str := func(k string) (v string, err error) {
		if r, ok := m[k]; ok {
			err = json.Unmarshal(r, &v)
		}
		return
	}
	var err error
	if s.Heading, err = str("heading"); err != nil {
		return fmt.Errorf("heading: %w", err)
	}
	if s.Note, err = str("note"); err != nil {
		return fmt.Errorf("note: %w", err)
	}
	if s.Anchor, err = str("anchor"); err != nil {
		return fmt.Errorf("anchor: %w", err)
	}
	if s.Kind, err = str("kind"); err != nil {
		return fmt.Errorf("kind: %w", err)
	}
	// Which keys each kind accepts, so a typo ("itmes") is an error, not silent loss.
	allowed := map[string][]string{
		"decisions": {"items", "reply", "filter_by", "filter_key", "filter_tags", "facet_tags", "facet_key"},
		"accordion": {"items"},
		"table":     {"columns", "rows", "row_details"},
		"list":      {"items"},
		"timeline":  {"lanes", "start", "end", "shade", "events"},
		"cards":     {"items"},
		"shots":     {"items"},
		"notes":     {"lines"},
		"figure":    {"src", "alt", "caption"},
		"hours":     {"items"},
		"wxstrip":   {"items", "line", "now", "fold"},
		"receipt":   {"items"},
	}
	ok, known := allowed[s.Kind]
	if !known {
		return nil // Check reports the unknown kind with a clear message
	}
	for k := range m {
		if k == "heading" || k == "note" || k == "kind" || k == "anchor" {
			continue
		}
		found := false
		for _, a := range ok {
			if a == k {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("key %q is not valid for kind %q (allowed: %s)", k, s.Kind, strings.Join(ok, ", "))
		}
	}
	dec := func(k string, v any) error {
		if r, has := m[k]; has {
			if err := strict(r, v); err != nil {
				return fmt.Errorf("%s: %w", k, err)
			}
		}
		return nil
	}
	if s.Kind == "decisions" {
		if s.FilterBy, err = str("filter_by"); err != nil {
			return fmt.Errorf("filter_by: %w", err)
		}
		if s.FilterKey, err = str("filter_key"); err != nil {
			return fmt.Errorf("filter_key: %w", err)
		}
		if err = dec("filter_tags", &s.FilterTags); err != nil {
			return err
		}
		if s.FacetKey, err = str("facet_key"); err != nil {
			return fmt.Errorf("facet_key: %w", err)
		}
		if err = dec("facet_tags", &s.FacetTags); err != nil {
			return err
		}
	}
	switch s.Kind {
	case "decisions":
		if err = dec("items", &s.Decisions); err != nil {
			return err
		}
		return dec("reply", &s.Reply)
	case "accordion":
		return dec("items", &s.Accordion)
	case "cards":
		return dec("items", &s.Cards)
	case "hours":
		return dec("items", &s.Hours)
	case "wxstrip":
		if err = dec("fold", &s.Fold); err != nil {
			return err
		}
		for _, p := range []struct {
			k string
			v *string
		}{{"line", &s.Line}, {"now", &s.Now}} {
			if err = dec(p.k, p.v); err != nil {
				return err
			}
		}
		return dec("items", &s.Hours)
	case "receipt":
		return dec("items", &s.Receipt)
	case "shots":
		return dec("items", &s.Shots)
	case "notes":
		return dec("lines", &s.Lines)
	case "figure":
		for _, p := range []struct {
			k string
			v *string
		}{{"src", &s.Src}, {"alt", &s.Alt}, {"caption", &s.Caption}} {
			if err = dec(p.k, p.v); err != nil {
				return err
			}
		}
		return nil
	case "list":
		return dec("items", &s.List)
	case "table":
		if err = dec("columns", &s.Columns); err != nil {
			return err
		}
		if err = dec("rows", &s.Rows); err != nil {
			return err
		}
		return dec("row_details", &s.RowDetails)
	case "timeline":
		for _, p := range []struct {
			k string
			v any
		}{{"lanes", &s.Lanes}, {"start", &s.Start}, {"end", &s.End}, {"shade", &s.Shade}, {"events", &s.Events}} {
			if err = dec(p.k, p.v); err != nil {
				return err
			}
		}
	}
	return nil
}

// ParseSpec decodes strictly: unknown top-level keys are errors.
func ParseSpec(b []byte) (*Spec, error) {
	var s Spec
	if err := strict(b, &s); err != nil {
		return nil, err
	}
	switch s.Theme {
	case "":
	case "776":
		s.Brand = ""
	case "house":
		s.Brand = "family"
	default:
		return nil, fmt.Errorf("theme must be \"776\" or \"house\" (got %q)", s.Theme)
	}
	return &s, nil
}

// Check returns every problem found, each prefixed with its path in the spec.
func (s *Spec) Check() []string {
	var errs []string
	add := func(path, msg string, a ...any) { errs = append(errs, path+": "+fmt.Sprintf(msg, a...)) }

	if s.V != 1 {
		add("v", `must be 1 (got %d)`, s.V)
	}
	t := strings.TrimSpace(s.Title)
	switch w := len(strings.Fields(t)); {
	case t == "":
		add("title", "is empty")
	case w > 4:
		add("title", "has %d words; the page title is 2-4 words (put the sentence in heading)", w)
	}
	if strings.TrimSpace(s.Heading) == "" {
		add("heading", "is empty")
	}
	errs = append(errs, specSmells(s)...)
	for i, st := range s.Stats {
		if strings.TrimSpace(st.Value) == "" || strings.TrimSpace(st.Label) == "" {
			add(fmt.Sprintf("stats[%d]", i), "needs value and label")
		}
		if st.Href != "" && !strings.HasPrefix(st.Href, "#") && !strings.HasPrefix(st.Href, "https://") {
			add(fmt.Sprintf("stats[%d].href", i), "must start with # or https://")
		}
		if _, ok := weatherIcon(st.Icon); st.Icon != "" && !ok {
			add(fmt.Sprintf("stats[%d].icon", i), "%q is not a weather icon", st.Icon)
		}
	}
	for i, t := range s.Tiles {
		if strings.TrimSpace(t.Value) == "" || strings.TrimSpace(t.Label) == "" {
			add(fmt.Sprintf("tiles[%d]", i), "needs value and label")
		}
	}
	if s.PrintSize != "" && !printSizeRe.MatchString(s.PrintSize) {
		add("print_size", `%q is not "<width> <height>" in in, mm or cm (e.g. "8.5in 14.8in")`, s.PrintSize)
	}
	if len(s.Sections) == 0 {
		add("sections", "is empty")
	}
	for i, t := range s.Tiles {
		if _, ok := weatherIcon(t.Icon); t.Icon != "" && !ok {
			add(fmt.Sprintf("tiles[%d].icon", i), "%q is not a weather icon", t.Icon)
		}
	}
	for i, sec := range s.Sections {
		p := fmt.Sprintf("sections[%d]", i)
		if strings.TrimSpace(sec.Heading) == "" {
			add(p+".heading", "is empty")
		}
		if sec.Anchor != "" && !anchorRe.MatchString(sec.Anchor) {
			add(p+".anchor", "%q must be lowercase letters, digits and hyphens", sec.Anchor)
		}
		switch sec.Kind {
		case "decisions":
			errs = append(errs, checkDecisions(p, sec)...)
		case "accordion":
			if len(sec.Accordion) == 0 {
				add(p+".items", "is empty")
			}
			for j, it := range sec.Accordion {
				q := fmt.Sprintf("%s.items[%d]", p, j)
				if strings.TrimSpace(it.Title) == "" {
					add(q+".title", "is empty")
				}
				if it.Table != nil {
					checkTable(q+".table", it.Table.Columns, it.Table.Rows, it.Table.RowDetails, add)
				}
			}
		case "table":
			checkTable(p, sec.Columns, sec.Rows, sec.RowDetails, add)
		case "list":
			if len(sec.List) == 0 {
				add(p+".items", "is empty")
			}
		case "cards":
			if len(sec.Cards) == 0 {
				add(p+".items", "is empty")
			}
			for j, c := range sec.Cards {
				if strings.TrimSpace(c.Title) == "" {
					add(fmt.Sprintf("%s.items[%d].title", p, j), "is empty")
				}
			}
		case "shots":
			if len(sec.Shots) == 0 {
				add(p+".items", "is empty")
			}
			for j, sh := range sec.Shots {
				q := fmt.Sprintf("%s.items[%d]", p, j)
				if strings.TrimSpace(sh.Title) == "" {
					add(q+".title", "is empty")
				}
				if sh.Before == "" && sh.After == "" && sh.Clip == "" && strings.TrimSpace(sh.Missing) == "" {
					add(q+".missing", "say why there is no before, after or clip")
				}
			}
		case "figure":
			if strings.TrimSpace(sec.Src) == "" {
				add(p+".src", "is empty")
			}
			if strings.TrimSpace(sec.Alt) == "" {
				add(p+".alt", "is empty; describe the image")
			}
		case "wxstrip":
			if len(sec.Hours) < 2 {
				add(p+".items", "needs at least 2 hours")
			}
			for j, h := range sec.Hours {
				q := fmt.Sprintf("%s.items[%d]", p, j)
				if _, ok := hourOf(h.Label); !ok {
					add(q+".label", "%q is not an hour like 6:00 AM or 12:00 PM", h.Label)
				}
				if _, ok := tempOf(h.Temp); !ok {
					add(q+".temp", "%q is not a temperature like 68°", h.Temp)
				}
				if _, ok := weatherIcon(h.Icon); !ok {
					add(q+".icon", "%q is not a weather icon", h.Icon)
				}
			}
		case "hours":
			errs = append(errs, checkHours(p, sec)...)
		case "receipt":
			if len(sec.Receipt) == 0 {
				add(p+".items", "is empty")
			}
			for j, r := range sec.Receipt {
				if strings.TrimSpace(r.Label) == "" {
					add(fmt.Sprintf("%s.items[%d].label", p, j), "is empty")
				}
			}
		case "notes":
			if sec.Lines != nil && (*sec.Lines < 1 || *sec.Lines > 40) {
				add(p+".lines", "%d is out of range; use 1 to 40 (default 8)", *sec.Lines)
			}
		case "timeline":
			errs = append(errs, checkTimeline(p, sec)...)
		case "":
			add(p+".kind", "is missing (decisions, accordion, table, list, timeline, cards, notes)")
		default:
			add(p+".kind", `unknown kind %q (decisions, accordion, table, list, timeline, cards, shots, figure, hours, wxstrip, receipt, notes)`, sec.Kind)
		}
	}
	errs = append(errs, s.checkEvidence()...)
	if s.Brand != "" && s.Brand != "776" && s.Brand != "family" {
		errs = append(errs, `brand must be "", "776" or "family"`)
	}
	return append(errs, s.checkMarkup()...)
}

// checkMarkup validates [[text|context]] in every field that renders inline markup.
func (s *Spec) checkMarkup() []string {
	var errs []string
	mk := func(path, v string) {
		if m := markupProblem(v); m != "" {
			errs = append(errs, path+": "+m)
		}
	}
	list := func(path string, vs []string) {
		for i, v := range vs {
			mk(fmt.Sprintf("%s[%d]", path, i), v)
		}
	}
	detail := func(path string, d Detail) { list(path, d) }
	table := func(p string, rows [][]string, rd []Detail) {
		for r, row := range rows {
			for c, cell := range row {
				mk(fmt.Sprintf("%s.rows[%d][%d]", p, r, c), cell)
			}
		}
		for r, d := range rd {
			detail(fmt.Sprintf("%s.row_details[%d]", p, r), d)
		}
	}
	mk("lede", s.Lede)
	mk("foot", s.Foot)
	for i, t := range s.Tiles {
		detail(fmt.Sprintf("tiles[%d].detail", i), t.Detail)
	}
	for i, sec := range s.Sections {
		p := fmt.Sprintf("sections[%d]", i)
		mk(p+".note", sec.Note)
		for j, d := range sec.Decisions {
			q := fmt.Sprintf("%s.items[%d]", p, j)
			mk(q+".sub", d.Sub)
			mk(q+".pick", d.Pick)
			mk(q+".risk", d.Risk)
			list(q+".why", d.Why)
			list(q+".example", d.Example)
			list(q+".proof", d.Proof)
			detail(q+".pill_detail", d.PillDetail)
		}
		for j, it := range sec.Accordion {
			q := fmt.Sprintf("%s.items[%d]", p, j)
			mk(q+".sub", it.Sub)
			mk(q+".pill", it.Pill)
			list(q+".body_md", it.Body)
			detail(q+".pill_detail", it.PillDetail)
			if it.Table != nil {
				table(q+".table", it.Table.Rows, it.Table.RowDetails)
			}
		}
		for j, c := range sec.Cards {
			list(fmt.Sprintf("%s.items[%d].body_md", p, j), c.Body)
		}
		for j, sh := range sec.Shots {
			list(fmt.Sprintf("%s.items[%d].body_md", p, j), sh.Body)
		}
		list(p+".items", sec.List)
		table(p, sec.Rows, sec.RowDetails)
		for j, e := range sec.Events {
			detail(fmt.Sprintf("%s.events[%d].detail", p, j), e.Detail)
		}
	}
	return errs
}

func checkTable(p string, cols []string, rows [][]string, details []Detail, add func(string, string, ...any)) {
	if len(cols) == 0 {
		add(p+".columns", "is empty")
	}
	if len(details) > 0 && len(details) != len(rows) {
		add(p+".row_details", "has %d entries but there are %d rows (one per row, \"\" for none)", len(details), len(rows))
	}
	for r, row := range rows {
		if len(row) != len(cols) {
			add(fmt.Sprintf("%s.rows[%d]", p, r), "has %d cells but there are %d columns", len(row), len(cols))
		}
	}
}

// checkDecisions is the check of a decisions section, from a spec or a :::decisions block.
func checkDecisions(p string, sec Section) []string {
	var errs []string
	add := func(path, msg string, a ...any) { errs = append(errs, path+": "+fmt.Sprintf(msg, a...)) }
	if len(sec.Decisions) == 0 {
		add(p+".items", "is empty")
	}
	if sec.FilterBy != "" && sec.FilterBy != "tags" {
		add(p+".filter_by", `%q is not "tags"`, sec.FilterBy)
	}
	if sec.FilterKey != "" && !filterKeyRe.MatchString(sec.FilterKey) {
		add(p+".filter_key", "must be lowercase letters, digits, - or _")
	}
	if sec.FacetKey != "" && !filterKeyRe.MatchString(sec.FacetKey) {
		add(p+".facet_key", "must be lowercase letters, digits, - or _")
	}
	if len(sec.FacetTags) > 0 && sec.FilterBy != "tags" {
		add(p+".facet_tags", `needs "filter_by": "tags"`)
	}
	if sec.FacetKey != "" && len(sec.FacetTags) == 0 {
		add(p+".facet_key", "needs facet_tags")
	}
	if k := cmp.Or(sec.FacetKey, "facet"); len(sec.FacetTags) > 0 && k == cmp.Or(sec.FilterKey, "tag") {
		add(p+".facet_key", "must differ from filter_key")
	}
	for j, d := range sec.Decisions {
		q := fmt.Sprintf("%s.items[%d]", p, j)
		if strings.TrimSpace(d.Title) == "" {
			add(q+".title", "is empty")
		}
		if strings.TrimSpace(d.Pick) == "" {
			add(q+".pick", "is empty; every decision needs your pick")
		}
		switch d.State {
		case "", "open", "done", "hold":
		default:
			add(q+".state", `%q is not one of open, done, hold`, d.State)
		}
		if a := d.Ask; a != nil {
			if strings.TrimSpace(a.Name) == "" {
				add(q+".ask.name", "is empty")
			}
			if strings.TrimSpace(a.ID) == "" {
				add(q+".ask.id", "is empty")
			}
			if len(a.Options) < 1 || len(a.Options) > 20 {
				add(q+".ask.options", "needs 1 to 20 options, has %d", len(a.Options))
			}
			if len(a.Choices) > 0 {
				seen := map[int]bool{}
				for _, c := range a.Choices {
					if c < 1 || c > 20 || seen[c] {
						add(q+".ask.choices", "needs distinct numbers 1 to 20, got %v", a.Choices)
						break
					}
					seen[c] = true
				}
				if len(a.Choices) != len(a.Options) {
					add(q+".ask.choices", "has %d numbers for %d options", len(a.Choices), len(a.Options))
				}
			}
			for k, o := range a.Options {
				if strings.TrimSpace(o) == "" {
					add(fmt.Sprintf("%s.ask.options[%d]", q, k), "is empty")
				}
			}
		}
	}
	if sec.Reply != nil && strings.TrimSpace(sec.Reply.Text) == "" {
		add(p+".reply.text", "is empty")
	}
	return errs
}

// checkHours is the check of an hours section, from a spec or an :::hours block.
func checkHours(p string, sec Section) []string {
	var errs []string
	add := func(path, msg string, a ...any) { errs = append(errs, path+": "+fmt.Sprintf(msg, a...)) }
	if len(sec.Hours) == 0 {
		add(p+".items", "is empty")
	}
	for j, h := range sec.Hours {
		q := fmt.Sprintf("%s.items[%d]", p, j)
		if strings.TrimSpace(h.Label) == "" {
			add(q+".label", "is empty")
		}
		if _, ok := weatherIcon(h.Icon); !ok {
			add(q+".icon", "%q is not a weather icon", h.Icon)
		}
	}
	return errs
}

func checkTimeline(p string, s Section) []string {
	var errs []string
	add := func(path, msg string, a ...any) { errs = append(errs, path+": "+fmt.Sprintf(msg, a...)) }
	if len(s.Lanes) == 0 {
		add(p+".lanes", "is empty")
	}
	st, ok1 := minutes(s.Start)
	en, ok2 := minutes(s.End)
	if !ok1 {
		add(p+".start", `%q is not HH:MM`, s.Start)
	}
	if !ok2 {
		add(p+".end", `%q is not HH:MM`, s.End)
	}
	if ok1 && ok2 && en <= st {
		add(p+".end", "must be after start")
	}
	for i, sh := range s.Shade {
		a, oa := minutes(sh.From)
		b, ob := minutes(sh.To)
		if !oa || !ob || b <= a {
			add(fmt.Sprintf("%s.shade[%d]", p, i), "needs from < to, both HH:MM")
		}
	}
	lanes := map[string]bool{}
	for _, l := range s.Lanes {
		lanes[l] = true
	}
	for i, e := range s.Events {
		q := fmt.Sprintf("%s.events[%d]", p, i)
		if !lanes[e.Lane] {
			add(q+".lane", `%q is not in lanes`, e.Lane)
		}
		m, ok := minutes(e.At)
		if !ok {
			add(q+".at", `%q is not HH:MM`, e.At)
		} else if ok1 && ok2 && (m < st || m > en) {
			add(q+".at", `%s is outside %s-%s`, e.At, s.Start, s.End)
		}
		if strings.TrimSpace(e.Label) == "" {
			add(q+".label", "is empty")
		}
		switch e.Tone {
		case "you", "live", "waiting":
		default:
			add(q+".tone", `%q is not one of you, live, waiting`, e.Tone)
		}
	}
	return errs
}
