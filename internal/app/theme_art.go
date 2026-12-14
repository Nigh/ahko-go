package app

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func themePalette(theme string) cardPalette {
	switch theme {
	case "sakura":
		return cardPalette{background: s.Hex("#fff1f4"), border: s.Hex("#df789a"), hover: s.Hex("#bf1459"), radius: 14}
	case "neon":
		return cardPalette{background: s.Hex("#100d24"), border: s.Hex("#9971ff"), hover: s.Hex("#00eaff"), radius: 16}
	case "cyberpunk":
		return cardPalette{background: s.Hex("#101421"), border: s.Hex("#39e4de"), hover: s.Hex("#f9ef48"), radius: 3}
	case "ice":
		return cardPalette{background: s.Hex("#c5e8fa"), border: s.Hex("#62bce9"), hover: s.Hex("#006cc7"), radius: 11}
	case "starry":
		return cardPalette{background: s.Hex("#111838"), border: s.Hex("#929bea"), hover: s.Hex("#ffe5a4"), radius: 14}
	case "blueprint":
		return cardPalette{background: s.Hex("#074676"), border: s.Hex("#8fe2ff"), hover: s.Hex("#67fff0"), radius: 4}
	case "magical":
		return cardPalette{background: s.Hex("#fae7ff"), border: s.Hex("#d984c5"), hover: s.Hex("#9623c2"), radius: 18}
	case "tarot":
		return cardPalette{background: s.Hex("#261935"), border: s.Hex("#e1b979"), hover: s.Hex("#ffae49"), radius: 10}
	default:
		return cardPalette{background: s.RGB(28, 31, 39), border: s.RGB(116, 126, 144), radius: 12}
	}
}

type artKey struct {
	theme string
	cardPalette
}

const (
	backgroundLayer = iota
	hoverLayer
	frameLayer
	layerCount
)

type themeCanvases struct {
	artKey
	tile, header [layerCount]*ui.Canvas
}

func (a *application) themeArt(tile bool) {
	ui.Show(func() bool { return tile || a.previewTheme.Get() != "simple" }, func() {
		for layer := range layerCount {
			box := ui.Box().IgnoreInput(true).Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0))
			switch layer {
			case backgroundLayer:
				box.Style(s.Dynamic(func() s.Attr {
					alpha := a.previewOpacity.Get() / 100
					return s.Of(s.Opacity(alpha), s.GroupPressed(s.Opacity(alpha*.75)))
				}))
			case hoverLayer:
				// Keep the highlight visible even at minimum background opacity.
				box.Style(s.Opacity(0), s.GroupHover(s.Opacity(1)))
			}
			ui.Watch(func() artKey { return artKey{a.previewTheme.Get(), a.colors.Get()} }, func(key, _ artKey) {
				if a.art.artKey != key {
					a.art = themeCanvases{artKey: key}
				}
				box.Draw(func(p *ui.Painter, bounds ui.Rect) {
					if key.theme == "simple" {
						scale := bounds.W / (2 * cardWidth)
						p.Transform(ui.Matrix{A: scale, D: scale, X: bounds.X, Y: bounds.Y}, func() {
							d := cardArtwork{Painter: p, edge: key.border}
							d.simpleTile(layer, key)
						})
						return
					}
					canvas, height := &a.art.tile[layer], cardHeight
					if !tile {
						canvas, height = &a.art.header[layer], titleHeight
					}
					if *canvas == nil {
						*canvas = ui.NewCanvas(2*cardWidth, 2*height)
						(*canvas).Draw(p, func(cp *ui.Painter) {
							d := cardArtwork{cp, ui.Rect{W: 2 * cardWidth, H: float32(2 * height)}, 2 * key.radius, key.border}
							switch layer {
							case backgroundLayer:
								d.background(key.theme, key.background)
							case hoverLayer:
								d.highlight(key)
							case frameLayer:
								d.drawFrame(key.theme)
								if tile {
									d.shortcutBadge(key)
								}
							}
						})
					}
					p.Image((*canvas).Bitmap(), bounds, ui.FillBox)
				})
			})
		}
	})
}

