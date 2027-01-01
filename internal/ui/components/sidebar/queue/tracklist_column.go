package queue

import (
	"codeberg.org/dergs/tonearm/internal/gettext"
	"codeberg.org/dergs/tonearm/internal/player/playqueue"
	"codeberg.org/dergs/tonearm/internal/ui/components/tracklist"
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

type queueColumn struct {
	button   *gtk.Button
	queue    playqueue.Queue
	listItem *gtk.ListItem
}

func (c *queueColumn) Setup(listItem *gtk.ListItem) {
	c.listItem = listItem
	c.button = Button().
		TooltipText(gettext.Get("Remove Track from Queue")).
		IconName("user-trash-symbolic").
		WithCSSClass("flat").
		MarginEnd(10).
		ConnectClicked(func(b gtk.Button) {
			if c.listItem != nil {
				go c.queue.RemoveAt(int(c.listItem.GetPosition()))
			}
		})()
}

func (c *queueColumn) Bind(position int, track tonearm.Track) {}

func (c *queueColumn) Unbind() {}

func (c *queueColumn) Teardown() {
	c.button = nil
	c.listItem = nil
}

func (c *queueColumn) Widget() *gtk.Widget {
	return &c.button.Widget
}

func QueueColumn(queue playqueue.Queue) tracklist.ColumnFunc {
	return func() tracklist.Column {
		return &queueColumn{
			queue: queue,
		}
	}
}
