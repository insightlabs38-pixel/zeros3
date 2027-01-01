type n5Meta struct {
	Dimensions  []int64 `json:"dimensions"`
	Block       []int64 `json:"blockSize"`
	DataType    string  `json:"dataType"`
	Compression struct {
		Type    string `json:"type"`
		UseZlib bool   `json:"useZlib"`
	} `json:"compression"`
}
type n5Source interface {
	Read(path string, max int64) ([]byte, error)
}
type n5ReadBudget struct {
	Input, Decoded, Output, Chunks int64
	Strict                         bool
}
type n5Receipt struct{ Metadata, Encoded, Decoded, Chunks, Missing int64 }

func n5Product(a []int64, max int64) (int64, error) {
	n := int64(1)
	for _, x := range a {
		if x < 0 || x > 0 && n > max/x {
			return 0, errors.New("geometry budget")
		}
		n *= x
	}
	return n, nil
}
func n5Width(s string) int64 {
	switch s {
	case "int8", "uint8":
		return 1
	case "int16", "uint16":
		return 2
	case "int32", "uint32", "float32":
		return 4
	case "int64", "uint64", "float64":
		return 8
	}
	return 0
}
func n5Decode(meta n5Meta, p []byte, want int64) ([]byte, error) {
	if want < 0 || want == math.MaxInt64 {
		return nil, errors.New("decode budget")
	}
	var rdr io.Reader
	var c io.Closer
	var input = bytes.NewReader(p)
	switch meta.Compression.Type {
	case "raw":
		if int64(len(p)) != want {
			return nil, errors.New("raw length")
		}
		return p, nil
	case "gzip":
		if meta.Compression.UseZlib {
			r, e := zlib.NewReader(input)
			if e != nil {
				return nil, e
			}
			rdr = r
			c = r
		} else {
			r, e := gzip.NewReader(input)
			if e != nil {
				return nil, e
			}
			r.Multistream(false)
			rdr = r
			c = r
		}
	case "bzip2":
		rdr = bzip2.NewReader(input)
	case "xz":
        return n5XZDecode(p,want)
    case "zstd":
        n,e:=imgZstdFrame(p);if e!=nil||n!=len(p){return nil,errors.New("N5 zstd frame")}
        return pqUnzstdCheck(p,int(want),nil,true)
	default:
		return nil, errors.New("unsupported codec")
	}
	if c != nil {
		defer c.Close()
	}
	b, e := io.ReadAll(io.LimitReader(rdr, want+1))
	if e != nil || int64(len(b)) != want || input.Len() != 0 {
		return nil, errors.New("decoded length or framing")
	}
	return b, nil
}
func n5Next(at, lo, hi []int64) bool {
	for i := len(at) - 1; i >= 0; i-- {
		at[i]++
		if at[i] < hi[i] {
			return true
		}
		at[i] = lo[i]
	}
	return false
}
func n5Select(src n5Source, lo, hi []int64, budget n5ReadBudget) (n5Meta, []byte, n5Receipt, error) {
	var m n5Meta
	var receipt n5Receipt
	fail := func(e error) (n5Meta, []byte, n5Receipt, error) { return m, nil, receipt, e }
	raw, e := src.Read("attributes.json", min(budget.Input, 1<<20))
	if e != nil {
		return fail(e)
	}
	receipt.Metadata=int64(len(raw));budget.Input -= receipt.Metadata
	if e = json.Unmarshal(raw, &m); e != nil {
		return fail(e)
	}
	rank := len(m.Dimensions)
	w := n5Width(m.DataType)
	if lo==nil&&hi==nil {lo=make([]int64,rank);hi=append([]int64(nil),m.Dimensions...)}
 if rank < 1 || rank > 16 || len(m.Block) != rank || len(lo) != rank || len(hi) != rank || w == 0 || budget.Output < 0 || budget.Decoded < 0 || budget.Input < 0 || budget.Chunks < 0 {
		return fail(errors.New("metadata or query geometry"))
	}
	shape, lgrid, hgrid := make([]int64, rank), make([]int64, rank), make([]int64, rank)
	for i := range rank {
		if m.Dimensions[i] < 0 || m.Block[i] < 1 || lo[i] < 0 || hi[i] < lo[i] || hi[i] > m.Dimensions[i] {
			return fail(errors.New("selection bounds"))
		}
		shape[i] = hi[i] - lo[i]
		lgrid[i] = lo[i] / m.Block[i]
		if shape[i] > 0 {
			hgrid[i] = (hi[i]-1)/m.Block[i] + 1
		}
	}
	if slices.Contains(shape,int64(0)){return m,[]byte{},receipt,nil}
 n, e := n5Product(shape, budget.Output/w)
	if e != nil {
		return fail(e)
	}
	if n > int64(int(^uint(0)>>1))/w {
		return fail(errors.New("address space"))
	}
	out := make([]byte, n*w)
	if n == 0 {
		return m, out, receipt, nil
	}
	grid := append([]int64(nil), lgrid...)
	for {
		if receipt.Chunks >= budget.Chunks {
			return fail(errors.New("chunk count budget"))
		}
		receipt.Chunks++
		names := make([]string, rank)
		start, clip := make([]int64, rank), make([]int64, rank)
		for i := range rank {
			names[i] = strconv.FormatInt(grid[i], 10)
			start[i] = grid[i] * m.Block[i]
			clip[i] = min(m.Block[i], m.Dimensions[i]-start[i])
		}
		raw, e = src.Read(strings.Join(names, "/"), budget.Input-receipt.Encoded)
		if os.IsNotExist(e) {
			receipt.Missing++
			if budget.Strict {
				return fail(e)
			}
		} else if e != nil {
			return fail(e)
		} else {
			receipt.Encoded += int64(len(raw))
			head := 4 + 4*rank
			if len(raw) < head || binary.BigEndian.Uint16(raw) != 0 || int(binary.BigEndian.Uint16(raw[2:])) != rank {
				return fail(errors.New("numeric mode 0 only"))
			}
			physical := make([]int64, rank)
			for i := range rank {
				physical[i] = int64(binary.BigEndian.Uint32(raw[4+i*4:]))
				if physical[i] < clip[i] || physical[i] > m.Block[i] {
					return fail(errors.New("physical edge geometry"))
				}
			}
			items, e := n5Product(physical, (budget.Decoded-receipt.Decoded)/w)
			if e != nil || items > int64(int(^uint(0)>>1))/w {
				return fail(errors.New("decoded capacity"))
			}
			want := items * w
			data, e := n5Decode(m, raw[head:], want)
			if e != nil {
				return fail(e)
			}
			receipt.Decoded += want
			a, z := make([]int64, rank), make([]int64, rank)
			for i := range rank {
				a[i] = max(lo[i], start[i])
				z[i] = min(hi[i], start[i]+clip[i])
			}
			at := append([]int64(nil), a...)
			for {
				var si, di int64
				for i := rank - 1; i >= 0; i-- {
					si = si*physical[i] + at[i] - start[i]
				}
				for i := range rank {
					di = di*shape[i] + at[i] - lo[i]
				}
				for j := int64(0); j < w; j++ {
					out[di*w+j] = data[si*w+w-1-j]
				}
				if !n5Next(at, a, z) {
					break
				}
			}
		}
		if !n5Next(grid, lgrid, hgrid) {
			break
		}
	}
	return m, out, receipt, nil
}



