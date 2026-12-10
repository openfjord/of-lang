// SPDX-License-Identifier: Apache-2.0

package uimap

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

// Stylesheet is a parsed stylesheet, with the line of each part, so a
// problem can name it.
type Stylesheet struct {
	Name        string
	File        string
	Title       string
	Description string
	HasShow     bool
	Show        []Selector
	Hide        []Selector
	Order       []Ordered
	Groups      []Group
	Style       []StyleRule
	Anchors     []AnchorRule
	CSS         string
	// parsed are the problems found while reading the file.
	parsed []Problem
}

// Selector chooses definitions: each condition that is set must hold.
type Selector struct {
	Line      int
	Kind      string
	Link      string
	ValueType string
	Action    string
	Actor     string
	Extends   string
	Tag       string
	File      string
	Package   string
	Future    *bool
	Pending   *bool
}

// Ordered is one file in order.
type Ordered struct {
	Line int
	File string
}

// Group is a band that a stylesheet adds.
type Group struct {
	Line   int
	Title  string
	Select []Selector
}

// StyleRule gives properties to what its selector chooses.
type StyleRule struct {
	Line      int
	Select    Selector
	Color     string
	Emphasis  string
	Collapsed *bool
}

// AnchorRule pins one box.
type AnchorRule struct {
	Line   int
	Box    string
	Anchor Anchor
}

// Anchor is where a box goes: a position in its band, or next to a box.
// Its JSON is the contract's Anchor.
type Anchor struct {
	X       *float64 `json:"x,omitempty"`
	Y       *float64 `json:"y,omitempty"`
	RightOf string   `json:"rightOf,omitempty"`
	LeftOf  string   `json:"leftOf,omitempty"`
	Above   string   `json:"above,omitempty"`
	Below   string   `json:"below,omitempty"`
	Gap     *float64 `json:"gap,omitempty"`
}

// target returns the box that an anchor is next to, or "".
func (a Anchor) target() string {
	return a.RightOf + a.LeftOf + a.Above + a.Below
}

// StylesDir is the folder of the stylesheets in a package.
const StylesDir = "styles"

// stylesheetName is the form of the name of a stylesheet.
var stylesheetName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// IsStylesheetName says whether a name can name a stylesheet.
func IsStylesheetName(name string) bool {
	return stylesheetName.MatchString(name)
}

// StylesheetPath returns the path of a stylesheet in its package.
func StylesheetPath(name string) string {
	return StylesDir + "/" + name + ".yaml"
}

// The keys of a stylesheet, of a selector, of a group, of a rule of style
// and of an anchor.
var (
	stylesheetKeys = []string{"title", "description", "show", "hide", "order", "groups", "style", "css", "anchors"}
	selectorKeys   = []string{"kind", "link", "valueType", "action", "actor", "extends", "tag", "file", "package", "future", "pending"}
	anchorSides    = []string{"rightOf", "leftOf", "above", "below"}
)

// ParseStylesheet reads a stylesheet. What it cannot read is a problem of
// the stylesheet, and the rest still counts.
func ParseStylesheet(name string, data []byte) Stylesheet {
	st := Stylesheet{Name: name, File: StylesheetPath(name)}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		st.parsed = append(st.parsed, st.problem(0, "%s", strings.TrimPrefix(err.Error(), "yaml: ")))
		return st
	}
	if len(doc.Content) == 0 {
		return st
	}
	top := doc.Content[0]
	if top.Kind != yaml.MappingNode {
		st.parsed = append(st.parsed, st.problem(top.Line, "a stylesheet is a mapping of keys"))
		return st
	}
	for i := 0; i+1 < len(top.Content); i += 2 {
		k, v := top.Content[i], top.Content[i+1]
		switch k.Value {
		case "title":
			st.Title = st.readString(k, v)
		case "description":
			st.Description = st.readString(k, v)
		case "css":
			st.CSS = st.readString(k, v)
		case "show":
			st.HasShow = true
			st.Show = st.readSelectors(k, v)
		case "hide":
			st.Hide = st.readSelectors(k, v)
		case "order":
			if !st.expect(k, v, yaml.SequenceNode, "a list of files of defs/") {
				continue
			}
			for _, it := range v.Content {
				st.Order = append(st.Order, Ordered{Line: it.Line, File: it.Value})
			}
		case "groups":
			if !st.expect(k, v, yaml.SequenceNode, "a list of groups") {
				continue
			}
			for _, g := range v.Content {
				st.Groups = append(st.Groups, st.readGroup(g))
			}
		case "style":
			if !st.expect(k, v, yaml.SequenceNode, "a list of rules of style") {
				continue
			}
			for _, r := range v.Content {
				st.Style = append(st.Style, st.readStyleRule(r))
			}
		case "anchors":
			if !st.expect(k, v, yaml.MappingNode, "a mapping from the name of a box to where it goes") {
				continue
			}
			for j := 0; j+1 < len(v.Content); j += 2 {
				if a, ok := st.readAnchor(v.Content[j], v.Content[j+1]); ok {
					st.Anchors = append(st.Anchors, a)
				}
			}
		default:
			st.parsed = append(st.parsed, st.problem(k.Line, "%s is not a key of a stylesheet; the keys are %s", k.Value, strings.Join(stylesheetKeys, ", ")))
		}
	}
	return st
}

