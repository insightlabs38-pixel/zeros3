package main
import("bytes";"errors";"os";"path/filepath";"fmt";"crypto/sha256";"encoding/binary";"slices")
func protEncodePackRank3715(mode string,path, id string, g protGeom, local bool, p *protPlaces, ps *protSet, have map[int]int, st *protEncodeStats, touched map[int]bool) error {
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
        var ranked []int
        if mode=="hash"{
            type entry struct{i int;score [32]byte}
            ranks:=make([]entry,n)
            for j:=range n{var key [36]byte;copy(key[:32],raw[:]);binary.BigEndian.PutUint32(key[32:],uint32(j));ranks[j]=entry{1+j,sha256.Sum256(key[:])}}
            slices.SortFunc(ranks,func(a,b entry)int{return bytes.Compare(a.score[:],b.score[:])})
            for _,q:=range ranks{ranked=append(ranked,q.i)}
        }
        if mode=="adaptive"{
            // Advisory rotation: affine permutation for prime domain counts;
            // low-cost SHA-seeded integer shuffle for other counts. No proof
            // or content identity is replaced by the integer generator.
            prime:=n>1
            for d:=2;d*d<=n;d++{if n%d==0{prime=false;break}}
            if prime{
                stride:=1+int(binary.BigEndian.Uint64(raw[8:16])%uint64(n-1))
                for i:=range n{ranked=append(ranked,1+(start+stride*i)%n)}
            }else{
                for i:=range n{ranked=append(ranked,i+1)}
                state:=binary.BigEndian.Uint64(raw[8:16])
                next:=func()uint64{state+=0x9e3779b97f4a7c15;v:=state;v=(v^(v>>30))*0xbf58476d1ce4e5b9;v=(v^(v>>27))*0x94d049bb133111eb;return v^(v>>31)}
                for i:=n-1;i>0;i--{
                    bound:=uint64(i+1);rem:=(-bound)%bound;var v uint64
                    for{v=next();if rem==0||v < -rem{break}}
                    j:=int(v%bound);ranked[i],ranked[j]=ranked[j],ranked[i]
                }
            }
        }
        var offsets []int
        if mode=="cyclic"{switch n{case 7:offsets=[]int{0,2,6};case 19:offsets=[]int{0,6,9,10,12,17};case 24:offsets=[]int{0,3,9,13,14,15,17,21,22};default:return errors.New("unqualified reference geometry")}}

		for j := range g.k + g.m {
			if _, ok := have[j]; ok || g.colBytes(j) == 0 {
				continue
			}
			at := -1
            order:=ranked
            if mode=="cyclic"{
                for t:=range len(offsets){order=append(order,1+(start+offsets[(j+t)%len(offsets)])%n)}
                for t:=range n{c:=1+(start+t)%n;if !slices.Contains(order,c){order=append(order,c)}}
            }
            for _,c:=range order{if !busy[c]&&(at<0||loads[p.all[c].group]<loads[p.all[at].group]){at=c}}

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
