package stormparser

import "embed"

const SchemaDirectory = "protocol/builds"

//go:embed protocol/builds/*.yaml
var SchemaFiles embed.FS
