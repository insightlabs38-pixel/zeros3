// repDXreplayDirectory is a bounded exact positive accelerator local to one
// dependency-ordered replay table. On misses the existing parser owns errors.
type repDXreplayDirectory struct {
	index *repIXPrefixIndex
	wide []uint64
	thin []uint32
	presence []uint64
	rank []uint32
	ordinal []uint32
	mask uint32
	tagged bool
}

func repDXreplayShort(b []byte, k int) uint32 {
	switch k {
	case 2: return uint32(binary.BigEndian.Uint16(b))<<16
	case 3: return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8
	default: return binary.BigEndian.Uint32(b)
	}
}

func repDXreplayMix(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	return x ^ (x >> 16)
}

func repDXnewReplayDirectory(p *repIXPrefixIndex, streamBytes int, mode string) repDXreplayDirectory {
	d:=repDXreplayDirectory{index:p}
	k,n:=p.k0,len(p.ids)
	short:=n-p.collisions
	if mode=="base" || mode=="radix" || k<2 || k>4 || n<512 || n>1<<18 || short<n/3 ||
		streamBytes/k<max(4096,n) {
		return d
	}
	if mode=="rank" && k==2 {
		d.presence=make([]uint64,1024)
		d.rank=make([]uint32,1024)
		d.ordinal=make([]uint32,0,short)
		for _,i:=range p.order {
			if p.widths[i]!=2 {continue}
			key:=binary.BigEndian.Uint16(p.ids[i][:])
			d.presence[key>>6] |= 1 << (key&63)
			d.ordinal=append(d.ordinal,i)
		}
		var count uint32
		for j,mask:=range d.presence {d.rank[j]=count;count+=uint32(bits.OnesCount64(mask))}
		return d
	}
	m:=1<<bits.Len(uint((short*3+1)/2)-1)
	d.mask=uint32(m-1)
	if mode=="wide" {
		d.wide=make([]uint64,m)
	} else {
		d.thin=make([]uint32,m)
		d.tagged=n<=65535
	}
	for i,w:=range p.widths {
		if int(w)!=k {continue}
		key:=repDXreplayShort(p.ids[i][:],k)
		pos:=repDXreplayMix(key)&d.mask
		for attempts:=0;attempts<16;attempts++ {
			if d.wide!=nil {
				if d.wide[pos]==0 {d.wide[pos]=uint64(key)<<32|uint64(i+1);break}
			}else if d.thin[pos]==0 {
				v:=uint32(i+1)
				if d.tagged {v|=uint32(uint16(key>>8))<<16}
				d.thin[pos]=v
				break
			}
			pos=(pos+1)&d.mask
		}
	}
	return d
}

func (d *repDXreplayDirectory) get(b []byte) (uint32, []byte, error) {
	p:=d.index
	k:=p.k0
	if len(b)>=k {
		if d.presence!=nil {
			key:=binary.BigEndian.Uint16(b)
			bit:=uint64(1)<<(key&63)
			group:=key>>6
			present:=d.presence[group]
			if present&bit!=0 {
				return d.ordinal[d.rank[group]+uint32(bits.OnesCount64(present&(bit-1)))],b[2:],nil
			}
		} else if d.wide!=nil {
			key:=repDXreplayShort(b,k)
			pos:=repDXreplayMix(key)&d.mask
			for attempts:=0;attempts<16;attempts++ {
				v:=d.wide[pos]
				if v==0 {break}
				if uint32(v>>32)==key {return uint32(v)-1,b[k:],nil}
				pos=(pos+1)&d.mask
			}
		} else if d.thin!=nil {
			key:=repDXreplayShort(b,k)
			pos:=repDXreplayMix(key)&d.mask
			for attempts:=0;attempts<16;attempts++ {
				v:=d.thin[pos]
				if v==0 {break}
				if !d.tagged || uint16(v>>16)==uint16(key>>8) {
					if d.tagged{v=uint32(uint16(v))}
					i:=v-1
					if repDXreplayShort(p.ids[i][:],k)==key{return i,b[k:],nil}
				}
				pos=(pos+1)&d.mask
			}
		}
	}
	return p.Get(b)
}

// repDXreplayRadixPrefix groups the full lexicographic sort by one exact
// leading byte. It preserves the same prefix widths, including full duplicates.
func repDXreplayRadixPrefix(ids []repIXIdentity,k int)*repIXPrefixIndex {
	if len(ids)<4096{return repIXNewPrefixIndex(ids,k)}
	var count [257]int
	for i:=range ids{count[int(ids[i][0])+1]++}
	for i:=1;i<len(count);i++{count[i]+=count[i-1]}
	pos:=count
	order:=make([]uint32,len(ids))
	for i:=range ids{a:=ids[i][0];order[pos[a]]=uint32(i);pos[a]++}
	for i:=0;i<256;i++{
		slices.SortFunc(order[count[i]:count[i+1]],func(a,b uint32)int{return bytes.Compare(ids[a][1:],ids[b][1:])})
	}
	return repIXPrefixFromOrder(ids,k,order)
}