// problem makes an error of the stylesheet at a line.
func (st Stylesheet) problem(line int, format string, args ...any) Problem {
	return Problem{Severity: "error", Message: fmt.Sprintf(format, args...), File: st.File, Line: line}
}

// warning makes a warning of the stylesheet at a line.
func (st Stylesheet) warning(line int, format string, args ...any) Problem {
	return Problem{Severity: "warning", Message: fmt.Sprintf(format, args...), File: st.File, Line: line}
}

func (st *Stylesheet) expect(k, v *yaml.Node, kind yaml.Kind, what string) bool {
	if v.Kind != kind {
		st.parsed = append(st.parsed, st.problem(v.Line, "%s is %s", k.Value, what))
		return false
	}
	return true
}

func (st *Stylesheet) readString(k, v *yaml.Node) string {
	if v.Kind != yaml.ScalarNode {
		st.parsed = append(st.parsed, st.problem(v.Line, "%s is a string", k.Value))
		return ""
	}
	return v.Value
}

func (st *Stylesheet) readSelectors(k, v *yaml.Node) []Selector {
	if !st.expect(k, v, yaml.SequenceNode, "a list of selectors") {
		return nil
	}
	var out []Selector
	for _, it := range v.Content {
		if s, ok := st.readSelector(it); ok {
			out = append(out, s)
		}
	}
	return out
}

func (st *Stylesheet) readSelector(n *yaml.Node) (Selector, bool) {
	if n.Kind != yaml.MappingNode || len(n.Content) == 0 {
		st.parsed = append(st.parsed, st.problem(n.Line, "a selector is an object with one condition or more, such as { kind: Service }"))
		return Selector{}, false
	}
	s := Selector{Line: n.Line}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		switch k.Value {
		case "future", "pending":
			b, err := strconv.ParseBool(v.Value)
			if err != nil {
				st.parsed = append(st.parsed, st.problem(v.Line, "%s is true or false", k.Value))
				continue
			}
			if k.Value == "future" {
				s.Future = &b
			} else {
				s.Pending = &b
			}
		case "kind":
			s.Kind = v.Value
		case "link":
			s.Link = v.Value
		case "valueType":
			s.ValueType = v.Value
		case "action":
			s.Action = v.Value
		case "actor":
			s.Actor = v.Value
		case "extends":
			s.Extends = v.Value
		case "tag":
			s.Tag = v.Value
		case "file":
			s.File = v.Value
		case "package":
			s.Package = v.Value
		default:
			st.parsed = append(st.parsed, st.problem(k.Line, "%s is not a condition of a selector; the conditions are %s", k.Value, strings.Join(selectorKeys, ", ")))
		}
	}
	return s, true
}

func (st *Stylesheet) readGroup(n *yaml.Node) Group {
	g := Group{Line: n.Line}
	if n.Kind != yaml.MappingNode {
		st.parsed = append(st.parsed, st.problem(n.Line, "a group has a title and a select"))
		return g
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		switch k.Value {
		case "title":
			g.Title = st.readString(k, v)
		case "select":
			g.Select = st.readSelectors(k, v)
		default:
			st.parsed = append(st.parsed, st.problem(k.Line, "%s is not a key of a group; a group has a title and a select", k.Value))
		}
	}
	return g
}

