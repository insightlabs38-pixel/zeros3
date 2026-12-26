package main

// Recovery files for archives and other kept files (DF201, section 16j4).

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// df201Recover runs a repair and requires the original bytes, by this program and, if it is there, by the Python reader.
func df201Recover(t *testing.T, what string, want []byte, python bool, copies, recovery []string) RecoveryStats {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out")
	st, err := recoverFile(copies, recovery, out)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	if !bytes.Equal(df141Read(t, out), want) {
		t.Fatalf("%s: other bytes", what)
	}
	if py, err := exec.LookPath("python3"); python && err == nil {
		tool := filepath.Join(filepath.Dir(out), recoveryTool)
		mustOK(t, os.WriteFile(tool, []byte(recoveryReader), 0o644))
		b, err := exec.Command(py, slices.Concat([]string{"-I", tool, out + ".py"}, recovery, copies)...).CombinedOutput()
		if err != nil || !bytes.Equal(df141Read(t, out+".py"), want) {
			t.Fatalf("%s: the Python reader: %v %s", what, err, b)
		}
	}
	return st
}

// TestDF201RecoveryFile: for files of many sizes and shapes, any damage inside the class is undone byte for byte, from a recovery file and a
// damaged file or from any k pieces; one column more is refused, and leaves nothing.
func TestDF201RecoveryFile(t *testing.T) {
	r := rand.New(rand.NewPCG(201, 4))
	for i, size := range []int{300, 4096, 70_001, 1 << 20, 1<<20 + 1, 3_000_017} {
		dir := t.TempDir()
		name := filepath.Join(dir, "f")
		data := df156Noise(uint64(i), size)
		mustOK(t, os.WriteFile(name, data, 0o644))
		m := 1 + i%4
		st, err := protectFile(name, 0, m, "", nil, true)
		if err != nil || len(st.Files) != 1 || !protExists(filepath.Join(dir, recoveryTool)) {
			t.Fatalf("%d bytes: %v %+v", size, err, st)
		}
		rec := st.Files
		if _, err := verifyRecovery([]string{name}, rec); err != nil {
			t.Fatal(err)
		}
		for try := range 8 {
			bad := slices.Clone(data)
			switch try % 4 {
			case 0: // one run of the promised length
				n := int(max(1, min(st.Run, int64(size))))
				at := r.IntN(size - n + 1)
				for j := at; j < at+n; j++ {
					bad[j] ^= 0xa5
				}
			case 1: // cut
				bad = bad[:size-int(min(st.Run, int64(size+1)/2))]
			case 2: // sectors, at most m of a row
				g := recoveryGeom(int64(size), 0, m)
				for s := range g.slices(0) {
					for _, j := range r.Perm(g.k)[:min(m, g.k)] {
						if lo, hi := g.span(j, s); hi > lo {
							bad[int64(j)*g.colLen()+lo+r.Int64N(hi-lo)] ^= 1
						}
					}
				}
			case 3: // and the recovery file's first head
				x := df141Read(t, rec[0])
				x[40] ^= 1
				p := filepath.Join(dir, fmt.Sprintf("hurt%d.zps", try))
				mustOK(t, os.WriteFile(p, x, 0o644))
				bad[size/2] ^= 1
				rec = []string{p}
			}
			hurt := filepath.Join(dir, "hurt")
			mustOK(t, os.WriteFile(hurt, bad, 0o644))
			df201Recover(t, fmt.Sprintf("%d bytes, m %d, damage %d", size, m, try%4), data, true, []string{hurt}, rec)
			if _, err := verifyRecovery([]string{hurt}, rec); err == nil {
				t.Fatalf("%d bytes, damage %d: verified", size, try%4)
			}
			rec = st.Files
		}
	}
}