// Both compositions are 256 units wide. Keep the top-left shortcut, center
// icon and bottom two text lines clear; fold side motifs up on the short header.
type cardArtwork struct {
	*ui.Painter
	ui.Rect
	radius float32
	edge   s.Color
}

// Badge coordinates use the same 2× space as the frame artwork.
func badgeCenter(theme string) float32 {
	if theme == "simple" {
		return 20
	}
	return 30
}

func (d cardArtwork) simpleTile(layer int, key artKey) {
	var path ui.Path
	path.MoveTo(1, 52).CubeTo(1, 46, 6, 42, 12, 44).
		CubeTo(32, 51, 51, 32, 44, 12).CubeTo(42, 6, 46, 1, 52, 1).
		LineTo(231, 1).QuadTo(255, 1, 255, 25).LineTo(255, 231).
		QuadTo(255, 255, 231, 255).LineTo(25, 255).QuadTo(1, 255, 1, 231).Close()
	switch layer {
	case backgroundLayer:
		d.FillPath(&path, key.background)
	case hoverLayer:
		d.ClipPath(&path, func() { d.highlightPath(&path, key.hover) })
	case frameLayer:
		d.StrokePath(&path, 2, d.edge)
		d.shortcutBadge(key)
	}
}

func (d cardArtwork) highlightPath(path *ui.Path, ink s.Color) {
	d.FillPath(path, ink.Alpha(.24))
	d.StrokePath(path, 8, ink)
}

func (d cardArtwork) highlight(key artKey) {
	if path, ok := d.tileOutline(key.theme); ok {
		d.highlightPath(&path, key.hover)
	} else if key.theme == "cyberpunk" {
		path := d.cyberOutline()
		d.highlightPath(&path, key.hover)
	} else {
		r, radius := d.inset(key.theme)
		d.Fill(r, key.hover.Alpha(.24), radius)
		d.Border(r, key.hover, 6, radius)
	}
}

func (d cardArtwork) shortcutBadge(key artKey) {
	var path ui.Path
	ink := d.edge
	switch key.theme {
	case "simple":
		r := badgeCenter(key.theme)
		d.dot(r, r, r, key.background.Mix(ink, .38))
		return
	case "sakura":
		path.MoveTo(-8, -10).CubeTo(-19, -23, -6, -34, 0, -24).
			CubeTo(6, -34, 19, -23, 8, -10).Close()
		for i := range 5 {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / 5)
			u, v := float32(cos), float32(sin)
			d.Transform(ui.Matrix{A: u, B: v, C: -v, D: u, X: 30, Y: 30}, func() {
				d.FillPath(&path, s.Hex("#ffbad3"))
				d.StrokePath(&path, 1.5, ink)
			})
		}
		d.dot(30, 30, 17, s.Hex("#fff1f4"))
		return
	case "neon":
		path.Circle(30, 30, 21)
		ink = s.Hex("#00eaff")
		d.StrokePath(&path, 8, ink.Alpha(.28))
	case "cyberpunk":
		path.MoveTo(17, 7).LineTo(53, 7).LineTo(53, 43).LineTo(43, 53).
			LineTo(7, 53).LineTo(7, 17).Close()
		d.Line(8, 16, 16, 8, 4, s.Hex("#f9ef48"))
	case "ice":
		path.MoveTo(30, 8).LineTo(49, 19).LineTo(49, 41).LineTo(30, 52).
			LineTo(11, 41).LineTo(11, 19).Close()
		ink = s.Hex("#ffffff")
	case "starry":
		path.Circle(30, 30, 21)
		ink = s.Hex("#ffe5a4")
		d.sparkle(50, 9, 8, ink)
		d.sparkle(10, 51, 6, ink)
	case "blueprint":
		path.MoveTo(10, 10).LineTo(50, 10).LineTo(50, 50).LineTo(10, 50).Close()
		for _, v := range [...]float32{10, 50} {
			d.Line(3, v, 57, v, 1, ink)
			d.Line(v, 3, v, 57, 1, ink)
		}
	case "magical":
		path.MoveTo(30, 56).CubeTo(-17, 23, 15, -7, 30, 12).
			CubeTo(45, -7, 77, 23, 30, 56).Close()
		ink = s.Hex("#df9d43")
		d.sparkle(66, 48, 7, ink)
	case "tarot":
		// The lower-right edge and the card cut both follow x+y = constant.
		path.MoveTo(30, 5).LineTo(55, 30).LineTo(30, 55).LineTo(5, 30).Close()
		d.StrokePath(&path, 7, key.background)
		d.StrokePath(&path, 5, ink)
		d.StrokePath(&path, 3, key.background)
	}
	d.FillPath(&path, key.background)
	d.StrokePath(&path, 2, ink)
}

