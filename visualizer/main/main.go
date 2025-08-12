package main

import (
	"fmt"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/winogrona/fowleri/neurons"
)

type Game struct {
	network *neurons.Network

	zoom float32
}

func newGame() *Game {
	network := neurons.NewNetwork()
	network.PopulateRandomly(30, 30)

	game := Game{
		network: network,
		zoom:    1,
	}
	return &game
}

func (g *Game) Update() error {

	_, wheelY := ebiten.Wheel()
	if wheelY != 0 {
		g.zoom *= float32(math.Pow(1.1, wheelY))
	}
	return nil
}

func DrawNeuron(g *Game, dst *ebiten.Image, neuron *neurons.Neuron, posx float32, posy float32) error {
	var color color.Color
	var err error

	switch neuron.NeuronType {
	case neurons.NeuronTypeExcitatory:
		color, err = HS_EXCITATORY.toColor(1)
	case neurons.NeuronTypeReinforcing:
		color, err = HS_INHIBITORY.toColor(1)
	case neurons.NeuronTypeInhibitory:
		color, err = HS_REINFORCING.toColor(1)
	default:
		return fmt.Errorf("unknown neuron type: '%v'", neuron.NeuronType.String())
	}

	if err != nil {
		return fmt.Errorf("couldn't convert color: %w", err)
	}

	vector.DrawFilledRect(dst, posx, posy, NEURON_SIZE*g.zoom, NEURON_SIZE*g.zoom, color, true)
	// vector.DrawFilledRect(dst, posx, posy, NEURON_SIZE+10, NEURON_SIZE+10, color.RGBA(255, 0, 0, 255), true)
	vector.StrokeRect(dst, posx, posy, NEURON_SIZE*g.zoom, NEURON_SIZE*g.zoom, NEURON_BORDER_SIZE*g.zoom, COLOR_NEURON_BORDER, true)

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, "fowleri")

	for y := range g.network.Neurons {
		for x := range g.network.Neurons[y] {
			neuron := &g.network.Neurons[y][x]

			posx := (float32(GRID_MARGIN_LEFT) + (NEURON_SIZE+GRID_DISTANCE_X)*float32(x)) * g.zoom
			posy := (float32(GRID_MARGIN_TOP) + (NEURON_SIZE+GRID_DISTANCE_Y)*float32(y)) * g.zoom

			err := DrawNeuron(g, screen, neuron, posx, posy)
			if err != nil {
				panic(fmt.Sprintf("failed to draw a neuron: %v", err))
			}
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return outsideWidth, outsideHeight
}

func main() {
	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle("fowleri")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(newGame()); err != nil {
		log.Fatal(err)
	}
}
