package main

import (
	_ "embed"
	"encoding/base64"
)

// sagaIcon is the home page's icon at 180 px. Saga is Docket's name for people; the host, the
// code and the CLI keep "docket".
//
//go:embed saga-icon.png
var sagaIcon []byte

// iconLinks are the favicon and home-screen icon tags, inline so the served page needs no second file.
func iconLinks() string {
	src := "data:image/png;base64," + base64.StdEncoding.EncodeToString(sagaIcon)
	return `<link rel="icon" type="image/png" href="` + src + `"><link rel="apple-touch-icon" href="` + src + `">`
}
