package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	ScreenW = 960
	ScreenH = 540
)

type Screw struct {
	X, Y, R float64
	Removed bool
}

type Game struct {
	Screws  []Screw
	Removed int
	State   string
}

func NewGame() *Game {
	return &Game{
		Screws: []Screw{
			{X: 360, Y: 200, R: 16},
			{X: 600, Y: 200, R: 16},
			{X: 360, Y: 380, R: 16},
			{X: 600, Y: 380, R: 16},
		},
		Removed: 0,
		State:   "disassemble",
	}
}

func (g *Game) Update() error {
	if g.State != "disassemble" {
		return nil
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		for i := range g.Screws {
			s := &g.Screws[i]
			if s.Removed {
				continue
			}
			dx := float64(mx) - s.X
			dy := float64(my) - s.Y
			if dx*dx+dy*dy <= s.R*s.R {
				s.Removed = true
				g.Removed++
				if g.Removed == len(g.Screws) {
					g.State = "open"
				}
				break
			}
		}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// фон
	screen.Fill(color.RGBA{30, 33, 41, 255})

	// верстак
	ebitenutil.DrawRect(screen, 0, 360, ScreenW, ScreenH-360, color.RGBA{64, 51, 38, 255})

	// корпус PortableStation
	ebitenutil.DrawRect(screen, 300, 140, 360, 300, color.RGBA{89, 94, 107, 255})
	ebitenutil.DrawRect(screen, 310, 150, 340, 280, color.RGBA{35, 38, 45, 255})

	// экран
	ebitenutil.DrawRect(screen, 360, 190, 240, 160, color.RGBA{15, 20, 30, 255})

	// винты
	for _, s := range g.Screws {
		if !s.Removed {
			ebitenutil.DrawCircle(screen, s.X, s.Y, s.R, color.RGBA{191, 191, 204, 255})
			ebitenutil.DrawRect(screen, s.X-8, s.Y-2, 16, 4, color.RGBA{76, 76, 89, 255})
			ebitenutil.DrawRect(screen, s.X-2, s.Y-8, 4, 16, color.RGBA{76, 76, 89, 255})
		} else {
			ebitenutil.DrawCircle(screen, s.X, s.Y, s.R, color.RGBA{38, 38, 46, 255})
		}
	}

	// HUD
	ebitenutil.DebugPrintAt(screen, "Винты: "+itoa(g.Removed)+"/4", 20, 20)
	if g.State == "disassemble" {
		ebitenutil.DebugPrintAt(screen, "Тапай по винтам, чтобы открутить", 20, 50)
	} else {
		ebitenutil.DebugPrintAt(screen, "Крышка снята! Дальше — чистка", 20, 50)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenW, ScreenH
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func main() {
	ebiten.SetWindowSize(ScreenW, ScreenH)
	ebiten.SetWindowTitle("ReStoryLite")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
