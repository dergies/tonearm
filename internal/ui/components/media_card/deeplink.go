package media_card

import (
	"time"

	"codeberg.org/dergs/tonearm/internal/router"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	v2 "codeberg.org/dergs/tonearm/pkg/tidalapi/models/v2"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
	"github.com/infinytum/injector"
)

func newDeeplink(url string, name string, coverUrl string, external bool) schwifty.Button {
	return Card(
		name,
		HStack(),
		tonearm.NewURLCover("", coverUrl),
	).ConnectClicked(func(b gtk.Button) {
		if external {
			gtk.ShowUri(injector.MustInject[*gtk.Window](), url, uint32(time.Now().Unix()))
		} else {
			router.Navigate(url)
		}
	})
}

func NewLegacyDeeplink(deeplink *v2.DeepLinkItemData) schwifty.Button {
	var coverUrl string
	if deeplink.Id == "tidal://my-collection/tracks" {
		coverUrl = "https://tidal.com/assets/my-tracks-DTG3pLQW.png"
	}

	return newDeeplink(deeplink.URL, deeplink.Title, coverUrl, deeplink.ExternalURL)
}

func NewDeeplinkExplore(url string, name string, subtitle string, coverUrl string, external bool) schwifty.Button {
	return Card(
		name,
		VStack(
			SubTitle(subtitle).Lines(2),
		),
		tonearm.NewURLCover("", coverUrl),
	).ConnectClicked(func(b gtk.Button) {
		if external {
			gtk.ShowUri(injector.MustInject[*gtk.Window](), url, uint32(time.Now().Unix()))
		} else {
			router.Navigate(url)
		}
	})
}