func (d cardArtwork) inset(theme string) (ui.Rect, float32) {
	i := float32(5)
	switch theme {
	case "ice":
		i = 4
	case "neon":
		i = 7
	case "blueprint":
		i = 8
	}
	return ui.Rect{X: i, Y: i, W: d.W - 2*i, H: d.H - 2*i}, max(0, d.radius-i)
}

// The fill clip and border share one silhouette. Headers have no badge.
func (d cardArtwork) tileOutline(theme string) (ui.Path, bool) {
	var p ui.Path
	if d.H != 2*cardHeight {
		return p, false
	}
	switch theme {
	case "ice":
		p.MoveTo(6, 54).LineTo(30, 68).LineTo(62, 49).LineTo(62, 6).
			LineTo(222, 6).LineTo(250, 34).LineTo(250, 216).LineTo(216, 250).
			LineTo(28, 250).LineTo(6, 228)
	case "blueprint":
		p.MoveTo(8, 61).LineTo(61, 61).LineTo(61, 8).LineTo(248, 8).
			LineTo(248, 221).LineTo(221, 248).LineTo(8, 248)
	case "sakura":
		p.MoveTo(5, 77).CubeTo(5, 64, 22, 75, 30, 61).
			CubeTo(45, 76, 74, 55, 61, 40).
			CubeTo(77, 33, 62, 5, 80, 5).LineTo(235, 5).
			QuadTo(251, 5, 251, 21).LineTo(251, 195).
			QuadTo(251, 251, 195, 251).LineTo(21, 251).QuadTo(5, 251, 5, 235)
	case "starry":
		p.MoveTo(5, 116).CubeTo(5, 66, 110, 5, 165, 5).
			LineTo(225, 5).QuadTo(251, 5, 251, 31).LineTo(251, 221).
			QuadTo(251, 251, 221, 251).LineTo(35, 251).QuadTo(5, 251, 5, 221)
	case "magical":
		p.MoveTo(5, 64).CubeTo(5, 46, 11, 55, 30, 68).
			CubeTo(78, 35, 55, 6, 72, 8).
			QuadTo(92, 21, 128, 5).QuadTo(164, 21, 196, 9).
			CubeTo(242, -4, 260, 28, 247, 63).QuadTo(239, 79, 251, 96).
			LineTo(251, 208).QuadTo(251, 248, 209, 248).LineTo(47, 248).
			QuadTo(5, 248, 5, 208)
	case "tarot":
		p.MoveTo(5, 94).LineTo(94, 5).LineTo(230, 5).QuadTo(230, 26, 251, 26).
			LineTo(251, 224).QuadTo(224, 224, 224, 251).LineTo(32, 251).
			QuadTo(32, 224, 5, 224)
	default:
		return p, false
	}
	p.Close()
	return p, true
}

func (d cardArtwork) background(theme string, color s.Color) {
	paint := func() {
		d.Fill(d.Rect, color, 0)
		d.draw(theme)
	}
	if path, ok := d.tileOutline(theme); ok {
		d.ClipPath(&path, paint)
		return
	}
	if theme == "cyberpunk" {
		path := d.cyberOutline()
		d.ClipPath(&path, paint)
		return
	}
	r, radius := d.inset(theme)
	d.Clip(r, radius, paint)
}

