package main

import (
	"fmt"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Neuron struct {
	X, Y      float64
	ID        int
	Potential float64
}

type Game struct {
	neurons                []*Neuron
	cameraX, cameraY       float64
	zoom                   float64
	selectedNeuron         *Neuron
	lastMouseX, lastMouseY int
}

func NewGame() *Game {
	g := &Game{
		zoom: 1.0,
	}

	// Create hex grid of neurons for demo
	rows := 10
	cols := 10
	spacing := 40.0
	hexH := math.Sqrt(3) * spacing / 2

	id := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			x := float64(col) * spacing
			if row%2 == 1 {
				x += spacing / 2
			}
			y := float64(row) * hexH
			g.neurons = append(g.neurons, &Neuron{
				X:  x,
				Y:  y,
				ID: id,
			})
			id++
		}
	}

	return g
}

func (g *Game) Update() error {
	// Mouse wheel zoom with mouse-centered focus
	mouseX, mouseY := ebiten.CursorPosition()
	worldXBefore := (float64(mouseX)/g.zoom - g.cameraX)
	worldYBefore := (float64(mouseY)/g.zoom - g.cameraY)

	_, wheelY := ebiten.Wheel()
	if wheelY != 0 {
		g.zoom *= math.Pow(1.1, wheelY)
		if g.zoom < 0.1 {
			g.zoom = 0.1
		}
		// Adjust camera so mouse position stays fixed
		worldXAfter := (float64(mouseX)/g.zoom - g.cameraX)
		worldYAfter := (float64(mouseY)/g.zoom - g.cameraY)
		g.cameraX += worldXAfter - worldXBefore
		g.cameraY += worldYAfter - worldYBefore

		// Clamp so it doesn't go wild if zoom is tiny
		if g.zoom < 0.1 {
			g.zoom = 0.1
		}
	}

	// Middle mouse drag for panning
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle) {
		dx := mouseX - g.lastMouseX
		dy := mouseY - g.lastMouseY
		g.cameraX += float64(dx) / g.zoom
		g.cameraY += float64(dy) / g.zoom
	}
	g.lastMouseX, g.lastMouseY = mouseX, mouseY

	// Left click for selecting neuron
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		worldX := (float64(mouseX)/g.zoom - g.cameraX)
		worldY := (float64(mouseY)/g.zoom - g.cameraY)
		g.selectedNeuron = g.findNearestNeuron(worldX, worldY)
	}

	return nil
}

func (g *Game) findNearestNeuron(x, y float64) *Neuron {
	var nearest *Neuron
	minDist := 999999.0
	for _, n := range g.neurons {
		dx := n.X - x
		dy := n.Y - y
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist < 15 && dist < minDist { // 15px radius
			minDist = dist
			nearest = n
		}
	}
	return nearest
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{20, 20, 20, 255})

	// Draw connections
	for _, n := range g.neurons {
		for _, m := range g.neurons {
			dx := m.X - n.X
			dy := m.Y - n.Y
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist > 0 && dist < 45 {
				ebitenutil.DrawLine(screen,
					(n.X+g.cameraX)*g.zoom, (n.Y+g.cameraY)*g.zoom,
					(m.X+g.cameraX)*g.zoom, (m.Y+g.cameraY)*g.zoom,
					color.RGBA{50, 50, 50, 255})
			}
		}
	}

	// Draw neurons
	for _, n := range g.neurons {
		c := color.RGBA{200, 200, 200, 255}
		if g.selectedNeuron == n {
			c = color.RGBA{255, 100, 100, 255}
		}
		ebitenutil.DrawCircle(screen,
			(n.X+g.cameraX)*g.zoom, (n.Y+g.cameraY)*g.zoom,
			8*g.zoom, c)
	}

	// Info panel
	if g.selectedNeuron != nil {
		info := fmt.Sprintf("Neuron ID: %d\nPotential: %.2f",
			g.selectedNeuron.ID, g.selectedNeuron.Potential)
		ebitenutil.DebugPrintAt(screen, info, 10, 10)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return outsideWidth, outsideHeight
}

func main() {
	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle("SNN Visualizer — одно здоровье edition")
	game := NewGame()
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
