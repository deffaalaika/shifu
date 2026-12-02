// Package web embeds the course website (vanilla HTML, CSS and JS).
package web

import "embed"

// FS holds the static website files.
//
//go:embed index.html app.css app.js favicon.svg
var FS embed.FS
