package app

import (
	"fmt"
	"math"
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
	if linuxDesktop {
		ctx := ui.Current()
		ui.Shortcut(0, ui.KeyEscape, a.hideLauncher)
		ui.Shortcut(0, ui.KeyBackquote, func() {
			if !ctx.ShortcutRepeated() {
				a.backOrHide()
			}
		})
		for _, key := range scanner.DefaultKeys {
			shortcut, err := ui.ParseKeyShortcut(strings.ToUpper(key))
			if err != nil {
				continue
			}
			ui.Shortcut(0, shortcut.Key, func() {
				if !ctx.ShortcutRepeated() {
					a.activateKey(key)
				}
			})
		}
	}
	a.colors = ui.NewMemo(a.palette)
	ui.Current().Root().Style(s.Background(s.Transparent))
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Transparent)).Children(func() {
		a.headerButton()
		a.setupButton()
		ui.Show(a.settingsPreview.Get, func() {
			for _, place := range launcher.KeyboardLayout {
				ui.Show(func() bool {
					for _, item := range a.visibleItems.Get() {
						if item.Key == place.Key {
							return false
						}
					}
					return true
				}, func() {
					ui.Box().Group().Style(a.tilePosition(place)).Children(func() {
						a.tileArt(place.Key)
					})
				})
			}
		})
		ui.For(a.visibleItems, func(item scanner.Item) string { return item.Path }, a.launcherTile)
	})
}

func (a *application) headerButton() {
	ui.Box().Group().Style(a.headerStyle(0)).Role(ui.RoleButton).Label(a.title).OnClick(a.backOrHide).Children(func() {
		a.themeArt(false)
		ui.Text(a.title).Style(a.cardLabel(), s.SingleLine(true))
	})
}

func (a *application) setupButton() {
	ui.Box().Group().Style(a.headerStyle(1)).Role(ui.RoleButton).Label("Setup").
		OnClick(func() {
			if !a.settingsPreview.Peek() {
				a.showSettings()
			}
		}).OnPointer(func(e ui.PointerEvent) {
		if e.Kind == ui.PointerPress && e.Button == 1 && !a.settingsPreview.Peek() {
			a.showMoreMenu()
		}
	}).Children(func() {
		a.themeArt(false)
		gear := ui.Box().IgnoreInput(true).Style(a.scaledPosition((cardWidth-22)/2, (titleHeight-22)/2, 22, 22))
		ui.Watch(a.colors.Get, func(palette, _ cardPalette) {
			gear.Draw(func(p *ui.Painter, b ui.Rect) {
				x, y, r := b.X+b.W/2, b.Y+b.H/2, b.W/2
				var path ui.Path
				path.Circle(x, y, r*.55)
				for i := range 8 {
					sin, cos := math.Sincos(float64(i) * math.Pi / 4)
					u, v := float32(cos)*r, float32(sin)*r
					path.MoveTo(x+.65*u, y+.65*v).LineTo(x+.84*u, y+.84*v)
				}
				p.StrokePath(&path, r*.31, palette.text)
			})
		})
	})
}

func (a *application) headerStyle(column int) s.Attr {
	return s.Of(a.scaledPosition(float64(gridX+column*stepX), titleY, cardWidth, titleHeight),
		a.cardStyle(), s.Justify(s.Center), s.Align(s.Center))
}

type cardPalette struct {
	background, border, text, hover s.Color
	radius                          float32
}

