package tray

import (
	"fyne.io/systray"
)

var (
	onShow func()
	onQuit func()
)

func Start(showFn func(), quitFn func(), iconData []byte) {
	onShow = showFn
	onQuit = quitFn
	systray.Run(func() {
		systray.SetIcon(iconData)
		systray.SetTitle("V2Ray Tool")
		systray.SetTooltip("V2Ray Tool")

		mShow := systray.AddMenuItem("Открыть", "Открыть приложение")
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("Выход", "Закрыть приложение")

		go func() {
			for {
				select {
				case <-mShow.ClickedCh:
					onShow()
				case <-mQuit.ClickedCh:
					systray.Quit()
					onQuit()
				}
			}
		}()
	}, nil)
}
