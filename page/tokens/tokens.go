// Package tokens is the ONE design-token library for the 776 look.
//
// Source: house.json (this directory). It holds two palettes:
//   - "house": the web page palette (light, dark, print, family) that doc/style.go and doc/family.go emit;
//   - "color", "space", "radius", "layout", "motion", "type", "glass": the "Field" app palette that the
//     native apps read.
//
// Outputs (all derived, never hand-edited): the page CSS blocks (read at run time by package doc),
// a SwiftUI Theme+Tokens.swift in an app repo (optional).
// Regenerate: `cd visuals/page && go run ./cmd/tokens` (add -check to fail on drift).
package tokens

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed house.json
var houseJSON []byte

// Source returns the raw house.json bytes.
func Source() []byte { return houseJSON }

// Var is one CSS declaration. Name is literal ("--bg", "color-scheme").
type Var struct{ Name, Value string }

// Vars keeps the order of its JSON object: the page CSS is compared byte for byte, so order is data.
type Vars []Var

func (v *Vars) UnmarshalJSON(b []byte) error {
	kvs, err := ordered(b)
	if err != nil {
		return err
	}
	for _, kv := range kvs {
		var s string
		if err := json.Unmarshal(kv.raw, &s); err != nil {
			return fmt.Errorf("%s: %w", kv.key, err)
		}
		*v = append(*v, Var{kv.key, s})
	}
	return nil
}

// CSS joins the declarations with ";" and no trailing ";".
func (v Vars) CSS() string {
	parts := make([]string, len(v))
	for i, x := range v {
		parts[i] = x.Name + ":" + x.Value
	}
	return strings.Join(parts, ";")
}

// Get returns the value of one declaration ("--bg") or "".
func (v Vars) Get(name string) string {
	for _, x := range v {
		if x.Name == name {
			return x.Value
		}
	}
	return ""
}

// Palette is a light and a dark variable block.
type Palette struct {
	Light Vars `json:"light"`
	Dark  Vars `json:"dark"`
}

// House is the "house" section of house.json.
type House struct {
	Font struct {
		Family   string `json:"family"`
		Fallback string `json:"fallback"`
		Mono     string `json:"mono"`
	} `json:"font"`
	Light  Vars    `json:"light"`
	Dark   Vars    `json:"dark"`
	Print  Vars    `json:"print"`
	Ask    Vars    `json:"ask"`
	AskApp Vars    `json:"ask_app"`
	Family Palette `json:"family"`
}

type kv struct {
	key string
	raw json.RawMessage
}

// ordered parses a JSON object into its keys, in file order.
func ordered(b []byte) ([]kv, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, fmt.Errorf("want a JSON object")
	}
	var out []kv
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		out = append(out, kv{t.(string), raw})
	}
	return out, nil
}

// LoadHouse reads the page palette from the embedded house.json.
func LoadHouse() (House, error) {
	var h House
	top, err := ordered(houseJSON)
	if err != nil {
		return h, err
	}
	for _, e := range top {
		if e.key == "house" {
			err := json.Unmarshal(e.raw, &h)
			return h, err
		}
	}
	return h, fmt.Errorf("house.json: no \"house\" section")
}

// MustHouse is LoadHouse for package-level setup: the file is embedded, so a failure is a build bug.
func MustHouse() House {
	h, err := LoadHouse()
	if err != nil {
		panic(err)
	}
	return h
}

// FamilyCSS returns the three family-brand variable blocks (light, dark by media query, dark by attribute).
func (h House) FamilyCSS() string {
	l, d := h.Family.Light.CSS(), h.Family.Dark.CSS()
	return ":root{" + l + "}" +
		"@media (prefers-color-scheme:dark){:root:not([data-theme=light]){" + d + "}}" +
		":root[data-theme=dark]{" + d + "}"
}

// UseSource swaps the embedded house.json for b and returns the function that puts it back. Tests use it
// to prove an output follows the source; nothing else should.
func UseSource(b []byte) (restore func()) {
	old := houseJSON
	houseJSON = b
	return func() { houseJSON = old }
}
