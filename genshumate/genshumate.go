package genshumate

import (
	"github.com/diamondburned/gotk4/gir/cmd/gir-generate/genmain"
	"github.com/diamondburned/gotk4/gir/girgen/types"
)

const shumateModule = "libdb.so/gotk4-shumate/pkg"

var Data = genmain.Data{
	Module: shumateModule,
	Packages: []genmain.Package{
		{
			Name:       "shumate-1.0",
			Namespaces: []string{"Shumate-1"},
		},
	},
	PkgGenerated: []string{
		"shumate",
	},
	PkgExceptions: []string{
		"go.mod",
		"go.sum",
		"LICENSE",
	},
	Filters: []types.FilterMatcher{
		// girgen casts []uint GList elements via (*C.guint)(unsafe.Pointer(src)), which fails in Go.
		types.AbsoluteFilter("C.shumate_path_layer_set_dash"),
		// Array-typed callback parameter fails Go assignment to C.ShumateVectorSpriteFallbackFunc.
		types.AbsoluteFilter("C.shumate_vector_sprite_sheet_set_fallback"),
		// Declared in Shumate-1.0.gir / headers but not exported by libshumate-1.0.so.1.
		types.AbsoluteFilter("C.shumate_marker_animate_in"),
		types.AbsoluteFilter("C.shumate_marker_animate_in_with_delay"),
		types.AbsoluteFilter("C.shumate_marker_animate_out"),
		types.AbsoluteFilter("C.shumate_marker_animate_out_with_delay"),
		types.AbsoluteFilter("C.shumate_marker_get_draggable"),
		types.AbsoluteFilter("C.shumate_marker_set_draggable"),
	},
}