var xzBad = errors.New("unsupported or inconsistent embedded XZ stream")

type xzBlock struct {
	start, end, decoded, dict int
	check                     []byte
}
type xzFrame struct {
	kind   byte
	blocks []xzBlock
}

func xzVLI(b []byte, p *int) (uint64, error) {
	var n uint64
	for i := 0; i < 9; i++ {
		if *p >= len(b) {
			return 0, xzBad
		}
		x := b[*p]
		*p++
		n |= uint64(x&127) << uint(7*i)
		if x&128 == 0 {
			if i > 0 && x == 0 {
				return 0, xzBad
			}
			return n, nil
		}
	}
	return 0, xzBad
}
func xzZeros(b []byte) bool {
	for _, x := range b {
		if x != 0 {
			return false
		}
	}
	return true
}
func xzParse(b []byte, want, maxDict, maxBlocks int) (xzFrame, error) {
	var f xzFrame
	if want < 0 || maxDict < 0 || maxBlocks < 0 || len(b) < 24 || len(b)%4 != 0 || !bytes.Equal(b[:6], []byte{0xfd, '7', 'z', 'X', 'Z', 0}) || b[6] != 0 || crc32.ChecksumIEEE(b[6:8]) != binary.LittleEndian.Uint32(b[8:12]) {
		return f, xzBad
	}
	f.kind = b[7]
	checkSize := 0
	switch f.kind {
	case 0:
	case 1:
		checkSize = 4
	case 4:
		checkSize = 8
	case 10:
		checkSize = 32
	default:
		return f, xzBad
	}
	footer := b[len(b)-12:]
	if !bytes.Equal(footer[10:], []byte{'Y', 'Z'}) || !bytes.Equal(footer[8:10], b[6:8]) || crc32.ChecksumIEEE(footer[4:10]) != binary.LittleEndian.Uint32(footer[:4]) {
		return f, xzBad
	}
	indexSize := (uint64(binary.LittleEndian.Uint32(footer[4:8])) + 1) * 4
	if indexSize > uint64(len(b)-24) {
		return f, xzBad
	}
	iat := len(b) - 12 - int(indexSize)
	idx := b[iat : len(b)-12]
	if len(idx) < 8 || idx[0] != 0 || crc32.ChecksumIEEE(idx[:len(idx)-4]) != binary.LittleEndian.Uint32(idx[len(idx)-4:]) {
		return f, xzBad
	}
	idx = idx[:len(idx)-4]
	p := 1
	count, e := xzVLI(idx, &p)
	if e != nil || count > uint64(maxBlocks) || count > uint64((len(idx)-p)/2) {
		return f, xzBad
	}
	at, total := 12, 0
	for k := uint64(0); k < count; k++ {
		unp, e := xzVLI(idx, &p)
		if e != nil {
			return f, e
		}
		dec, e := xzVLI(idx, &p)
		if e != nil || dec > uint64(want-total) || unp > uint64(iat-at) || unp < 8+uint64(checkSize) {
			return f, xzBad
		}
		padded := (unp + 3) &^ uint64(3)
		if padded > uint64(iat-at) || at >= iat {
			return f, xzBad
		}
		end := at + int(padded)
		hs := (int(b[at]) + 1) * 4
		if b[at] == 0 || hs < 8 || uint64(hs+checkSize) >= unp {
			return f, xzBad
		}
		h := b[at : at+hs]
		if crc32.ChecksumIEEE(h[:hs-4]) != binary.LittleEndian.Uint32(h[hs-4:]) || h[1]&0x3f != 0 {
			return f, xzBad
		}
		payload := int(unp) - hs - checkSize
		hp := 2
		hdr := h[:hs-4]
		if h[1]&0x40 != 0 {
			v, e := xzVLI(hdr, &hp)
			if e != nil || v != uint64(payload) {
				return f, xzBad
			}
		}
		if h[1]&0x80 != 0 {
			v, e := xzVLI(hdr, &hp)
			if e != nil || v != dec {
				return f, xzBad
			}
		}
		id, e := xzVLI(hdr, &hp)
		if e != nil || id != 0x21 {
			return f, xzBad
		}
		n, e := xzVLI(hdr, &hp)
		if e != nil || n != 1 || hp >= len(hdr) {
			return f, xzBad
		}
		prop := uint(hdr[hp])
		hp++
		if prop > 28 || !xzZeros(hdr[hp:]) {
			return f, xzBad
		}
		dict := int64(2|prop&1) << uint(prop/2+11)
		if dict > int64(maxDict) || dict > math.MaxInt {
			return f, xzBad
		}
		ps, pe := at+hs, at+hs+payload
		if b[pe-1] != 0 || !xzZeros(b[pe:end-checkSize]) {
			return f, xzBad
		}
		f.blocks = append(f.blocks, xzBlock{ps, pe, int(dec), int(dict), b[end-checkSize : end]})
		total += int(dec)
		at = end
	}
	if at != iat || total != want || len(idx)-p > 3 || !xzZeros(idx[p:]) {
		return f, xzBad
	}
	return f, nil
}

