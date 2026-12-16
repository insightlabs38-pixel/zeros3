package f42lab

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
)

func oracle(t *testing.T) map[string]any {
	b, err := os.ReadFile("testdata/oracle.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func hx(t *testing.T, s any) []byte {
	b, err := hex.DecodeString(s.(string))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func gen(t *testing.T, r *Recipe) []byte {
	b, err := r.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	r2, err := Unmarshal(b)
	if err != nil {
		t.Fatalf("round trip: %v", err)
	}
	s, _ := NewSource(r2)
	out := make([]byte, r.Size)
	if _, err := s.ReadAt(out, 0); err != nil {
		t.Fatal(err)
	}
	return out
}

// Random123 tests/kat_vectors, philox4x32 and philox4x64 at 7 and 10 rounds.
func TestKATRandom123(t *testing.T) {
	f, err := os.Open("testdata/kat_vectors")
	if err != nil {
		t.Skip("kat_vectors not copied")
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) == 0 || (fs[0] != "philox4x32" && fs[0] != "philox4x64") {
			continue
		}
		rounds, _ := strconv.Atoi(fs[1])
		u := func(s string) uint64 { v, _ := strconv.ParseUint(s, 16, 64); return v }
		if fs[0] == "philox4x32" {
			c := [4]uint32{uint32(u(fs[2])), uint32(u(fs[3])), uint32(u(fs[4])), uint32(u(fs[5]))}
			k := [2]uint32{uint32(u(fs[6])), uint32(u(fs[7]))}
			got := Philox4x32(c, k, rounds)
			for i := 0; i < 4; i++ {
				if got[i] != uint32(u(fs[8+i])) {
					t.Fatalf("%s: word %d = %08x", sc.Text(), i, got[i])
				}
			}
		} else {
			c := [4]uint64{u(fs[2]), u(fs[3]), u(fs[4]), u(fs[5])}
			k := [2]uint64{u(fs[6]), u(fs[7])}
			got := Philox4x64(c, k, rounds)
			for i := 0; i < 4; i++ {
				if got[i] != u(fs[8+i]) {
					t.Fatalf("%s: word %d = %016x", sc.Text(), i, got[i])
				}
			}
		}
		n++
	}
	if n != 12 {
		t.Fatalf("checked %d vectors, want 12", n)
	}
}

func TestOracleCPythonNumPy(t *testing.T) {
	o := oracle(t)
	mt := func(seed []byte, off, n int64, tail bool) []byte {
		r := &Recipe{Op: OpMT19937, Seed: seed, Off: off, Size: n}
		if tail {
			r.Flags = FlagPyTail
		}
		return gen(t, r)
	}
	if got := mt(SeedBytes(25), 0, 64, false); !bytes.Equal(got, hx(t, o["py25_a"])) {
		t.Fatal("python seed 25")
	}
	if got := mt(SeedBytes(25), 4<<20, 32, false); !bytes.Equal(got, hx(t, o["py25_r1_head"])) {
		t.Fatal("python seed 25, second 4 MiB call")
	}
	big := new(big.Int).Lsh(big.NewInt(1), 70)
	big.Add(big, bigInt(12345))
	sb := big.Bytes()
	for i, j := 0, len(sb)-1; i < j; i, j = i+1, j-1 {
		sb[i], sb[j] = sb[j], sb[i]
	}
	if got := mt(sb, 0, 37, true); !bytes.Equal(got, hx(t, o["pybig"])) {
		t.Fatalf("python big seed tail: %x\nwant %x", got, hx(t, o["pybig"]))
	}
	if got := mt(nil, 0, 9, true); !bytes.Equal(got, hx(t, o["py0"])) {
		t.Fatal("python seed 0 tail")
	}
	st := o["pcg_state"].([]any)
	sh, sl := split128(t, st[0].(string))
	ih, il := split128(t, st[1].(string))
	if got := gen(t, &Recipe{Op: OpPCG64, Hi: sh, Lo: sl, IHi: ih, ILo: il, Size: 40}); !bytes.Equal(got, hx(t, o["pcg_bytes"])) {
		t.Fatal("numpy pcg64")
	}
	if got := gen(t, &Recipe{Op: OpPCG64, Hi: sh, Lo: sl, IHi: ih, ILo: il, Off: 8000, Size: 24}); !bytes.Equal(got, hx(t, o["pcg_adv1000"])) {
		t.Fatal("numpy pcg64 advance 1000")
	}
	if got := gen(t, &Recipe{Op: OpPhilox64, Key: [2]uint64{7, 0}, Size: 72}); !bytes.Equal(got, hx(t, o["philox64_k7"])) {
		t.Fatalf("numpy philox key 7: %x", got)
	}
	if got := gen(t, &Recipe{Op: OpPhilox64, Key: [2]uint64{0x243f6a8885a308d3, 0x13198a2e03707344}, Ctr: [4]uint64{5}, Size: 40}); !bytes.Equal(got, hx(t, o["philox64_kc"])) {
		t.Fatal("numpy philox key/counter")
	}
	// float ramps: numpy arange fills v_i = start + i*delta (delta = (start+step)-start); linspace is not that formula.
	fr := func(w int, start, step float64, n int) []byte {
		d := (start + step) - start
		if w == 4 {
			d = float64(float32(float32(step)+float32(start)) - float32(start))
			start = float64(float32(start))
		}
		return gen(t, &Recipe{Op: OpFRamp, Width: w, FStart: start, FStep: d, Size: int64(n * w)})
	}
	if !bytes.Equal(fr(4, 0, 0.1, 10), hx(t, o["arange_f32"])) {
		t.Fatal("arange f32")
	}
	if !bytes.Equal(fr(8, 1.5, 0.25, 22), hx(t, o["arange_f64"])) {
		t.Fatal("arange f64")
	}
	if !bytes.Equal(fr(8, 0, 0.1, 30), hx(t, o["arange_f64_b"])) {
		t.Fatal("arange f64 0.1")
	}
	lin := hx(t, o["linspace"])
	if bytes.Equal(fr(8, 0, 0.1, 11), lin) {
		t.Log("linspace(0,1,11) happens to equal the arange formula")
	} else {
		t.Log("linspace(0,1,11) differs from the arange formula (expected: different op)")
	}
	_ = math.Pi
}

func bigInt(v int64) *big.Int { return big.NewInt(v) }

func split128(t *testing.T, s string) (uint64, uint64) {
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		t.Fatal(s)
	}
	lo := new(big.Int).And(v, new(big.Int).SetUint64(math.MaxUint64)).Uint64()
	hi := new(big.Int).Rsh(v, 64).Uint64()
	return hi, lo
}

