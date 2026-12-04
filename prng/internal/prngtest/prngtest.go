// Package prngtest defines utilities for testing PRNG Engines
package prngtest

import (
	"bufio"
	"flag"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/shivakar/random/prng"
)

// fileinfo struct contains metadata about a PRNG draws file
type fileinfo struct {
	seed       uint64
	rng        string
	function   string
	start      uint64
	numSamples uint64
	filename   string
}

// parse parses metadata for a PRNG draws file from its filename
// filename is expected to be in the following format
// engine-seed-functionToCall-startIndex-numSamples.txt
func (f *fileinfo) parse(filename string) {
	var err error
	bn := filepath.Base(filename)
	fields := strings.Split(bn, "-")
	nSamples := strings.Split(fields[len(fields)-1], ".")[0]

	f.rng = fields[0]
	if f.seed, err = strconv.ParseUint(fields[1], 10, 64); err != nil {
		panic(err)
	}
	f.function = fields[2]
	if f.start, err = strconv.ParseUint(fields[3], 10, 64); err != nil {
		panic(err)
	}
	if f.numSamples, err = strconv.ParseUint(nSamples, 10, 64); err != nil {
		panic(err)
	}
	f.filename = filename
}

// GetDataFiles return the datafiles matching given pattern in dataDir
func GetDataFiles(dataDir string, pattern string) []string {
	filenames, err := filepath.Glob(filepath.Join(dataDir, pattern))
	if err != nil {
		panic(err)
	}
	return filenames
}

// CompareDraws compares output of an Engine against expected output
func CompareDraws(t *testing.T, e prng.Engine, datafiles []string, longTest bool) {
	if len(datafiles) == 0 {
		t.Error("no data files found")
	}
	const tol = 1e-15
	for _, filename := range datafiles {
		finfo := new(fileinfo)
		finfo.parse(filename)
		e.Reset()
		e.Seed(finfo.seed)
		if !longTest && finfo.start >= 1e9 {
			continue
		}
		for i := uint64(0); i < finfo.start; i++ {
			switch finfo.function {
			case "uint64":
				_ = e.Uint64()
			case "float64":
				_ = e.Float64()
			case "float64oo":
				_ = e.Float64OO()
			}
		}

		var file *os.File
		var err error
		if file, err = os.Open(filename); err != nil {
			panic(err)
		}
		defer file.Close()
		s := bufio.NewScanner(file)
		for s.Scan() {
			switch finfo.function {
			case "uint64":
				v, _ := strconv.ParseUint(s.Text(), 10, 64)
				if want, got := v, e.Uint64(); got != want {
					t.Errorf("%s: Uint64() = %v, want %v", filename, got, want)
				}
			case "float64":
				v, _ := strconv.ParseFloat(s.Text(), 64)
				if want, got := v, e.Float64(); !(math.Abs(got-want) <= tol) {
					t.Errorf("%s: Float64() = %v, want %v", filename, got, want)
				}
			case "float64oo":
				v, _ := strconv.ParseFloat(s.Text(), 64)
				if want, got := v, e.Float64OO(); !(math.Abs(got-want) <= tol) {
					t.Errorf("%s: Float64OO() = %v, want %v", filename, got, want)
				}
			}
		}
	}
}

// ParseCommandLine parses command line arguments and returns relevant values
func ParseCommandLine() (longTest bool) {
	flag.BoolVar(&longTest, "long", false, "Include long running tests")
	flag.Parse()

	if longTest {
		log.Printf("Note: Running 'long' test.\n\tIncluding tests that require more than 1e9 PRNG draws.\n")

	} else {
		log.Printf("Note: Running tests that require less than 1e9 PRNG draws.\n\tTo run all tests run with -long flag.\n")

	}
	return longTest
}

// Panics reports a test error if f does not panic
func Panics(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("expected a panic, got none")
		}
	}()
	f()
}