var xzCRC = crc64.MakeTable(crc64.ECMA)

func xzCheck(kind byte, data, check []byte) bool {
	switch kind {
	case 0:
		return len(check) == 0
	case 1:
		return len(check) == 4 && crc32.ChecksumIEEE(data) == binary.LittleEndian.Uint32(check)
	case 4:
		return len(check) == 8 && crc64.Checksum(data, xzCRC) == binary.LittleEndian.Uint64(check)
	case 10:
		h := sha256.Sum256(data)
		return bytes.Equal(h[:], check)
	}
	return false
}

func n5XZDecode(p []byte,want int64)([]byte,error){
 if want<0||want>math.MaxInt{return nil,xzBad}
 f,e:=xzParse(p,int(want),patchMaxDict,4096);if e!=nil{return nil,e}
 out:=make([]byte,0,int(want))
 for _,b:=range f.blocks{
  z:=patchXZ{dict:b.dict}
  data,e:=z.decode(p[b.start:b.end-1],int64(b.decoded))
  if e!=nil||!xzCheck(f.kind,data,b.check){return nil,xzBad}
  out=append(out,data...)
 }
 return out,nil
}
type n5NativeSource struct{r *FileTreeReader;dir string}
func (s n5NativeSource)Read(p string,maxBytes int64)([]byte,error){
 if s.dir!=""{p=s.dir+"/"+p}
 i,e:=s.r.Stat(p);if e!=nil{return nil,e}
 if i.Type!=0||i.Size<0||i.Size>maxBytes||i.Size>math.MaxInt{return nil,errors.New("N5 physical file or input budget")}
 f,e:=s.r.Open(p);if e!=nil{return nil,e};b:=make([]byte,int(i.Size));if len(b)==0{return b,nil}
 n,e:=f.ReadAt(b,0);if e!=nil||n!=len(b){return nil,errors.Join(e,io.ErrUnexpectedEOF)};return b,nil
}
type N5ReadOptions struct{From,To []int64;MaxInputBytes,MaxDecodedBytes,MaxResultBytes,MaxChunks int64;RequireStored bool}
type N5ReadReceipt struct{
 Tree string `json:"tree"`;TreeGeneration uint64 `json:"tree_generation"`;TreeCommitment string `json:"tree_commitment"`
 DataType,Compression string;Dimensions,BlockShape,From,To []int64
 MetadataBytes,EncodedBytes,DecodedBytes,ResultBytes,Chunks,MissingChunks int64
 ResultSHA256 string
}
func (r *FileTreeReader) N5Read(dir string,o N5ReadOptions)([]byte,*N5ReadReceipt,error){
 if dir!=""&&(path.IsAbs(dir)||path.Clean(dir)!=dir||dir=="."||dir==".."||strings.HasPrefix(dir,"../")||strings.ContainsAny(dir,"\\\x00")){return nil,nil,errors.New("N5 directory")}
 if o.MaxInputBytes==0{o.MaxInputBytes=128<<20};if o.MaxDecodedBytes==0{o.MaxDecodedBytes=256<<20};if o.MaxResultBytes==0{o.MaxResultBytes=64<<20};if o.MaxChunks==0{o.MaxChunks=65536}
 if o.MaxInputBytes<1||o.MaxDecodedBytes<1||o.MaxDecodedBytes>=int64(math.MaxInt)-(1<<20)||o.MaxResultBytes<1||o.MaxChunks<1{return nil,nil,errors.New("N5 invalid budget")}
 m,b,s,e:=n5Select(n5NativeSource{r,dir},o.From,o.To,n5ReadBudget{o.MaxInputBytes,o.MaxDecodedBytes,o.MaxResultBytes,o.MaxChunks,o.RequireStored});if e!=nil{return nil,nil,e}
 if o.From==nil&&o.To==nil{o.From=make([]int64,len(m.Dimensions));o.To=m.Dimensions}
 p:=&N5ReadReceipt{Tree:r.root.Tree,TreeGeneration:r.root.Gen,TreeCommitment:fmt.Sprintf("%x",r.root.commit),DataType:m.DataType,Compression:m.Compression.Type,Dimensions:m.Dimensions,BlockShape:m.Block,From:o.From,To:o.To,MetadataBytes:s.Metadata,EncodedBytes:s.Encoded,DecodedBytes:s.Decoded,ResultBytes:int64(len(b)),Chunks:s.Chunks,MissingChunks:s.Missing,ResultSHA256:fmt.Sprintf("%x",sha256.Sum256(b))}
 if m.Compression.Type=="gzip"&&m.Compression.UseZlib{p.Compression="zlib"}
 return b,p,nil
}
func runN5Read(args []string){
 f:=flag.NewFlagSet("tree n5-read",flag.ExitOnError);db:=f.String("store","./zeros3-data","offline native store");gen:=f.Uint64("gen",0,"pinned native generation");from:=f.String("from","","inclusive coordinates");to:=f.String("to","","exclusive coordinates")
 var o N5ReadOptions
 f.Int64Var(&o.MaxInputBytes,"max-input-bytes",0,"metadata plus encoded input budget");f.Int64Var(&o.MaxDecodedBytes,"max-decoded-bytes",0,"aggregate decoded chunk bytes");f.Int64Var(&o.MaxResultBytes,"max-result-bytes",0,"selected result budget");f.Int64Var(&o.MaxChunks,"max-chunks",0,"selected grid positions budget");f.BoolVar(&o.RequireStored,"require-stored",false,"reject missing selected chunks");receipt:=f.Bool("receipt",false,"print receipt instead of C-order little-endian bytes")
 av:=recordsArgs(f,args);if len(av)<1||len(av)>2{treeFail(errors.New("provide TREE [PATH]"))};dir:="";if len(av)==2{dir=av[1]}
 parse:=func(s string)([]int64,error){if s==""{return nil,errors.New("N5 coordinates")};p:=strings.Split(s,",");if len(p)>16{return nil,errors.New("N5 rank")};v:=make([]int64,len(p));for i,x:=range p{n,e:=strconv.ParseInt(x,10,64);if e!=nil{return nil,e};v[i]=n};return v,nil}
 if *from!=""||*to!=""{var e error;o.From,e=parse(*from);treeFail(e);o.To,e=parse(*to);treeFail(e)}
 treeFail(func()error{if _,e:=os.Stat(filepath.Join(*db,"FORMAT.json"));e!=nil{return e};lock,e:=acquireStoreLock(*db,false);if e!=nil{return e};defer lock.release();s,e:=OpenStoreShared(*db);if e!=nil{return e};defer s.Close();r,e:=s.FileTreeOpenReader(av[0],*gen);if e!=nil{return e};defer r.Close();b,p,e:=r.N5Read(dir,o);if e!=nil{return e};if *receipt{return ckShow(os.Stdout,p)};n,e:=os.Stdout.Write(b);if e==nil&&n!=len(b){return io.ErrShortWrite};return e}())
}
