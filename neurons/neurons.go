package neurons

import (
	"log"
	"math"
	"math/rand/v2"
	"os"
	"sync"
	"sync/atomic"

	"github.com/winogrona/fowleri/atomicfloat"
)

const (
	THRESHOLD float64 = 1.0

	EXCITATORY_DELTA float64 = 0.3
	INHIBITORY_DELTA float64 = 0.3

	DEFAULT_LEARNING_RATE float64 = 0.05

	WEIGHT_MIN float64 = 0.5
	WEIGHT_MAX float64 = 1.5

	REINFORCEMENT_FACTOR_DECAY_RATE float64 = 0.03 // per tick
	REINFORCEMENT_FACTOR_DELTA      float64 = 0.15

	REFRACTORY_PERIOD uint64 = 10 // ticks
)

var logger = log.New(os.Stdout, "[fowleri/neurons] ", log.LstdFlags)

func SetLogger(l *log.Logger) {
	logger = l
}

type Network struct {
	LearningRate float64
	Neurons      [][]Neuron

	Timer uint64
}

func NewNetwork() *Network {
	return &Network{
		LearningRate: DEFAULT_LEARNING_RATE,
		Timer:        0,
	}
}

func (network *Network) PopulateRandomly(size_x uint64, size_y uint64) {
	for y := range size_y {
		new_row := make([]Neuron, 0, size_x)
		for x := range size_x {
			new_row = append(new_row, NewNeuron(network, RandomNeuronType(), x, y))
		}
		network.Neurons = append(network.Neurons, new_row)
	}

	logger.Printf("populated a network with %v rows and %v columns\n", size_x, size_y)
}

func (network *Network) ticksPassedSince(tick uint64) uint64 {
	return network.Timer - tick
}

func (network *Network) tickNow() uint64 {
	return network.Timer
}

type Output struct {
	Weight atomicfloat.Float64
	*Neuron
}

func newOutput(weight *float64, neuron *Neuron) *Output {
	res := Output{
		Neuron: neuron,
	}
	res.Weight.Store(*weight)
	return &res
}

type Input struct {
	Weight atomicfloat.Float64
	*Neuron
}

func newInput(weight *float64, neuron *Neuron) *Input {
	res := Input{
		Neuron: neuron,
	}

	res.Weight.Store(*weight)
	return &res
}

type NeuronType uint8

const (
	NeuronTypeExcitatory NeuronType = iota
	NeuronTypeInhibitory
	NeuronTypeReinforcing
)

var NeuronTypes = []NeuronType{
	NeuronTypeExcitatory,
	NeuronTypeInhibitory,
	NeuronTypeReinforcing,
}

func RandomNeuronType() NeuronType {
	return NeuronTypes[rand.IntN(len(NeuronTypes))]
}

var neuronTypeNames = map[NeuronType]string{
	NeuronTypeExcitatory:  "Excitatory",
	NeuronTypeInhibitory:  "Inhibitory",
	NeuronTypeReinforcing: "Reinforcing",
}

func (t NeuronType) String() string {
	return neuronTypeNames[t]
}

type Neuron struct {
	NeuronType NeuronType
	network    *Network

	Posx uint64
	Posy uint64

	ActionPotential atomicfloat.Float64
	Reinforcement   atomicfloat.Float64

	LastFiredTick                atomic.Uint64
	TicksSincePrevious           atomic.Uint64
	ReinforcementLastUpdatedTick atomic.Uint64

	outputs []*Output
	inputs  []*Input
}

func NewNeuron(network *Network, ntype NeuronType, posx, posy uint64) Neuron {
	return Neuron{
		network:    network,
		Posx:       posx,
		Posy:       posy,
		NeuronType: ntype,
	}
}

func (network *Network) NewNeuron(ntype NeuronType, posx, posy uint64) Neuron {
	return NewNeuron(network, ntype, posx, posy)
}

func (neuron *Neuron) UpdateReinforcement() float64 {
	delta := neuron.network.ticksPassedSince(uint64(neuron.ReinforcementLastUpdatedTick.Load()))
	new_value := neuron.Reinforcement.Load() - float64(delta)*REINFORCEMENT_FACTOR_DECAY_RATE

	if new_value < 0 {
		neuron.Reinforcement.Store(0)
	} else {
		neuron.Reinforcement.Store(new_value)
	}

	return new_value
}