func (st *Stylesheet) readStyleRule(n *yaml.Node) StyleRule {
	r := StyleRule{Line: n.Line}
	if n.Kind != yaml.MappingNode {
		st.parsed = append(st.parsed, st.problem(n.Line, "a rule of style has a select and properties"))
		return r
	}
	props := 0
	hasSelect := false
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		switch k.Value {
		case "select":
			if s, ok := st.readSelector(v); ok {
				r.Select = s
				hasSelect = true
			}
		case "color":
			props++
			r.Color = v.Value
			if !isCSSColor(v.Value) {
				hint := ""
				if v.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) == 0 && strings.Contains(v.Value, "(") && !strings.Contains(v.Value, ")") {
					hint = "; YAML reads a # after a space as a comment, so put a color with # in quotes"
				}
				st.parsed = append(st.parsed, st.problem(v.Line, "%s is not a color of CSS%s", v.Value, hint))
				r.Color = ""
			}
		case "emphasis":
			props++
			if slices.Contains([]string{"strong", "normal", "faint"}, v.Value) {
				r.Emphasis = v.Value
			} else {
				st.parsed = append(st.parsed, st.problem(v.Line, "emphasis is strong, normal or faint"))
			}
		case "collapsed":
			props++
			b, err := strconv.ParseBool(v.Value)
			if err != nil {
				st.parsed = append(st.parsed, st.problem(v.Line, "collapsed is true or false"))
				continue
			}
			r.Collapsed = &b
		default:
			st.parsed = append(st.parsed, st.problem(k.Line, "%s is not a property of style; the properties are color, emphasis and collapsed", k.Value))
		}
	}
	if !hasSelect {
		st.parsed = append(st.parsed, st.problem(n.Line, "a rule of style has a select"))
		r.Select = Selector{Line: n.Line, Kind: "\x00"}
	}
	if props == 0 {
		st.parsed = append(st.parsed, st.problem(n.Line, "a rule of style gives one property or more"))
	}
	return r
}

func (st *Stylesheet) readAnchor(k, v *yaml.Node) (AnchorRule, bool) {
	r := AnchorRule{Line: k.Line, Box: k.Value}
	if v.Kind != yaml.MappingNode {
		st.parsed = append(st.parsed, st.problem(v.Line, "the anchor of %s is a position, such as { x: 0, y: 0 }, or next to a box, such as { rightOf: Service }", k.Value))
		return r, false
	}
	var sides []string
	for i := 0; i+1 < len(v.Content); i += 2 {
		kk, vv := v.Content[i], v.Content[i+1]
		switch kk.Value {
		case "x", "y", "gap":
			f, err := strconv.ParseFloat(vv.Value, 64)
			if err != nil {
				st.parsed = append(st.parsed, st.problem(vv.Line, "%s is a number", kk.Value))
				return r, false
			}
			switch kk.Value {
			case "x":
				r.Anchor.X = &f
			case "y":
				r.Anchor.Y = &f
			default:
				r.Anchor.Gap = &f
			}
		case "rightOf":
			r.Anchor.RightOf = vv.Value
			sides = append(sides, kk.Value)
		case "leftOf":
			r.Anchor.LeftOf = vv.Value
			sides = append(sides, kk.Value)
		case "above":
			r.Anchor.Above = vv.Value
			sides = append(sides, kk.Value)
		case "below":
			r.Anchor.Below = vv.Value
			sides = append(sides, kk.Value)
		default:
			st.parsed = append(st.parsed, st.problem(kk.Line, "%s is not a key of an anchor; an anchor has x and y, or one of %s with an optional gap", kk.Value, strings.Join(anchorSides, ", ")))
			return r, false
		}
	}
	a := r.Anchor
	switch {
	case len(sides) > 1:
		st.parsed = append(st.parsed, st.problem(v.Line, "the anchor of %s is next to one box only, not %s", k.Value, strings.Join(sides, " and ")))
		return r, false
	case len(sides) == 1 && (a.X != nil || a.Y != nil):
		st.parsed = append(st.parsed, st.problem(v.Line, "the anchor of %s is a position or next to a box, not both", k.Value))
		return r, false
	case len(sides) == 0 && (a.X == nil || a.Y == nil):
		st.parsed = append(st.parsed, st.problem(v.Line, "the position of %s has both x and y", k.Value))
		return r, false
	case len(sides) == 0 && a.Gap != nil:
		st.parsed = append(st.parsed, st.problem(v.Line, "gap goes with a box next to another, not with a position"))
		return r, false
	}
	return r, true
}

