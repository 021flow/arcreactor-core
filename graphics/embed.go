// Package graphics embeds the browser module and its standalone demo.
package graphics

import "embed"

//go:embed arc-reactor.js
var Module string

//go:embed demo.html
var Demo string

//go:embed controls.js
var Controls string

//go:embed versions/*/arc-reactor.js
var Versions embed.FS

//go:embed version.txt
var Version string

//go:embed social/*
var Social embed.FS
