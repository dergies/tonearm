package tracklist

import (
	"codeberg.org/dergs/tonearm/internal/g"
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

type groupColumn struct {
	container *gtk.Box
	children  []Column
}

func (c *groupColumn) Setup(listItem *gtk.ListItem) {
	g.Map(c.children, func(child Column) any { child.Setup(listItem); return nil })
	c.container = HStack(g.Map(c.children, func(child Column) any { return child.Widget() })...).
		VAlign(gtk.AlignCenterValue).
		HAlign(gtk.AlignFillValue).
		HExpand(true)()
	c.container.SetHomogeneous(true)
}

func (c *groupColumn) Bind(position int, track tonearm.Track) {
	g.Map(c.children, func(child Column) any { child.Bind(position, track); return nil })
}

func (c *groupColumn) Unbind() {
	g.Map(c.children, func(child Column) any { child.Unbind(); return nil })
}

func (c *groupColumn) Teardown() {
	g.Map(c.children, func(child Column) any {
		c.container.Remove(child.Widget())
		child.Teardown()
		return nil
	})
}

func (c *groupColumn) Widget() *gtk.Widget {
	return &c.container.Widget
}

func GroupColumn(columnFuncs ...ColumnFunc) ColumnFunc {
	return func() Column {
		var children []Column
		for _, fun := range columnFuncs {
			children = append(children, fun())
		}
		return &groupColumn{
			children: children,
		}
	}
}