func (d cardArtwork) drawFrame(theme string) {
	if path, ok := d.tileOutline(theme); ok {
		switch theme {
		case "ice":
			d.StrokePath(&path, 5, s.Hex("#ffffff"))
		case "magical":
			d.StrokePath(&path, 6, s.Hex("#fffdf0"))
			d.edge = s.Hex("#df9d43")
		case "tarot":
			d.Transform(ui.Matrix{A: .95, D: .95, X: 6.4, Y: 6.4}, func() {
				d.StrokePath(&path, 1, d.edge.Alpha(.75))
			})
			for _, y := range [...]float32{9, 247} {
				d.dot(128, y, 9, s.Hex("#261935"))
				d.sparkle(128, y, 9, d.edge)
			}
		}
		d.StrokePath(&path, 2, d.edge)
		return
	}
	r, radius := d.inset(theme)
	switch theme {
	case "sakura":
		d.Border(r, d.edge.Alpha(.7), 1.5, radius)
	case "neon":
		d.neon()
	case "cyberpunk":
		d.cyberFrame()
	case "ice":
		d.Border(r, s.Hex("#ffffff"), 2, radius)
		d.frame(8, 1, d.edge.Alpha(.64))
	case "starry":
		d.Border(r, d.edge.Alpha(.8), 1.5, radius)
	case "blueprint":
		d.Border(r, d.edge, 1.5, radius)
	case "magical":
		d.Border(r, s.Hex("#fffdf0"), 3, radius)
		d.frame(9, 1.5, s.Hex("#df9d43"))
	case "tarot":
		d.Border(r, d.edge, 2, radius)
		d.frame(11, 1, d.edge.Alpha(.75))
		for _, y := range [...]float32{9, d.H - 9} {
			d.dot(128, y, 8, s.Hex("#261935"))
			d.sparkle(128, y, 9, d.edge)
			d.dot(112, y, 2, d.edge)
			d.dot(144, y, 2, d.edge)
		}
	}
}

func (d cardArtwork) draw(theme string) {
	switch theme {
	case "sakura":
		d.sakura()
	case "neon":
		d.halo(0, d.H*.72, 142, s.Hex("#00eaff").Alpha(.24))
		d.halo(d.W, d.H*.17, 145, s.Hex("#ff36cf").Alpha(.32))
	case "cyberpunk":
		d.cyberpunk()
	case "ice":
		d.ice()
	case "starry":
		d.starry()
	case "blueprint":
		d.blueprint()
	case "magical":
		d.magical()
	case "tarot":
		d.tarot()
	}
}

func (d cardArtwork) frame(inset, width float32, ink s.Color) {
	r := ui.Rect{X: inset, Y: inset, W: d.W - 2*inset, H: d.H - 2*inset}
	d.Border(r, ink, width, max(0, d.radius-inset))
}

func (d cardArtwork) halo(x, y, r float32, ink s.Color) {
	d.FillRadialGradient(d.Rect, ui.RadialGradient{
		Center: ui.Point{X: x / d.W, Y: y / d.H}, Radius: r,
		Stops: []ui.GradientStop{{Color: ink}, {Color: ink.Alpha(0), At: 1}},
	}, 0)
}

func (d cardArtwork) dot(x, y, r float32, ink s.Color) {
	d.Fill(ui.Rect{X: x - r, Y: y - r, W: 2 * r, H: 2 * r}, ink, r)
}

func (d cardArtwork) sparkle(x, y, r float32, ink s.Color) {
	var star ui.Path
	star.MoveTo(x, y-r).QuadTo(x, y, x+r*.75, y).QuadTo(x, y, x, y+r).
		QuadTo(x, y, x-r*.75, y).QuadTo(x, y, x, y-r).Close()
	d.FillPath(&star, ink)
}

func (d cardArtwork) crescent(x, y, r float32, ink s.Color) {
	var moon ui.Path
	moon.MoveTo(x+.35*r, y-r).CubeTo(x-1.5*r, y-.9*r, x-1.1*r, y+1.7*r, x+.85*r, y+.55*r).
		CubeTo(x-.2*r, y+.65*r, x-.45*r, y-.55*r, x+.35*r, y-r).Close()
	d.FillPath(&moon, ink)
	d.sparkle(x+.6*r, y-.32*r, r*.34, ink)
}