func (neuron *Neuron) inRefractoryPeriod() bool {
	return neuron.network.ticksPassedSince(neuron.LastFiredTick.Load()) < REFRACTORY_PERIOD
}

func (neuron *Neuron) Excite(weight float64) {
	if neuron.inRefractoryPeriod() {
		return
	}

	neuron.ActionPotential.Store(neuron.ActionPotential.Load() + weight*EXCITATORY_DELTA)
}

func (neuron *Neuron) Inhibit(weight float64) {
	if neuron.inRefractoryPeriod() {
		return
	}

	neuron.ActionPotential.Store(neuron.ActionPotential.Load() - weight*INHIBITORY_DELTA)
	if neuron.ActionPotential.Load() < 0 {
		neuron.ActionPotential.Store(0)
	}
}

func scaleReinforcement(current float64, weight float64) float64 {
	return weight * REINFORCEMENT_FACTOR_DELTA * (math.Pow(-current, 1.0/3.0) + 1)
}

func (neuron *Neuron) Reinforce(weight float64) {
	var reinforcement = neuron.UpdateReinforcement()
	neuron.Reinforcement.Store(reinforcement + scaleReinforcement(reinforcement, weight))
}

func (neuron *Neuron) firingThresholdReached() bool {
	return neuron.ActionPotential.Load() >= THRESHOLD
}

func (neuron *Neuron) RecalculateWeight(input *Input) float64 {
	weight := input.Weight.Load()
	proximity := neuron.network.ticksPassedSince(input.LastFiredTick.Load())

	half := neuron.TicksSincePrevious.Load() / 2

	neuron.UpdateReinforcement()

	// #======_=====#======_====*=#
	// Likely BEFORE, > half, LTD

	// #======_=====#====*_======#
	// Likely AFTER, < half, LTP

	var scaled float64

	if proximity < half { // LTP
		val := float64(proximity) / float64(half)
		scaled = math.Pow(val, 5-5*neuron.Reinforcement.Load())

	} else {
		val := float64(proximity-half) / float64(half)
		scaled = -math.Pow(val, 5)
	}

	return math.Max(WEIGHT_MIN, math.Min(weight+scaled*neuron.network.LearningRate, WEIGHT_MAX))
}

func (neuron *Neuron) Fire() {
	for _, output := range neuron.outputs {
		switch neuron.NeuronType {
		case NeuronTypeExcitatory:
			output.Excite(output.Weight.Load())
		case NeuronTypeInhibitory:
			output.Inhibit(output.Weight.Load())
		case NeuronTypeReinforcing:
			output.Reinforce(output.Weight.Load())
		}
	}

	// Recalculate weights

	for i := range neuron.inputs {
		new_weight := neuron.RecalculateWeight(neuron.inputs[i])
		neuron.inputs[i].Weight.Store(new_weight)
	}

	now := neuron.network.tickNow()
	oldLastFiredTick := neuron.LastFiredTick.Load()
	neuron.LastFiredTick.Store(now)
	neuron.TicksSincePrevious.Store(now - oldLastFiredTick)
	neuron.ActionPotential.Store(0)
}

func (network *Network) Tick() {
	neuronsToFire := make([]*Neuron, 0)

	for y := range network.Neurons {
		for x := range network.Neurons[y] {
			neuron := &network.Neurons[x][y]
			if neuron.firingThresholdReached() {
				neuronsToFire = append(neuronsToFire, neuron)
			}
		}
	}

	var wg sync.WaitGroup

	for _, neuron := range neuronsToFire {
		wg.Add(1)

		go func() {
			defer wg.Done()
			neuron.Fire()
		}()
	}

	wg.Wait()

	network.Timer++
}

func Connect(presynapric *Neuron, postsynaptic *Neuron) {
	weight := WEIGHT_MIN + rand.Float64()*(WEIGHT_MAX-WEIGHT_MIN)

	input := newInput(&weight, presynapric)
	output := newOutput(&weight, postsynaptic)

	postsynaptic.inputs = append(postsynaptic.inputs, input)
	presynapric.outputs = append(presynapric.outputs, output)
}
