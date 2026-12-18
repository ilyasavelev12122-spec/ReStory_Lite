package main

import (
	"fmt"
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

type Part struct {
	Name    string
	X, Y    float64
	W, H    float64
	Color   color.RGBA
	Placed  bool
	Enabled bool
}

type Game struct {
	Parts   []Part
	Cursor  int
	Done    bool
	Message string
}

func NewGame() *Game {
	g := &Game{}
	g.Parts = []Part{
		{Name: "Корпус", X: 300, Y: 140, W: 360, H: 300, Color: color.RGBA{70, 74, 86, 255}},
		{Name: "Экран", X: 360, Y: 190, W: 240, H: 160, Color: color.RGBA{15, 20, 30, 255}},
		{Name: "Плата", X: 320, Y: 170, W: 320, H: 200, Color: color.RGBA{20, 90, 40, 255}},
		{Name: "Аккумулятор", X: 330, Y: 390, W: 150, H: 30, Color: color.RGBA{40, 40, 120, 255}},
		{Name: "D-pad", X: 140, Y: 250, W: 100, H: 100, Color: color.RGBA{30, 30, 35, 255}},
		{Name: "Кнопки", X: 720, Y: 250, W: 100, H: 100, Color: color.RGBA{30, 30, 35, 255}},
	}
	g.Cursor = 0
	g.Message = "Соберите PortableStation: нажмите на деталь справа"
	return g
}

func (g *Game) Update() error {
	if g.Done {
		return nil
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		// деталь в панели справа
		ix, iy := 700, 60+g.Cursor*60
		if mx >= ix && mx <= ix+200 && my >= iy && my <= iy+45 {
			if g.Cursor < len(g.Parts) {
				g.Parts[g.Cursor].Placed = true
				g.Parts[g.Cursor].Enabled = true
				g.Cursor++
				if g.Cursor >= len(g.Parts) {
					g.Done = true
					g.Message = "PortableStation собрана!"
				}
			}
		}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{25, 27, 34, 255})

	// Верстак
	ebitenutil.DrawRect(screen, 0, 380, ScreenW, ScreenH-380, color.RGBA{64, 51, 38, 255})

	// Панель деталей справа
	ebitenutil.DebugPrintAt(screen, "Детали:", 700, 25)
	for i, p := range g.Parts {
		if i < g.Cursor {
			continue
		}
		x, y := 700, 60+i*60
		ebitenutil.DrawRect(screen, float64(x), float64(y), 200, 45, color.RGBA{45, 48, 58, 255})
		ebitenutil.DebugPrintAt(screen, p.Name, x+10, y+15)
	}

	// Собираемая консоль
	for _, p := range g.Parts {
		if p.Enabled {
			c := p.Color
			if p.Name == "Корпус" {
				ebitenutil.DrawRect(screen, p.X, p.Y, p.W, p.H, c)
				ebitenutil.DrawRect(screen, p.X+10, p.Y+10, p.W-20, p.H-20, color.RGBA{35, 38, 45, 255})
			} else if p.Name == "Экран" {
				ebitenutil.DrawRect(screen, p.X, p.Y, p.W, p.H, c)
			} else if p.Name == "Плата" {
				ebitenutil.DrawRect(screen, p.X, p.Y, p.W, p.H, c)
			} else if p.Name == "Аккумулятор" {
				ebitenutil.DrawRect(screen, p.X, p.Y, p.W, p.H, c)
			} else if p.Name == "D-pad" {
				ebitenutil.DrawCircle(screen, p.X+p.W/2, p.Y+p.H/2, 30, c)
				ebitenutil.DrawRect(screen, p.X+p.W/2-8, p.Y+p.H/2-8, 16, 16, color.RGBA{90, 90, 100, 255})
			} else if p.Name == "Кнопки" {
				ebitenutil.DrawCircle(screen, p.X+p.W/2, p.Y+p.H/2, 30, c)
				ebitenutil.DrawRect(screen, p.X+p.W/2-8, p.Y+p.H/2-8, 16, 16, color.RGBA{90, 90, 100, 255})
			}
		}
	}

	// HUD
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Собрано: %d/%d", g.Cursor, len(g.Parts)), 20, 20)
	ebitenutil.DebugPrintAt(screen, g.Message, 20, 50)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenW, ScreenH
}

func main() {
	ebiten.SetWindowSize(ScreenW, ScreenH)
	ebiten.SetWindowTitle("ReStoryLite — демка сборки PSP")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
