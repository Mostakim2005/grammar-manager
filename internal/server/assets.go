package server

import "embed"

//go:embed static/*
var StaticAssets embed.FS