// checkStylesheet returns the problems of a stylesheet against what the map
// can show: what the file could not say, then names that are not there.
func checkStylesheet(w definitions.World, st Stylesheet, c content) []Problem {
	out := slices.Clone(st.parsed)
	files := map[string]bool{}
	for _, b := range c.bands {
		if slices.Contains(c.drawn, b.Package) {
			files[b.File] = true
		}
	}
	tags := map[string]bool{}
	pkgs := map[string]bool{w.Root: true}
	for _, name := range c.drawn {
		pkgs[name] = true
		for _, t := range w.Packages[name].Manifest.Tags {
			tags[t.Name] = true
		}
	}
	for name := range w.Packages[w.Root].Manifest.DependsOn {
		pkgs[name] = true
	}
	checkSel := func(s Selector) {
		if s.Kind == "\x00" {
			return
		}
		named := []struct{ name, sort string }{
			{s.Kind, sortKind}, {s.Link, sortLink}, {s.ValueType, sortValueType},
			{s.Action, sortAction}, {s.Actor, sortActor}, {s.Extends, sortKind},
		}
		for _, n := range named {
			if n.name == "" {
				continue
			}
			it, ok := c.byName[n.name]
			switch {
			case !ok:
				out = append(out, st.problem(s.Line, "%s is not a definition that the package can use", n.name))
			case it.sort != n.sort:
				out = append(out, st.problem(s.Line, "%s is %s, not %s", n.name, describeSort(it.sort), describeSort(n.sort)))
			}
		}
		if s.Tag != "" && !tags[s.Tag] {
			out = append(out, st.problem(s.Line, "%s is not a tag of the package", s.Tag))
		}
		if s.File != "" && !files[s.File] {
			out = append(out, st.problem(s.Line, "%s is not a file of defs/", s.File))
		}
		if s.Package != "" && !pkgs[s.Package] {
			out = append(out, st.problem(s.Line, "%s is neither the package nor one of its dependencies", s.Package))
		}
		if !slices.ContainsFunc(c.items, func(it item) bool { return matches(s, it) }) {
			out = append(out, st.warning(s.Line, "the selector chooses nothing"))
		}
	}
	for _, s := range slices.Concat(st.Show, st.Hide) {
		checkSel(s)
	}
	seen := map[string]bool{}
	for _, o := range st.Order {
		switch {
		case !files[o.File]:
			out = append(out, st.problem(o.Line, "%s is not a file of defs/", o.File))
		case seen[o.File]:
			out = append(out, st.problem(o.Line, "%s is in order twice", o.File))
		}
		seen[o.File] = true
	}
	titles := map[string]bool{}
	for _, g := range st.Groups {
		switch {
		case g.Title == "":
			out = append(out, st.problem(g.Line, "a group has a title"))
		case titles[g.Title]:
			out = append(out, st.problem(g.Line, "two groups have the title %s", g.Title))
		}
		titles[g.Title] = true
		if len(g.Select) == 0 {
			out = append(out, st.problem(g.Line, "a group has a select"))
		}
		for _, s := range g.Select {
			checkSel(s)
		}
	}
	for _, r := range st.Style {
		checkSel(r.Select)
	}
	for _, a := range st.Anchors {
		if place := describePlace(st, c, a.Box); place != "" {
			if a.Anchor.X == nil || a.Anchor.Y == nil {
				out = append(out, st.problem(a.Line, "%s is a %s, which the stylesheet places by x and y only", a.Box, place))
			}
			continue
		}
		it, ok := c.byName[a.Box]
		switch {
		case !ok:
			out = append(out, st.problem(a.Line, "%s is not a definition that the package can use", a.Box))
		case it.sort == sortLink:
			out = append(out, st.problem(a.Line, "%s is a link, which is an arrow: only boxes have anchors", a.Box))
		}
		if t := a.Anchor.target(); t != "" {
			if it, ok := c.byName[t]; !ok || it.sort == sortLink {
				out = append(out, st.problem(a.Line, "%s is not a box", t))
			}
		}
	}
	if cycle := findAnchorCycle(st.Anchors); cycle != "" {
		out = append(out, st.problem(0, "the anchors go round in a circle: %s", cycle))
	}
	return out
}