func (d cardArtwork) sakura() {
	d.FillGradient(d.Rect, ui.LinearGradient{From: s.Hex("#ffacc7ad"), To: s.Hex("#fffdf4ab"), Angle: 210}, 0)
	y := min(d.H-22, 134)
	var path ui.Path
	path.MoveTo(258, 68).QuadTo(230, 13, 170, 10).MoveTo(234, 35).QuadTo(225, 15, 230, 0).
		MoveTo(-2, y+23).QuadTo(16, y-1, 52, y-6)
	d.StrokePath(&path, 3, s.Hex("#94475dc2"))
	path.Reset().MoveTo(0, 0).CubeTo(-7, -4, -10, -19, -2, -16).LineTo(0, -13).
		LineTo(2, -16).CubeTo(10, -19, 7, -4, 0, 0).Close()
	petal := ui.LinearGradient{From: s.Hex("#fffdf8"), To: s.Hex("#ff91b5"), Angle: 180}
	blossom := func(x, y, scale float32) {
		for i := range 5 {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / 5)
			a, b := scale*float32(cos), scale*float32(sin)
			d.Transform(ui.Matrix{A: a, B: b, C: -b, D: a, X: x, Y: y}, func() {
				d.FillPathGradient(&path, petal)
				d.StrokePath(&path, 1.2, d.edge)
				d.dot(0, -5, 1, s.Hex("#a64261"))
			})
		}
		d.dot(x, y, 3*scale, s.Hex("#ffda78"))
	}
	blossom(188, 13, .59)
	blossom(219, 23, 1.12)
	blossom(242, 47, .73)
	blossom(20, y, .9)
	blossom(42, y-5, .5)
	path.Reset().MoveTo(14, y-17).QuadTo(30, y-16, 28, y-29).QuadTo(16, y-30, 14, y-17).
		MoveTo(216, 51).QuadTo(204, 54, 205, 63).QuadTo(219, 62, 216, 51)
	d.FillPath(&path, d.edge.Alpha(.63))
}

func (d cardArtwork) neon() {
	cyan, pink := s.Hex("#00eaff"), s.Hex("#ff36cf")
	r, radius := d.inset("neon")
	d.InsetShadow(r, radius, 0, 0, 26, 3, d.edge.Alpha(.55))
	var tube ui.Path
	light := func(color s.Color) {
		d.StrokePath(&tube, 14, color.Alpha(.15))
		d.StrokePath(&tube, 8, color.Alpha(.3))
		d.StrokePath(&tube, 4, color)
		d.StrokePath(&tube, 1.5, s.Hex("#fffaff"))
	}
	tube.MoveTo(149, 7)
	if d.H == 2*cardHeight {
		tube.LineTo(72, 7).LineTo(59, 20).MoveTo(20, 59).LineTo(7, 72)
	} else {
		tube.LineTo(32, 7).QuadTo(7, 7, 7, 32)
	}
	tube.LineTo(7, d.H-32).
		QuadTo(7, d.H-7, 32, d.H-7).LineTo(90, d.H-7)
	light(cyan)
	tube.Reset().MoveTo(167, 7).LineTo(224, 7).QuadTo(249, 7, 249, 32).LineTo(249, d.H-32).
		QuadTo(249, d.H-7, 224, d.H-7).LineTo(108, d.H-7).
		MoveTo(224, 20).LineTo(210, 42).MoveTo(236, 24).LineTo(222, 46)
	light(pink)
}

func (d cardArtwork) cyberOutline() ui.Path {
	var path ui.Path
	if d.H == 2*cardHeight {
		path.MoveTo(5, 63).LineTo(46, 63).LineTo(63, 46).LineTo(63, 5)
	} else {
		path.MoveTo(5, 5)
	}
	path.LineTo(126, 5).LineTo(133, 12).LineTo(177, 12).LineTo(184, 5).
		LineTo(225, 5).LineTo(251, 31).LineTo(251, d.H-5).LineTo(27, d.H-5).LineTo(5, d.H-27).Close()
	return path
}

func (d cardArtwork) cyberFrame() {
	acid, pink := s.Hex("#f9ef48"), s.Hex("#ff347a")
	path := d.cyberOutline()
	d.StrokePath(&path, 2, d.edge)
	path.Reset().MoveTo(211, 6).LineTo(225, 6).LineTo(250, 31).LineTo(250, 46).
		MoveTo(6, d.H-44).LineTo(6, d.H-27).LineTo(27, d.H-6).LineTo(49, d.H-6)
	d.StrokePath(&path, 5, pink)
	path.Reset().Cap(ui.ButtCap)
	for x := float32(72); x < 112; x += 10 {
		path.MoveTo(x, 5).LineTo(x-7, 16)
	}
	d.StrokePath(&path, 6, acid)
}

