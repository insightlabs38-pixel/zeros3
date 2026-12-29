package main
import("errors";"os";"path/filepath";"fmt";"encoding/binary";"slices")
func protEncodePackStock3803(path, id string, g protGeom, local bool, p *protPlaces, ps *protSet, have map[int]int, st *protEncodeStats, touched map[int]bool) error {
	f, err := openPackScan(path)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if fi.Size() != g.size || f.body != nil {
		return errors.New("protect: the pack changed since it was listed")
	}
	var out []*protStaged
	defer func() {
		for _, o := range out {
			o.f.Close()
			os.Remove(o.f.Name())
		}
	}()
	stage := func(place, first, count int) error {
		tmp, err := os.CreateTemp(filepath.Join(p.all[place].dir, "tmp"), "set-*.tmp")
		if err == nil {
			out = append(out, &protStaged{f: tmp, place: place, first: first, count: count, name: protFileName(id, g, first)})
		}
		return err
	}
	if local {
		if err := stage(0, g.k, g.m); err != nil {
			return err
		}
	} else {
		// Column j goes to the j-th domain counted from one the pack id picks, or to the next that holds none, among those whose
		// group holds the fewest columns of the set.
		busy, loads := map[int]bool{}, map[string]int{}
		for _, i := range have {
			busy[ps.files[i].place] = true
			loads[p.all[ps.files[i].place].group]++
		}
		n := len(p.all) - 1
		raw, err := decodeHexSHA256(id)
		if err != nil {
			return err
		}
		start := int(binary.BigEndian.Uint64(raw[:8]) % uint64(max(1, n)))
		for j := range g.k + g.m {
			if _, ok := have[j]; ok || g.colBytes(j) == 0 {
				continue
			}
			at := -1
			for t := range n {
				if c := 1 + (start+j+t)%n; !busy[c] && (at < 0 || loads[p.all[c].group] < loads[p.all[at].group]) {
					at = c
				}
			}
			if at < 0 {
				return fmt.Errorf("protect: %d domains are not enough for %d columns", n, g.k+g.m)
			}
			busy[at] = true
			loads[p.all[at].group]++
			if err := stage(at, j, 1); err != nil {
				return err
			}
		}
	}
	col := make([]*protStaged, g.k+g.m)
	for _, o := range out {
		for j := o.first; j < o.first+o.count; j++ {
			col[j] = o
		}
	}
	put := func(j int, off int64, b []byte) error {
		o := col[j]
		if o == nil {
			return nil
		}
		_, err := o.f.WriteAt(b, g.metaLen(o.first, o.count, local)+g.payload(o.first, j-o.first)+off)
		return err
	}
	sums, err := protEncode(f, id, g, st, put, func(i int, off int64, b []byte) error { return put(g.k+i, off, b) })
	if err != nil {
		return err
	}
	m := protMeta{g: g, all: local, sums: sums}
	if m.id, err = decodeHexSHA256(id); err != nil {
		return err
	}
	for j := range sums {
		m.cols = append(m.cols, protColumnDigest(sums[j]))
	}
	for _, o := range out {
		m.first, m.count = o.first, o.count
		b := m.marshal()
		tail := binary.LittleEndian.AppendUint32(slices.Clone(b), uint32(len(b)))
		tail = append(tail, protTailMagic...)
		if _, err := o.f.WriteAt(b, 0); err != nil {
			return err
		}
		if _, err := o.f.WriteAt(tail, int64(len(b))+g.payload(o.first, o.count)); err != nil {
			return err
		}
		if err := o.f.Sync(); err != nil {
			return err
		}
	}
	fireTestHook("protect-before-publish")
	for _, o := range out {
		if err := os.Rename(o.f.Name(), filepath.Join(p.all[o.place].dir, o.name)); err != nil {
			return err
		}
		touched[o.place] = true
		st.Files++
		st.Written += g.fileLen(o.first, o.count, local)
	}
	st.Packs++
	st.PackBytes += g.size
	return nil
}

// ---- reading sets ----------------------------------------------------------------------------------------------------

type protSource struct {
	f   *os.File
	off int64 // of the column in f
}

// protReader reads a set's columns from its files, and from the pack where one is given. Every slice it returns
// hashed to the digest a sealed meta commits to.
type protReader struct {
	g     protGeom
	id    string
	src   [][]protSource // per column
	sums  [][][32]byte   // per column, nil unknown
	files []*os.File
	cache map[[2]int][]byte // ReadAt; at most protReadCache slices
	pace  func() error      // nil, or run between the rows of a rebuild
	read  int64             // slice bytes read
	// rebuilt counts the bytes protWritePack took from the set.
	rebuilt int64
	bad     int // slices refused
	missed  int // needed columns that row had to decode
}