// describePlace says whether an anchor's name is a package or a band, which
// the stylesheet can pin as well as a box: "package", "band" or "".
func describePlace(st Stylesheet, c content, name string) string {
	for _, b := range c.bands {
		if b.Package == name {
			return "package"
		}
		if b.ID == name {
			return "band"
		}
	}
	for _, g := range st.Groups {
		if groupID(g.Title) == name {
			return "band"
		}
	}
	return ""
}

// describeSort names a sort for a message.
func describeSort(s string) string {
	switch s {
	case sortKind:
		return "a kind"
	case sortLink:
		return "a link"
	case sortValueType:
		return "a value type"
	case sortAction:
		return "an action"
	default:
		return "an actor"
	}
}

// matches says whether a definition meets every condition of a selector.
func matches(s Selector, it item) bool {
	checks := []struct {
		want string
		ok   func() bool
	}{
		{s.Kind, func() bool { return it.sort == sortKind && it.name == s.Kind }},
		{s.Link, func() bool { return it.sort == sortLink && it.name == s.Link }},
		{s.ValueType, func() bool { return it.sort == sortValueType && it.name == s.ValueType }},
		{s.Action, func() bool { return it.sort == sortAction && it.name == s.Action }},
		{s.Actor, func() bool { return it.sort == sortActor && it.name == s.Actor }},
		{s.Extends, func() bool { return slices.Contains(it.ancestors, s.Extends) }},
		{s.Tag, func() bool { return slices.Contains(it.tags, s.Tag) }},
		{s.File, func() bool { return it.file == s.File }},
		{s.Package, func() bool { return it.pkg == s.Package }},
	}
	for _, c := range checks {
		if c.want != "" && !c.ok() {
			return false
		}
	}
	if s.Future != nil && *s.Future != it.future {
		return false
	}
	if s.Pending != nil && *s.Pending != it.pending {
		return false
	}
	return true
}

// matchesAny says whether a definition matches one selector of a list.
func matchesAny(list []Selector, it item) bool {
	return slices.ContainsFunc(list, func(s Selector) bool { return matches(s, it) })
}

// isShown says whether a stylesheet shows a definition.
func isShown(st Stylesheet, it item) bool {
	if st.HasShow && !matchesAny(st.Show, it) {
		return false
	}
	return !matchesAny(st.Hide, it)
}

// styleFor gives a definition its style: each rule in order, a later one
// winning.
func styleFor(st Stylesheet, it item) Style {
	s := Style{Emphasis: "normal"}
	for _, r := range st.Style {
		if !matches(r.Select, it) {
			continue
		}
		if r.Color != "" {
			s.Color = r.Color
		}
		if r.Emphasis != "" {
			s.Emphasis = r.Emphasis
		}
		if r.Collapsed != nil {
			s.Collapsed = *r.Collapsed
		}
	}
	return s
}

// orderBands puts the bands that order lists first, in its order.
func orderBands(st Stylesheet, bands []Band) []Band {
	rank := func(b Band) int {
		i := slices.IndexFunc(st.Order, func(o Ordered) bool { return o.File == b.File })
		if i < 0 {
			return len(st.Order)
		}
		return i
	}
	out := slices.Clone(bands)
	slices.SortStableFunc(out, func(a, b Band) int {
		return rank(a) - rank(b)
	})
	return out
}

// applyAnchors gives each box its anchor. A box next to a box of a
// different band moves into that band. An anchor that names a box that the
// map does not show, or that closes a circle, has no effect.
func applyAnchors(st Stylesheet, boxes []Box) []Box {
	index := map[string]int{}
	for i, b := range boxes {
		index[b.Name] = i
	}
	out := slices.Clone(boxes)
	byBox := map[string]Anchor{}
	for _, a := range st.Anchors {
		if _, ok := index[a.Box]; !ok {
			continue
		}
		if t := a.Anchor.target(); t != "" {
			if _, ok := index[t]; !ok {
				continue
			}
		}
		byBox[a.Box] = a.Anchor
	}
	// Drop each anchor that closes a circle.
	for name := range byBox {
		seen := map[string]bool{}
		for at := name; byBox[at].target() != ""; at = byBox[at].target() {
			if seen[at] {
				delete(byBox, name)
				break
			}
			seen[at] = true
		}
	}
	// Follow each chain to the band of the box at its end.
	for name, a := range byBox {
		anchor := a
		i := index[name]
		out[i].Anchor = &anchor
		end := name
		for byBox[end].target() != "" {
			end = byBox[end].target()
		}
		out[i].Band = out[index[end]].Band
	}
	return out
}