func (d cardArtwork) cyberpunk() {
	acid, pink := s.Hex("#f9ef48"), s.Hex("#ff347a")
	for y := float32(3); y < d.H; y += 7 {
		d.Line(0, y, d.W, y, 1, d.edge.Alpha(.11))
	}
	for i := range 19 {
		x, y := float32(201+i*31%43), float32(25+i*37%int(min(d.H-35, 115)))
		d.Line(x, y, x+float32(3+i*7%22), y, float32(1+i%3), pink.Alpha(.65))
		d.Line(x-4, y+2, x+7, y+2, 2, d.edge.Alpha(.58))
	}
	d.Text(d.ShapeText("0xF//", s.FontSize(12), 0), 207, 37, acid)
}

func (d cardArtwork) ice() {
	d.FillGradient(d.Rect, ui.LinearGradient{From: s.Hex("#f5ffffb0"), To: s.Hex("#669ae577"), Angle: 135}, 0)
	white := s.Hex("#ffffff")
	var path ui.Path
	path.MoveTo(0, 0).LineTo(142, 0).LineTo(0, d.H*.75).Close().
		MoveTo(157, 0).LineTo(256, d.H*.64).LineTo(256, 0).Close().
		MoveTo(256, d.H).LineTo(93, d.H).LineTo(256, d.H*.52).Close()
	d.FillPath(&path, white.Alpha(.31))
	d.InsetShadow(d.Rect, d.radius, 0, 0, 24, 5, white.Alpha(.9))
	flake := func(x, y, r float32) {
		path.Reset()
		for i := range 6 {
			sin, cos := math.Sincos(math.Pi * float64(i) / 3)
			u, v := float32(sin)*r, float32(cos)*r
			path.MoveTo(x, y).LineTo(x+u, y+v).
				MoveTo(x+.8*u-.21*v, y+.8*v+.21*u).LineTo(x+.54*u, y+.54*v).
				LineTo(x+.8*u+.21*v, y+.8*v-.21*u)
		}
		d.StrokePath(&path, r*.17, d.edge)
		d.StrokePath(&path, r*.09, white)
		d.dot(x, y, r*.15, white)
	}
	flake(220, 35, 29)
	flake(24, min(d.H-28, 112), 17)
	d.sparkle(182, 21, 9, white)
	d.sparkle(47, min(d.H-51, 90), 7, d.edge)
}

func (d cardArtwork) starry() {
	d.halo(200, 40, 155, s.Hex("#8253df80"))
	d.halo(33, d.H*.69, 110, s.Hex("#2569b481"))
	gold := s.Hex("#ffe5a4")
	for i := range 56 {
		x, y := float32(9+i*73%238), float32(9+i*i*17%int(d.H-18))
		d.dot(x, y, .75+float32(i%3)*.25, s.Hex("#c0dfff").Alpha(.2+float32(i%5)*.12))
	}
	d.crescent(220, 34, 21, gold)
	var path ui.Path
	y := min(d.H-14, 149)
	path.MoveTo(32, y).LineTo(17, y-17).LineTo(35, y-31).LineTo(23, y-43)
	d.StrokePath(&path, 1.5, d.edge)
	for _, pt := range [...]ui.Point{{X: 32, Y: y}, {X: 17, Y: y - 17}, {X: 35, Y: y - 31}, {X: 23, Y: y - 43}} {
		d.sparkle(pt.X, pt.Y, 6, gold)
	}
	path.Reset().MoveTo(158, 2).LineTo(94, 17)
	d.StrokePathGradient(&path, 2, ui.LinearGradient{From: s.Hex("#edffff"), To: d.edge.Alpha(0), Angle: 90})
	d.sparkle(94, 17, 6, gold)
}