// Every source: arbitrary sub-ranges (word-boundary slices included) equal the same bytes of one whole generation.
func TestRangesEqualWhole(t *testing.T) {
	rs := []*Recipe{
		{Op: OpConst, B: 7},
		{Op: OpPeriod, Pat: []byte("abcdefghij")},
		{Op: OpIRamp, Width: 4, Start: 5, Step: 3, Flags: FlagBE},
		{Op: OpIRamp, Width: 8, Start: ^uint64(0) - 3, Step: 1},
		{Op: OpFRamp, Width: 4, FStart: -1, FStep: float64(float32(0.001))},
		{Op: OpRecord, Pat: []byte("row:____|____;\n"), Fields: []Field{{4, 4, 0, 1}, {9, 4, 100, 7}}},
		{Op: OpPhilox32, Key: [2]uint64{0xdeadbeef}, Ctr: [4]uint64{1 << 40}},
		{Op: OpPhilox64, Key: [2]uint64{9, 9}},
		{Op: OpSplitMix, Start: 42},
		{Op: OpPCG64, Hi: 1, Lo: 2, IHi: 3, ILo: 5},
		{Op: OpMT19937, Seed: SeedBytes(4646), Flags: FlagPyTail},
	}
	for _, r := range rs {
		r.Size, r.Off = 100003, 13
		whole := gen(t, r)
		s, _ := NewSource(r)
		s.CkEvery = 1000
		for _, c := range [][2]int64{{0, 1}, {1, 3}, {3, 5}, {7, 9}, {4095, 4097}, {99990, 100003}, {50000, 51234}, {17, 18}} {
			p := make([]byte, c[1]-c[0])
			n, _ := s.ReadAt(p, c[0])
			if n != len(p) || !bytes.Equal(p, whole[c[0]:c[1]]) {
				t.Fatalf("op %d range %v differs", r.Op, c)
			}
		}
	}
}

func TestNumpySeedSequencePCG64(t *testing.T) {
	want := map[uint64][2]string{
		1:         {"207833532711051698738587646355624148094", "194290289479364712180083596243593368443"},
		25:        {"265585044178337353093732069453030795047", "120305887896181029801191909598680865455"},
		1<<40 + 3: {"94011117801370930250866704679616638292", "275560129307091723105438643693801968191"},
	}
	for seed, w := range want {
		hi, lo, ih, il := NumpyPCG64State(seed)
		s := new(big.Int).Lsh(new(big.Int).SetUint64(hi), 64)
		s.Or(s, new(big.Int).SetUint64(lo))
		q := new(big.Int).Lsh(new(big.Int).SetUint64(ih), 64)
		q.Or(q, new(big.Int).SetUint64(il))
		if s.String() != w[0] || q.String() != w[1] {
			t.Fatalf("seed %d: state %s inc %s", seed, s, q)
		}
	}
}

// Post-freeze: unaligned consecutive reads of a sequential source must not restart it.
func TestMTUnalignedForward(t *testing.T) {
	r := &Recipe{Op: OpMT19937, Seed: []byte{25}, Size: 1 << 20, Flags: FlagPyTail}
	whole := gen(t, r)
	s, _ := NewSource(r)
	got := make([]byte, 0, len(whole))
	buf := make([]byte, 4099)
	for off := int64(0); off < r.Size; {
		n, _ := s.ReadAt(buf, off)
		got = append(got, buf[:n]...)
		off += int64(n)
	}
	if !bytes.Equal(got, whole) {
		t.Fatal("unaligned forward reads differ")
	}
	if s.Stats.Restores != 1 {
		t.Fatalf("restores %d, want 1", s.Stats.Restores)
	}
}
