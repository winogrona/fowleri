package atomicfloat

import (
	"math"
	"sync/atomic"
)

// Secret code from golang's stdlib
type nocopy struct{}

func (*nocopy) Lock()   {}
func (*nocopy) Unlock() {}

type Float64 struct {
	_   nocopy
	val *uint64
}

func (float *Float64) Load() float64 {
	return math.Float64frombits(atomic.LoadUint64(float.val))
}

func (float *Float64) Store(val float64) {
	atomic.StoreUint64(float.val, math.Float64bits(val))
}

type Float32 struct {
	_   nocopy
	val *uint32
}

func (float *Float32) Load() float32 {
	return math.Float32frombits(atomic.LoadUint32(float.val))
}

func (float *Float32) Store(val float32) {
	atomic.StoreUint32(float.val, math.Float32bits(val))
}
