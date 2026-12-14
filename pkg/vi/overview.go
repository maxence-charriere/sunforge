package vi

import (
	"fmt"
	"slices"
	"time"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Overview interface {
	app.Composer

	ID(v string) Overview
	IDf(format string, v ...any) Overview
	Class(v ...string) Overview
	Content(v ...app.UI) Overview
}

func NewOverview() Overview {
	return &overview{}
}

type overview struct {
	app.Compo

	IID      string
	IClass   string
	IEntries []app.UI
}

func (o *overview) ID(v string) Overview {
	o.IID = v
	return o
}

func (o *overview) IDf(format string, v ...any) Overview {
	return o.ID(fmt.Sprintf(format, v...))
}

func (o *overview) Class(v ...string) Overview {
	o.IClass = app.AppendClass(o.IClass, v...)
	return o
}

func (o *overview) Content(v ...app.UI) Overview {
	v = app.FilterUIElems(v...)
	v = slices.DeleteFunc(v, func(e app.UI) bool {
		_, entry := e.(*overviewEntry)
		return !entry
	})
	o.IEntries = v
	return o
}

func (o *overview) Render() app.UI {
	return app.Dl().
		ID(o.IID).
		Class("vi-overview").
		Class(o.IClass).
		Body(
			app.Range(o.IEntries).Slice(func(i int) app.UI {
				return o.IEntries[i]
			}),
		)
}

type OverviewEntry interface {
	app.Composer

	Class(v ...string) OverviewEntry
	WithColumns() OverviewEntry
	SVGIcon(v string) OverviewEntry
	Title(v string) OverviewEntry
	Titlef(format string, v ...any) OverviewEntry
	Text(v string) OverviewEntry
	Textf(format string, v ...any) OverviewEntry
	Time(t time.Time, v string) OverviewEntry
	Timef(t time.Time, format string, v ...any) OverviewEntry
	Content(v ...app.UI) OverviewEntry
}

func NewOverviewEntry() OverviewEntry {
	return &overviewEntry{}
}

type overviewEntry struct {
	app.Compo

	IClass       string
	IWithColumns bool
	ISVGIcon     string
	ITitle       string
	IContent     []app.UI
}

func (e *overviewEntry) Class(v ...string) OverviewEntry {
	e.IClass = app.AppendClass(e.IClass, v...)
	return e
}

func (e *overviewEntry) WithColumns() OverviewEntry {
	e.IWithColumns = true
	return e
}

func (e *overviewEntry) SVGIcon(v string) OverviewEntry {
	e.ISVGIcon = v
	return e
}

func (e *overviewEntry) Title(v string) OverviewEntry {
	e.ITitle = v
	return e
}

func (e *overviewEntry) Titlef(format string, v ...any) OverviewEntry {
	return e.Title(fmt.Sprintf(format, v...))
}

func (e *overviewEntry) Text(v string) OverviewEntry {
	return e.Content(app.Text(v))
}

func (e *overviewEntry) Textf(format string, v ...any) OverviewEntry {
	return e.Text(fmt.Sprintf(format, v...))
}

func (e *overviewEntry) Time(t time.Time, v string) OverviewEntry {
	return e.Content(
		app.Time().
			DateTime(t.Format(time.RFC3339)).
			Text(v),
	)
}

func (e *overviewEntry) Timef(t time.Time, format string, v ...any) OverviewEntry {
	return e.Time(t, fmt.Sprintf(format, v...))
}

func (e *overviewEntry) Content(v ...app.UI) OverviewEntry {
	e.IContent = app.FilterUIElems(v...)
	return e
}

func (e *overviewEntry) Render() app.UI {
	return app.Div().
		Class("vi-overview-entry").
		Class(StyleFromBool("vi-overview-entry-with-columns", e.IWithColumns)).
		Class(e.IClass).
		Body(
			NewMediaObject().
				AsDt().
				SVGIcon(e.ISVGIcon).
				Text(e.ITitle),
			app.Dd().
				Body(e.IContent...),
		)
}