func (a *application) palette() cardPalette {
	theme := a.previewTheme.Get()
	p := themePalette(theme)
	if theme == "simple" {
		if raw := a.previewBackground.Get(); raw != "" {
			p.background, _ = s.ParseHex(raw)
		}
		if raw := a.previewBorder.Get(); raw != "" {
			p.border, _ = s.ParseHex(raw)
		}
	}
	c := p.background
	// Choose the higher-contrast foreground for arbitrary sRGB fills.
	linear := func(channel uint8) float64 {
		v := float64(channel) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	if 0.2126*linear(c.R)+0.7152*linear(c.G)+0.0722*linear(c.B) > 0.179 {
		p.text = s.RGB(0, 0, 0)
	} else {
		p.text = s.RGB(255, 255, 255)
	}
	if theme == "simple" {
		p.hover = p.text
	}
	return p
}

func (a *application) cardStyle() s.Attr {
	return s.Of(s.Padding(5), s.Dynamic(func() s.Attr {
		if a.previewTheme.Get() != "simple" {
			return s.Background(s.Transparent)
		}
		p := a.colors.Get()
		alpha := float32(a.previewOpacity.Get()) / 100
		return s.Of(s.Radius(p.radius*float32(a.visualScale.Get())), s.BorderWidth(1), s.BorderColor(p.border),
			s.Background(p.background.Alpha(alpha)),
			s.Hover(s.BorderColor(p.hover), s.Background(p.background.Mix(p.hover, .24).Alpha(min(1, alpha+.1)))),
			s.Pressed(s.Background(p.background.Mix(p.border, 0.25).Alpha(0.97))))
	}))
}

func (a *application) cardText() s.Attr {
	return s.Dynamic(func() s.Attr { return s.TextColor(a.colors.Get().text) })
}

func (a *application) cardLabel() s.Attr {
	return s.Of(a.cardText(), s.FontSize(13), s.FontWeight(s.Bold), s.TextAlign(s.Center))
}

func (a *application) launcherTile(item scanner.Item) {
	place, ok := itemPosition(item.Key)
	if !ok {
		return
	}
	sig := a.iconFor(item)
	ui.Box().Group().Style(a.tilePosition(place)).Role(ui.RoleButton).Label(fmt.Sprintf("%s, key %s", item.Name, strings.ToUpper(item.Key))).OnClick(func() {
		a.activate(item)
	}).Children(func() {
		a.tileArt(item.Key)
		ui.Show(func() bool { return sig.Get() != nil }, func() {
			ui.Image(sig.Peek()).Style(a.scaledPosition(36, 18, 56, 56))
		})
		ui.Show(func() bool { return sig.Get() == nil }, func() {
			ui.Text(iconFallback(item)).Style(a.scaledPosition(36, 18, 56, 56),
				s.Align(s.Center), s.Justify(s.Center), s.TextAlign(s.Center),
				s.FontSize(12), s.FontWeight(s.Semibold), a.cardText())
		})
		ui.Text(visibleItemName(item.Name)).Style(
			s.Position(s.Absolute), s.Left(5), s.Right(5), s.Bottom(4), s.Height(38),
			a.cardLabel(), s.MaxLines(2),
		).TooltipTruncated()
	})
}

func (a *application) tilePosition(place launcher.LayoutItem) s.Attr {
	return a.scaledPosition(gridX+place.X*stepX, gridY+place.Y*stepY, cardWidth, cardHeight)
}

func (a *application) tileArt(key string) {
	a.themeArt(true)
	ui.Box().Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
		scale := float32(a.visualScale.Get())
		offset := (badgeCenter(a.previewTheme.Get())/2 - 10) * scale
		return s.Of(s.Top(offset), s.Left(offset), s.Width(20*scale), s.Height(20*scale))
	}), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text(strings.ToUpper(key)).Style(s.Dynamic(func() s.Attr {
			return s.FontSize(11 * float32(a.visualScale.Get()))
		}), s.FontWeight(s.Bold), a.cardText())
	})
}

func visibleItemName(name string) string {
	ext := filepath.Ext(name)
	if ext == "" || ext == name {
		return name
	}
	return strings.TrimSuffix(name, ext)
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

func preloadIcons(items []scanner.Item, size int) map[string]*ui.Bitmap {
	icons := make(map[string]*ui.Bitmap)
	load := func(item scanner.Item) {
		var data []byte
		if item.Icon != "" {
			data, _ = os.ReadFile(item.Icon)
		}
		if len(data) == 0 {
			data, _ = windows.FileIcon(item.Path, size)
		}
		if len(data) > 0 {
			icons[item.Path], _ = ui.DecodeBitmap(data)
		} else {
			icons[item.Path] = nil
		}
	}
	for _, item := range items {
		load(item)
		for _, child := range item.Children {
			load(child)
		}
	}
	return icons
}

func (a *application) iconFor(item scanner.Item) *ui.Signal[*ui.Bitmap] {
	sig := a.iconSignals[item.Path]
	if sig == nil {
		sig = ui.NewSignal[*ui.Bitmap](nil)
		a.iconSignals[item.Path] = sig
	}
	return sig
}

func iconPixelSize() int {
	size := 1.0
	for _, display := range mygo.Screen.Displays() {
		size = max(size, display.ScaleFactor)
	}
	return int(56 * size)
}

func (a *application) updateInputRegion() {
	if a.mainWindow == nil || !a.state.Visible {
		return
	}
	a.mainWindow.SetInputRegion(a.inputRegions())
}

func (a *application) inputRegions() []mygo.Rectangle {
	scale := a.visualScale.Peek()
	preview := a.settingsPreview.Peek()
	items := a.visibleItems.Peek()
	count := len(items)
	if preview {
		count = len(launcher.KeyboardLayout)
	}
	regions := make([]mygo.Rectangle, 2, 2+count)
	for column := range regions {
		regions[column] = mygo.Rectangle{
			X: int(float64(gridX+column*stepX) * scale), Y: int(titleY * scale),
			Width: int(cardWidth * scale), Height: int(titleHeight * scale),
		}
	}
	addTile := func(place launcher.LayoutItem) {
		regions = append(regions, mygo.Rectangle{
			X: int((gridX + place.X*stepX) * scale), Y: int((gridY + place.Y*stepY) * scale),
			Width: int(cardWidth * scale), Height: int(cardHeight * scale),
		})
	}
	if preview {
		for _, place := range launcher.KeyboardLayout {
			addTile(place)
		}
	} else {
		for _, item := range items {
			if place, ok := itemPosition(item.Key); ok {
				addTile(place)
			}
		}
	}
	return regions
}
