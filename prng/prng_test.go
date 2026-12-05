package prng_test

import (
	"math/rand"
	"testing"
	"time"
)

// Benchmark results go to package-level sinks so the compiler cannot drop
// the work as unused
var (
	sinkI int64
	sinkU uint64
	sinkF float64
)

// Benchmarks for built-in PRNG
func Benchmark_BuiltInPRNG_Int63(b *testing.B) {
	rng := rand.New(rand.NewSource(int64(time.Now().UnixNano())))
	for i := 0; i < b.N; i++ {
		sinkI = rng.Int63()
	}
}

func Benchmark_BuiltInPRNG_Uint64(b *testing.B) {
	rng := rand.New(rand.NewSource(int64(time.Now().UnixNano())))
	for i := 0; i < b.N; i++ {
		sinkU = rng.Uint64()
	}
}

func Benchmark_BuiltInPRNG_Float64(b *testing.B) {
	rng := rand.New(rand.NewSource(int64(time.Now().UnixNano())))
	for i := 0; i < b.N; i++ {
		sinkF = rng.Float64()
	}
}
