package main

import (
	"image/color"

	"github.com/crazy3lf/colorconv"
)

const (
	// sizes in px
	NEURON_SIZE        = 20
	NEURON_BORDER_SIZE = 2

	GRID_MARGIN_LEFT = 10
	GRID_MARGIN_TOP  = 20
	GRID_DISTANCE_X  = 30
	GRID_DISTANCE_Y  = 30
)

type ColorHueSaturation struct {
	H float64
	S float64
}

func (hs ColorHueSaturation) toColor(volume float64) (color.Color, error) {
	return colorconv.HSVToColor(hs.H, hs.S, volume)
}

var (
	HS_EXCITATORY = ColorHueSaturation{
		H: 80,
		S: 0.50,
	}

	HS_INHIBITORY = ColorHueSaturation{
		H: 205,
		S: 0.50,
	}

	HS_REINFORCING = ColorHueSaturation{
		H: 60,
		S: 0.50,
	}

	COLOR_NEURON_BORDER = color.RGBA{
		102,
		102,
		102,
		255,
	}
)
