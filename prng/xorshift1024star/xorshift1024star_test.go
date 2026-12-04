package xorshift1024star_test

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/shivakar/random/prng/internal/prngtest"
	"github.com/shivakar/random/prng/xorshift1024star"
)

var datadir = filepath.Join("..", "..", "data", "xorshift1024star")
var longTest bool

// TestMain is the entry point for testing
func TestMain(m *testing.M) {
	longTest = prngtest.ParseCommandLine()
	os.Exit(m.Run())
}

func Test_Xorshift1024star_GetSetSeed(t *testing.T) {
	seeds := []uint64{1, 5, 10, 1024, 200000}
	r := xorshift1024star.New(0)
	for _, seed := range seeds {
		r.Seed(seed)
		if want, got := seed, r.GetSeed(); got != want {
			t.Errorf("GetSeed() = %v, want %v", got, want)
		}
	}
	r.Seed(0)
	if r.GetSeed() == 0 {
		t.Error("Seed(0) left the seed at 0")
	}
}

func Test_Xorshift1024star_GetSetState(t *testing.T) {
	// Checking seed remains same after getting and setting
	// states
	seeds := []uint64{1, 5, 10, 1024}
	states := make([][]byte, len(seeds))
	for i, seed := range seeds {
		r := xorshift1024star.New(seed)
		states[i] = r.GetState()
	}
	for i, state := range states {
		r := xorshift1024star.New(0)
		r.SetState(state)
		if want, got := seeds[i], r.GetSeed(); got != want {
			t.Errorf("GetSeed() = %v, want %v", got, want)
		}
	}

	// Checking that the streams remain same after getting and setting states
	r1 := xorshift1024star.New(0)
	for i := 0; i < 10; i++ {
		_ = r1.Uint64()
	}
	r2 := xorshift1024star.New(0)
	r2.SetState(r1.GetState())
	for i := 0; i < 10; i++ {
		_ = r1.Uint64()
		_ = r2.Uint64()
	}
	if want, got := r1.Uint64(), r2.Uint64(); got != want {
		t.Errorf("after SetState: Uint64() = %v, want %v", got, want)
	}
	if want, got := r1.Float64(), r2.Float64(); got != want {
		t.Errorf("after SetState: Float64() = %v, want %v", got, want)
	}
	if want, got := r1.Float64OO(), r2.Float64OO(); got != want {
		t.Errorf("after SetState: Float64OO() = %v, want %v", got, want)
	}

	// Checking cases where SetState should panic
	prngtest.Panics(t, func() {
		r1 := xorshift1024star.New(0)
		r1.SetState([]byte("Hello"))
	})
	prngtest.Panics(t, func() {
		r1 := xorshift1024star.New(0)
		r1.SetState(nil)
	})

	buf := new(bytes.Buffer)
	_ = binary.Write(buf, binary.LittleEndian, []byte("xorshift1024start"))
	prngtest.Panics(t, func() {
		r1 := xorshift1024star.New(0)
		r1.SetState(buf.Bytes())
	})
	buf = new(bytes.Buffer)
	_ = binary.Write(buf, binary.LittleEndian, []byte("xorshift1024star"))
	_ = binary.Write(buf, binary.LittleEndian, uint64(10))
	_ = binary.Write(buf, binary.LittleEndian, []byte("h"))
	prngtest.Panics(t, func() {
		r1 := xorshift1024star.New(0)
		r1.SetState(buf.Bytes())
	})
	buf = new(bytes.Buffer)
	_ = binary.Write(buf, binary.LittleEndian, []byte("xorshift1024star"))
	_ = binary.Write(buf, binary.LittleEndian, uint64(10))
	_ = binary.Write(buf, binary.LittleEndian, uint64(10))
	_ = binary.Write(buf, binary.LittleEndian, []byte("h"))
	prngtest.Panics(t, func() {
		r1 := xorshift1024star.New(0)
		r1.SetState(buf.Bytes())
	})
}

func Test_Xorshift1024star_Uint64(t *testing.T) {
	e := xorshift1024star.New(0)
	filenames := prngtest.GetDataFiles(datadir, "*uint64*.txt")
	prngtest.CompareDraws(t, e, filenames, longTest)
}

func Test_Xorshift1024star_Float64(t *testing.T) {
	e := xorshift1024star.New(0)
	filenames := prngtest.GetDataFiles(datadir, "*float64*.txt")
	prngtest.CompareDraws(t, e, filenames, longTest)
}

func Test_Xorshift1024star_Float64OO(t *testing.T) {
	e := xorshift1024star.New(0)
	filenames := prngtest.GetDataFiles(datadir, "*float64oo*.txt")
	prngtest.CompareDraws(t, e, filenames, longTest)
}

// Benchmark results go to package-level sinks so the compiler cannot drop
// the work as unused
var (
	sinkU uint64
	sinkF float64
	sinkB []byte
)

// Benchmarks
func Benchmark_Xorshift1024star_Uint64(b *testing.B) {
	rng := xorshift1024star.New(0)
	for i := 0; i < b.N; i++ {
		sinkU = rng.Uint64()
	}
}

func Benchmark_Xorshift1024star_Float64(b *testing.B) {
	rng := xorshift1024star.New(0)
	for i := 0; i < b.N; i++ {
		sinkF = rng.Float64()
	}
}

func Benchmark_Xorshift1024star_Float64OO(b *testing.B) {
	rng := xorshift1024star.New(0)
	for i := 0; i < b.N; i++ {
		sinkF = rng.Float64OO()
	}
}

func Benchmark_Xorshift1024star_Seed(b *testing.B) {
	rng := xorshift1024star.New(1)
	for i := 0; i < b.N; i++ {
		rng.Seed(uint64(i) + 1)
	}
}

func Benchmark_Xorshift1024star_GetState(b *testing.B) {
	rng := xorshift1024star.New(1)
	for i := 0; i < b.N; i++ {
		sinkB = rng.GetState()
	}
}

func Benchmark_Xorshift1024star_SetState(b *testing.B) {
	rng := xorshift1024star.New(1)
	state := rng.GetState()
	for i := 0; i < b.N; i++ {
		rng.SetState(state)
	}
}