// TestDF201RecoveryPieces: any k of k+m pieces are the file, each piece names itself, and damaged pieces help where they are sound.
func TestDF201RecoveryPieces(t *testing.T) {
	r := rand.New(rand.NewPCG(201, 5))
	dir := t.TempDir()
	name := filepath.Join(dir, "f")
	data := df156Noise(50, 2_345_678)
	mustOK(t, os.WriteFile(name, data, 0o644))
	var dirs []string
	for i := range 6 {
		dirs = append(dirs, filepath.Join(dir, fmt.Sprint(i)))
		mustOK(t, os.Mkdir(dirs[i], 0o755))
	}
	st, err := protectFile(name, 4, 2, "", dirs, false)
	if err != nil || len(st.Files) != 6 || st.Written > int64(len(data))*152/100 {
		t.Fatalf("%v %+v", err, st)
	}
	for a := range 6 {
		for b := range a {
			left := slices.Clone(st.Files)
			left = slices.Delete(left, a, a+1)
			left = slices.Delete(left, b, b+1)
			r.Shuffle(len(left), func(i, j int) { left[i], left[j] = left[j], left[i] })
			df201Recover(t, fmt.Sprintf("without %d and %d", a, b), data, a == 5, nil, left)
		}
	}
	out := filepath.Join(dir, "out")
	if _, err := recoverFile(nil, st.Files[:3], out); err == nil || protExists(out) {
		t.Fatalf("three of four needed pieces: %v", err)
	}
	// Every piece damaged somewhere, two per row at most.
	for i, p := range st.Files {
		off := protGeom{k: 4, m: 2, slice: protDefaultSlice, size: st.Bytes}.metaLen(i, 1, false)
		df141Overwrite(t, p, off+int64(i/2)*protDefaultSlice*3+100, []byte("damage"))
	}
	if st := df201Recover(t, "all pieces damaged", data, true, nil, st.Files); st.Damaged < 4 {
		t.Fatalf("%+v", st)
	}
	if _, err := verifyRecovery(nil, st.Files); err == nil {
		t.Fatal("damaged pieces verify")
	}
	// Another file's piece, an existing output, a wrong number of directories.
	other := filepath.Join(dir, "other")
	mustOK(t, os.WriteFile(other, df156Noise(51, 2_345_678), 0o644))
	ost, err := protectFile(other, 4, 2, "", dirs, false)
	mustOK(t, err)
	if _, err := recoverFile(nil, slices.Concat(st.Files[:4], ost.Files[4:]), out); err == nil || !strings.Contains(err.Error(), "belongs to another file") {
		t.Fatalf("mixed pieces: %v", err)
	}
	if _, err := recoverFile(nil, ost.Files, name); err == nil || !bytes.Equal(df141Read(t, name), data) {
		t.Fatalf("over an existing file: %v", err)
	}
	if _, err := protectFile(name, 4, 2, "", dirs[:5], false); err == nil {
		t.Fatal("five directories for six pieces")
	}
	if _, err := protectFile(other, 4, 2, "", dirs, false); err == nil {
		t.Fatal("pieces were replaced")
	}
}

// TestDF201ProtectedArchive: a damaged archive is the same archive again with its recovery file, and one that does not verify is not protected.
func TestDF201ProtectedArchive(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	df156Rich(t, root)
	name := filepath.Join(t.TempDir(), "a.tar")
	_, err := createArchive(root, nil, nil, true, nil, nil, name, archiveCodecs["gzip"])
	mustOK(t, err)
	want := df141Read(t, name)
	st, err := protectFile(name, 0, 2, "", nil, true)
	if err != nil || !st.Verified || st.Written > int64(len(want))*14/100 {
		t.Fatalf("%v %+v of %d", err, st, len(want))
	}
	df141Overwrite(t, name, int64(len(want))/3, make([]byte, st.Run/2))
	df141Overwrite(t, name, int64(len(want))-600, make([]byte, 600)) // its end, where the index is found
	if _, err := verifyArchives([]string{name}); err == nil {
		t.Fatal("fixture: not damaged")
	}
	if _, _, err := repairArchive([]string{name}, name+".new"); err == nil {
		t.Fatal("repaired without a second copy")
	}
	out := name + ".new"
	files, recovery := splitRecovery([]string{st.Files[0], name})
	rst, err := recoverFile(files, recovery, out)
	if err != nil || rst.Archive != st.Archive || !bytes.Equal(df141Read(t, out), want) {
		t.Fatalf("%v %+v", err, rst)
	}
	if a, err := verifyArchives([]string{out}); err != nil || a[0].ID != st.Archive {
		t.Fatalf("%v %+v", err, a)
	}
	if _, err := protectFile(name, 0, 2, name+".second.zps", nil, false); err == nil || protExists(name+".second.zps") {
		t.Fatalf("a damaged archive was protected: %v", err)
	}
}
