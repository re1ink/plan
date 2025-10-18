package assets

import (
	_ "embed"
)

//go:embed icons/icon.png
var AppIcon []byte

//go:embed sql/database.sqlite
var SqliteDBFile []byte
