package vi

import (
	"fmt"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Tiles interface {
	app.UI

	AsSection() Tiles
	AsAside() Tiles
	WithSmallItems() Tiles
	WithLargeItems() Tiles
	WithItemMinHeight() Tiles
	WithLargeGap() Tiles
	WithXLargeGap() Tiles
	ID(v string) Tiles
	Class(v ...string) Tiles
	Aria(k, v string) Tiles
	Ariaf(k, format string, v ...any) Tiles
	Content(v ...app.UI) Tiles
}

func NewTiles() Tiles {
	return &tiles{IRootType: "div"}
}

type tiles struct {
	app.Compo

	IID                string
	IClass             string
	IRootType          string
	ISmallItems        bool
	ILargeItems        bool
	IWithItemMinHeight bool
	ILargeGap          bool
	IXLargeGap         bool
	IAria              map[string]string
	IContent           []app.UI
}

func (t *tiles) AsSection() Tiles {
	t.IRootType = "section"
	return t
}

func (t *tiles) AsAside() Tiles {
	t.IRootType = "aside"
	return t
}

func (t *tiles) WithSmallItems() Tiles {
	t.ISmallItems = true
	return t
}

func (t *tiles) WithLargeItems() Tiles {
	t.ILargeItems = true
	return t
}

func (t *tiles) WithItemMinHeight() Tiles {
	t.IWithItemMinHeight = true
	return t
}

func (t *tiles) WithLargeGap() Tiles {
	t.ILargeGap = true
	return t
}

func (t *tiles) WithXLargeGap() Tiles {
	t.IXLargeGap = true
	return t
}

func (t *tiles) ID(v string) Tiles {
	t.IID = v
	return t
}

func (t *tiles) Class(v ...string) Tiles {
	t.IClass = app.AppendClass(t.IClass, v...)
	return t
}

func (t *tiles) Aria(k, v string) Tiles {
	if t.IAria == nil {
		t.IAria = map[string]string{}
	}
	t.IAria[k] = v
	return t
}

func (t *tiles) Ariaf(k, format string, v ...any) Tiles {
	return t.Aria(k, fmt.Sprintf(format, v...))
}

func (t *tiles) Content(v ...app.UI) Tiles {
	t.IContent = app.FilterUIElems(v...)
	return t
}

func (t *tiles) Render() app.UI {
	tiles := app.Elem(t.IRootType).
		ID(t.IID).
		Class("vi-tiles").
		Class(StyleFromBool("vi-tiles-small-items", t.ISmallItems)).
		Class(StyleFromBool("vi-tiles-large-items", t.ILargeItems)).
		Class(StyleFromBool("vi-tiles-item-min-height", t.IWithItemMinHeight)).
		Class(StyleFromBool("vi-tiles-large-gap", t.ILargeGap)).
		Class(StyleFromBool("vi-tiles-xlarge-gap", t.IXLargeGap)).
		Class(t.IClass).
		Body(
			app.Range(t.IContent).Slice(func(i int) app.UI {
				return t.IContent[i]
			}),
		)

	for k, v := range t.IAria {
		tiles = tiles.Aria(k, v)
	}
	return tiles
}
