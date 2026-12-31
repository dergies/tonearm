package pages

import (
	"codeberg.org/dergs/tonearm/internal/ui/components"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tidalapi/pagination"
	"codeberg.org/puregotk/puregotk/v4/adw"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

func NewPaginatedMediaCardPage[T any](
	paginator *pagination.Paginator[T],
	factory func(T) schwifty.BaseWidgetable,
) (schwifty.BaseWidgetable, error) {
	firstPage, err := paginator.GetFirstPage()
	if err != nil {
		return nil, err
	}

	list := WrapBox().VMargin(20).HMargin(40).VAlign(gtk.AlignStartValue).Justify(adw.JustifyFillValue).JustifyLastLine(true)()
	appendItems := func(items []T) {
		for _, item := range items {
			child := CenterBox().CenterWidget(factory(item)).ToGTK()
			list.Append(child)
		}
	}
	appendItems(firstPage)

	return paginatedWindow(components.MainContent(Widget(&list.Widget)), paginator.IsConsumed, paginator.Next, appendItems), nil
}
