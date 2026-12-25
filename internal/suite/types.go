package suite

import (
	"slices"

	"flintsoftware.vn/flint-cong-trinh/internal/access"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/config"
	"flintsoftware.vn/flint-cong-trinh/internal/platform/router"
	"flintsoftware.vn/flint-cong-trinh/internal/site"
)

// Types are the structs of the API that the web app gets as TypeScript, Unions the texts with a fixed set of values.
var Types = slices.Concat([]any{config.App{}, router.IDReply{}, router.DoneReply{}, router.ErrorReply{}},
	access.Types, site.Types)
var Unions = slices.Concat([]any{config.AuthModes}, site.Unions)