// orderAnchored puts the anchored boxes in the order of the stylesheet's
// anchors, in the places that anchored boxes hold; the rest keep their
// order.
func orderAnchored(st Stylesheet, boxes []Box) []Box {
	rank := func(name string) int {
		return slices.IndexFunc(st.Anchors, func(a AnchorRule) bool { return a.Box == name })
	}
	var slots []int
	var anchored []Box
	for i, b := range boxes {
		if b.Anchor != nil {
			slots = append(slots, i)
			anchored = append(anchored, b)
		}
	}
	slices.SortStableFunc(anchored, func(a, b Box) int { return rank(a.Name) - rank(b.Name) })
	out := slices.Clone(boxes)
	for i, s := range slots {
		out[s] = anchored[i]
	}
	return out
}

// findAnchorCycle returns a circle of anchors, written as its boxes, or "".
func findAnchorCycle(anchors []AnchorRule) string {
	next := map[string]string{}
	for _, a := range anchors {
		next[a.Box] = a.Anchor.target()
	}
	for _, a := range anchors {
		var chain []string
		for at := a.Box; at != ""; at = next[at] {
			if i := slices.Index(chain, at); i >= 0 {
				return strings.Join(append(chain[i:], at), " → ")
			}
			chain = append(chain, at)
		}
	}
	return ""
}

// cssColorFunctions are the functions of CSS that give a color.
var cssColorFunctions = []string{"rgb(", "rgba(", "hsl(", "hsla(", "hwb(", "lab(", "lch(", "oklab(", "oklch(", "color(", "color-mix(", "light-dark("}

// cssHex is a hex color of CSS.
var cssHex = regexp.MustCompile(`^#([0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

// isCSSColor says whether a value is a color of CSS: a name, a hex color or
// a function of color. The browser reads it; this check catches typing
// mistakes, not every wrong argument.
func isCSSColor(v string) bool {
	v = strings.TrimSpace(v)
	low := strings.ToLower(v)
	switch {
	case cssHex.MatchString(v):
		return true
	case slices.ContainsFunc(cssColorFunctions, func(f string) bool { return strings.HasPrefix(low, f) }):
		return strings.HasSuffix(v, ")")
	default:
		return slices.Contains(cssColorNames, low)
	}
}

// cssColorNames are the named colors of CSS.
var cssColorNames = strings.Fields(`transparent currentcolor aliceblue antiquewhite aqua aquamarine azure beige bisque black
blanchedalmond blue blueviolet brown burlywood cadetblue chartreuse chocolate coral cornflowerblue cornsilk crimson cyan
darkblue darkcyan darkgoldenrod darkgray darkgreen darkgrey darkkhaki darkmagenta darkolivegreen darkorange darkorchid
darkred darksalmon darkseagreen darkslateblue darkslategray darkslategrey darkturquoise darkviolet deeppink deepskyblue
dimgray dimgrey dodgerblue firebrick floralwhite forestgreen fuchsia gainsboro ghostwhite gold goldenrod gray green
greenyellow grey honeydew hotpink indianred indigo ivory khaki lavender lavenderblush lawngreen lemonchiffon lightblue
lightcoral lightcyan lightgoldenrodyellow lightgray lightgreen lightgrey lightpink lightsalmon lightseagreen lightskyblue
lightslategray lightslategrey lightsteelblue lightyellow lime limegreen linen magenta maroon mediumaquamarine mediumblue
mediumorchid mediumpurple mediumseagreen mediumslateblue mediumspringgreen mediumturquoise mediumvioletred midnightblue
mintcream mistyrose moccasin navajowhite navy oldlace olive olivedrab orange orangered orchid palegoldenrod palegreen
paleturquoise palevioletred papayawhip peachpuff peru pink plum powderblue purple rebeccapurple red rosybrown royalblue
saddlebrown salmon sandybrown seagreen seashell sienna silver skyblue slateblue slategray slategrey snow springgreen
steelblue tan teal thistle tomato turquoise violet wheat white whitesmoke yellow yellowgreen`)
