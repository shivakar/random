package xoroshiro128plus_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/shivakar/random/prng/internal/prngtest"
	"github.com/shivakar/random/prng/xoroshiro128plus"
)

var datadir = filepath.Join("..", "..", "data", "xoroshiro128plus")
var longTest bool

// TestMain is the entry point for testing
func TestMain(m *testing.M) {
	longTest = prngtest.ParseCommandLine()
	os.Exit(m.Run())
}

func Test_xoroshiro128Plus_GetSetSeed(t *testing.T) {
	seeds := []uint64{1, 5, 10, 1024, 200000}
	r := xoroshiro128plus.New(0)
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

func Test_xoroshiro128Plus_GetSetState(t *testing.T) {
	// Checking seed remains same after getting and setting
	// states
	seeds := []uint64{1, 5, 10, 1024}
	states := make([][]byte, len(seeds))
	for i, seed := range seeds {
		r := xoroshiro128plus.New(seed)
		states[i] = r.GetState()
	}
	for i, state := range states {
		r := xoroshiro128plus.New(0)
		r.SetState(state)
		if want, got := seeds[i], r.GetSeed(); got != want {
			t.Errorf("GetSeed() = %v, want %v", got, want)
		}
	}

	// Checking that the streams remain same after getting and setting states
	r1 := xoroshiro128plus.New(0)
	for i := 0; i < 10; i++ {
		_ = r1.Uint64()
	}
	r2 := xoroshiro128plus.New(0)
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
		r1 := xoroshiro128plus.New(0)
		r1.SetState([]byte("Hello"))
	})
	prngtest.Panics(t, func() {
		r1 := xoroshiro128plus.New(0)
		r1.SetState(nil)
	})

	buf := new(bytes.Buffer)
	_ = binary.Write(buf, binary.LittleEndian, []byte("xoroshiro128plust"))
	prngtest.Panics(t, func() {
		r1 := xoroshiro128plus.New(0)
		r1.SetState(buf.Bytes())
	})
	buf = new(bytes.Buffer)
	_ = binary.Write(buf, binary.LittleEndian, []byte("xoroshiro128plus"))
	_ = binary.Write(buf, binary.LittleEndian, uint64(10))
	_ = binary.Write(buf, binary.LittleEndian, []byte("h"))
	prngtest.Panics(t, func() {
		r1 := xoroshiro128plus.New(0)
		r1.SetState(buf.Bytes())
	})
	buf = new(bytes.Buffer)
	_ = binary.Write(buf, binary.LittleEndian, []byte("xoroshiro128plus"))
	_ = binary.Write(buf, binary.LittleEndian, uint64(10))
	_ = binary.Write(buf, binary.LittleEndian, uint64(10))
	_ = binary.Write(buf, binary.LittleEndian, []byte("h"))
	prngtest.Panics(t, func() {
		r1 := xoroshiro128plus.New(0)
		r1.SetState(buf.Bytes())
	})
}

func Test_xoroshiro128Plus_Uint64(t *testing.T) {
	e := xoroshiro128plus.New(0)
	filenames := prngtest.GetDataFiles(datadir, "*uint64*.txt")
	prngtest.CompareDraws(t, e, filenames, longTest)
}

func Test_xoroshiro128Plus_Float64(t *testing.T) {
	e := xoroshiro128plus.New(0)
	filenames := prngtest.GetDataFiles(datadir, "*float64*.txt")
	prngtest.CompareDraws(t, e, filenames, longTest)
}

func Test_xoroshiro128Plus_Float64OO(t *testing.T) {
	e := xoroshiro128plus.New(0)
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
func Benchmark_xoroshiro128Plus_Uint64(b *testing.B) {
	rng := xoroshiro128plus.New(0)
	for i := 0; i < b.N; i++ {
		sinkU = rng.Uint64()
	}
}

func Benchmark_xoroshiro128Plus_Float64(b *testing.B) {
	rng := xoroshiro128plus.New(0)
	for i := 0; i < b.N; i++ {
		sinkF = rng.Float64()
	}
}

func Benchmark_xoroshiro128Plus_Float64OO(b *testing.B) {
	rng := xoroshiro128plus.New(0)
	for i := 0; i < b.N; i++ {
		sinkF = rng.Float64OO()
	}
}

func Benchmark_xoroshiro128Plus_Seed(b *testing.B) {
	rng := xoroshiro128plus.New(1)
	for i := 0; i < b.N; i++ {
		rng.Seed(uint64(i) + 1)
	}
}

func Benchmark_xoroshiro128Plus_GetState(b *testing.B) {
	rng := xoroshiro128plus.New(1)
	for i := 0; i < b.N; i++ {
		sinkB = rng.GetState()
	}
}

func Benchmark_xoroshiro128Plus_SetState(b *testing.B) {
	rng := xoroshiro128plus.New(1)
	state := rng.GetState()
	for i := 0; i < b.N; i++ {
		rng.SetState(state)
	}
}

// Example - Xoroshiro128+ Usage
func ExampleXoroshiro128plus() {
	// Create a new instance of Xoroshiro128+ engine
	r := xoroshiro128plus.New(20170612)

	fmt.Println("Xoroshiro128+: seed = 20170612; Uint64()")
	for i := 0; i < 10; i++ {
		// Draw 64 random bits as a uint64
		fmt.Println(r.Uint64())
	}

	// Reset the generator
	r.Reset()
	fmt.Println("Xoroshiro128+: seed = 20170612; Float64()")
	for i := 0; i < 10; i++ {
		// Draw 64 random bits as a float64
		fmt.Println(r.Float64())
	}

	// Output:
	// Xoroshiro128+: seed = 20170612; Uint64()
	// 13364946148592648574
	// 15127709656518321606
	// 17094878298000491099
	// 8348700304248895100
	// 14170158091378427254
	// 5072389037599580702
	// 14565530355298052676
	// 15099982216008482787
	// 4963013919450360163
	// 5170077469078173405
	// Xoroshiro128+: seed = 20170612; Float64()
	// 0.7245151824727962
	// 0.8200747837163553
	// 0.9267152094533717
	// 0.4525839503648521
	// 0.7681658093567769
	// 0.2749747607128561
	// 0.7895989827308855
	// 0.8185716761544438
	// 0.2690455236771939
	// 0.2802704611946456
}
