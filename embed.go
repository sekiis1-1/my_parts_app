package my_parts_app

import (
	"embed"
)

//go:embed frontend/dist/*
var FrontendFS embed.FS