func (d cardArtwork) blueprint() {
	for i := float32(8); i < d.W; i += 12 {
		ink := d.edge.Alpha(.18)
		if int(i-8)%48 == 0 {
			ink = d.edge.Alpha(.36)
		}
		d.Line(i, 8, i, d.H-8, 1, ink)
		if i < d.H-8 {
			d.Line(8, i, d.W-8, i, 1, ink)
		}
	}
	var path ui.Path
	path.MoveTo(57, 18).LineTo(190, 18).MoveTo(57, 11).LineTo(57, 25).MoveTo(190, 11).LineTo(190, 25).
		MoveTo(64, 14).LineTo(57, 18).LineTo(64, 22).MoveTo(183, 14).LineTo(190, 18).LineTo(183, 22)
	d.StrokePath(&path, 1.5, d.edge)
	path.Reset().Circle(222, 38, 17).Circle(222, 38, 8).
		MoveTo(198, 38).LineTo(246, 38).MoveTo(222, 14).LineTo(222, 62)
	d.StrokePath(&path, 1.5, d.edge)
	y := min(d.H-17, 142)
	path.Reset()
	for x := float32(13); x <= 34; x += 7 {
		path.MoveTo(x, y).LineTo(x+14, y-25)
	}
	d.StrokePath(&path, 2.5, d.edge.Alpha(.75))
	if d.H > 100 {
		d.Text(d.ShapeText("Ø 17", s.FontSize(13), 0), 209, 65, d.edge)
	}
}

func (d cardArtwork) magical() {
	d.FillGradient(d.Rect, ui.LinearGradient{From: s.Hex("#b8a2ff9f"), To: s.Hex("#ffc6dfc9"), Angle: 135}, 0)
	d.halo(225, 33, 116, s.Hex("#fffcdfdd"))
	gold, white := s.Hex("#df9d43"), s.Hex("#fffdf0")
	var path ui.Path
	path.MoveTo(218, 36).CubeTo(181, 0, 179, 58, 218, 39).
		CubeTo(255, 58, 255, 0, 218, 36).Close().
		MoveTo(218, 38).LineTo(201, 61).LineTo(211, 58).LineTo(216, 64).LineTo(218, 44).
		LineTo(223, 64).LineTo(227, 58).LineTo(237, 61).Close()
	d.FillPathGradient(&path, ui.LinearGradient{From: s.Hex("#ffb3df"), To: s.Hex("#c76bc5"), Angle: 160})
	d.StrokePath(&path, 2, white)
	path.Reset().MoveTo(218, 46).CubeTo(196, 31, 211, 21, 218, 29).CubeTo(225, 21, 240, 31, 218, 46).Close()
	d.FillPathGradient(&path, ui.LinearGradient{From: s.Hex("#fff397"), To: s.Hex("#ff518b"), Angle: 145})
	d.StrokePath(&path, 2.5, white)
	y := min(d.H-28, 115)
	d.sparkle(25, y, 15, gold)
	d.sparkle(25, y, 8, white)
	d.sparkle(44, y-19, 9, white)
	d.sparkle(178, 19, 8, gold)
	d.sparkle(74, d.H-8, 7, d.edge)
	d.sparkle(182, d.H-8, 7, d.edge)
}

func (d cardArtwork) tarot() {
	d.halo(124, d.H*.38, 135, s.Hex("#86509777"))
	var path ui.Path
	path.MoveTo(9, d.H*.8).QuadTo(128, -d.H*.6, 247, d.H*.8).
		MoveTo(9, d.H*.9).QuadTo(128, -d.H*.7, 247, d.H*.9)
	d.StrokePath(&path, 1.5, d.edge.Alpha(.2))
	path.Reset().Circle(214, 41, 11).Circle(214, 41, 14)
	for i := range 20 {
		sin, cos := math.Sincos(math.Pi * float64(i) / 10)
		u, v := float32(sin), float32(cos)
		r := float32(20 + 5*(i%2))
		path.MoveTo(214+16*u, 41+16*v).LineTo(214+r*u, 41+r*v)
	}
	d.StrokePath(&path, 1.7, d.edge)
	d.sparkle(214, 41, 8, d.edge)
	d.crescent(34, min(d.H-35, 121), 16, d.edge)
}
