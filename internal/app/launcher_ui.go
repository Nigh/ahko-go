package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Nigh/ahko-go/internal/launcher"
	"github.com/Nigh/ahko-go/internal/platform/windows"
	"github.com/Nigh/ahko-go/internal/scanner"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *application) launcherView() {
	ui.Current().Root().Style(s.Background(s.Transparent))
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Transparent)).Children(func() {
		a.headerButton()
		a.moreButton()
		ui.For(a.visibleItems, func(item scanner.Item) string { return item.Path }, a.launcherTile)
	})
}

func (a *application) headerButton() {
	ui.Box().Style(a.scaledPosition(18, 12, 240, titleHeight), s.Radius(10),
		s.Background(s.RGB(27, 30, 38).Alpha(0.84)),
		s.Hover(s.Background(s.RGB(50, 56, 69).Alpha(0.94))),
		s.Pressed(s.Background(s.RGB(19, 22, 29).Alpha(0.96))),
		s.Padding(10, 8), s.Justify(s.Center), s.Align(s.Center),
	).Role(ui.RoleButton).Label(a.title).OnClick(func() {
		if a.state.Category >= 0 {
			a.state.Back()
			a.refreshPage()
			a.updateInputRegion()
		} else {
			a.openSettings()
		}
	}).Children(func() {
		ui.Text(a.title).Style(s.SingleLine(true), s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.RGB(246, 248, 252)))
	})
}

func (a *application) moreButton() {
	ui.Box().Style(a.scaledPosition(720, 12, 66, titleHeight), s.Radius(10),
		s.Background(s.RGB(27, 30, 38).Alpha(0.84)),
		s.Hover(s.Background(s.RGB(50, 56, 69).Alpha(0.94))),
		s.Pressed(s.Background(s.RGB(19, 22, 29).Alpha(0.96))),
		s.Align(s.Center), s.Justify(s.Center),
	).Role(ui.RoleButton).Label("More menu").OnClick(a.showMoreMenu).Children(func() {
		ui.Text("More").Style(s.FontSize(12), s.TextColor(s.RGB(246, 248, 252)))
	})
}

func (a *application) launcherTile(item scanner.Item) {
	place, ok := itemPosition(item.Key)
	if !ok {
		return
	}
	sig := a.iconFor(item)
	scaleStyle := a.scaledPosition(gridX+place.X*stepX, gridY+place.Y*stepY, cardWidth, cardHeight)
	alpha := float32(a.cfg.Opacity) / 100
	ui.Box().Style(scaleStyle, s.Radius(12), s.Padding(5),
		s.Background(s.RGB(28, 31, 39).Alpha(alpha)),
		s.BorderColor(s.RGB(116, 126, 144).Alpha(0.48)), s.BorderWidth(1),
		s.Hover(s.Background(s.RGB(47, 54, 67).Alpha(min(1, alpha+0.1)))),
		s.Pressed(s.Background(s.RGB(17, 20, 27).Alpha(0.97))),
	).Role(ui.RoleButton).Label(fmt.Sprintf("%s, key %s", item.Name, strings.ToUpper(item.Key))).OnClick(func() {
		a.activate(item)
	}).Children(func() {
		ui.Text(strings.ToUpper(item.Key)).Style(
			s.Position(s.Absolute), s.Top(5), s.Left(7), s.FontSize(10),
			s.FontWeight(s.Semibold), s.TextColor(s.RGB(205, 211, 221)),
		)
		ui.Show(func() bool { return sig.Get() != nil }, func() {
			ui.Image(sig.Get()).Style(s.Position(s.Absolute), s.Top(19), s.Left(0), s.Width(44), s.Height(44))
		})
		ui.Show(func() bool { return sig.Get() == nil }, func() {
			ui.Text(iconFallback(item)).Style(s.Position(s.Absolute), s.Top(28), s.Left(0), s.Width(44), s.Height(24),
				s.Align(s.Center), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.RGB(185, 194, 208)))
		})
		ui.Text(item.Name).Style(
			s.Position(s.Absolute), s.Left(5), s.Right(5), s.Bottom(6), s.FontSize(11),
			s.SingleLine(true), s.TextColor(s.RGB(244, 246, 250)), s.Align(s.Center),
		).TooltipTruncated()
	})
}

func (a *application) scaledPosition(x, y, width, height float64) s.Attr {
	return s.Dynamic(func() s.Attr {
		scale := float32(a.visualScale.Get())
		return s.Of(
			s.Position(s.Absolute), s.Left(float32(x)*scale), s.Top(float32(y)*scale),
			s.Width(float32(width)*scale), s.Height(float32(height)*scale),
		)
	})
}

func itemPosition(key string) (launcher.LayoutItem, bool) {
	for _, item := range launcher.KeyboardLayout {
		if item.Key == key {
			return item, true
		}
	}
	return launcher.LayoutItem{}, false
}

func iconFallback(item scanner.Item) string {
	if item.Directory {
		return "DIR"
	}
	ext := strings.TrimPrefix(filepath.Ext(item.Name), ".")
	if ext == "" {
		return "FILE"
	}
	return strings.ToUpper(ext)
}

func (a *application) iconFor(item scanner.Item) *ui.Signal[*ui.Bitmap] {
	sig := a.iconSignals[item.Path]
	if sig == nil {
		sig = ui.NewSignal[*ui.Bitmap](nil)
		a.iconSignals[item.Path] = sig
	}
	if a.iconLoading[item.Path] {
		return sig
	}
	a.iconLoading[item.Path] = true
	path, custom := item.Path, item.Icon
	size := iconPixelSize()
	go func() {
		var data []byte
		if custom != "" {
			data, _ = os.ReadFile(custom)
		}
		if len(data) == 0 {
			data, _ = windows.FileIcon(path, size)
		}
		var bitmap *ui.Bitmap
		if len(data) > 0 {
			bitmap, _ = ui.DecodeBitmap(data)
		}
		a.mainWindow.Update(func() {
			if bitmap != nil {
				sig.Set(bitmap)
			}
		})
	}()
	return sig
}

func iconPixelSize() int {
	size := 1.0
	for _, display := range mygo.Screen.Displays() {
		size = max(size, display.ScaleFactor)
	}
	return int(48 * size)
}

func (a *application) updateInputRegion() {
	if a.mainWindow == nil || !a.state.Visible {
		return
	}
	scale := a.visualScale.Peek()
	regions := []mygo.Rectangle{
		{X: int(18 * scale), Y: int(12 * scale), Width: int(240 * scale), Height: int(titleHeight * scale)},
		{X: int(720 * scale), Y: int(12 * scale), Width: int(66 * scale), Height: int(titleHeight * scale)},
	}
	for _, item := range a.visibleItems.Peek() {
		place, ok := itemPosition(item.Key)
		if !ok {
			continue
		}
		regions = append(regions, mygo.Rectangle{
			X: int((gridX + place.X*stepX) * scale), Y: int((gridY + place.Y*stepY) * scale),
			Width: int(cardWidth * scale), Height: int(cardHeight * scale),
		})
	}
	a.mainWindow.SetInputRegion(regions)
}
