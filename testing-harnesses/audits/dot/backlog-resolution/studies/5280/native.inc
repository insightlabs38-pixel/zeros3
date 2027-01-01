type cDoc struct {
	XMLName xml.Name `xml:"CIFTI"`
	Version string   `xml:"Version,attr"`
	Maps    []cMap   `xml:"Matrix>MatrixIndicesMap"`
}
type cVolume struct {
	Dimensions string `xml:"VolumeDimensions,attr"`
	Transform  struct {
		Exponent int    `xml:"MeterExponent,attr"`
		Text     string `xml:",chardata"`
	} `xml:"TransformationMatrixVoxelIndicesIJKtoXYZ"`
}
type cModel struct {
	Offset, Count int64
	IndexOffset   int64  `xml:"IndexOffset,attr"`
	IndexCount    int64  `xml:"IndexCount,attr"`
	Type          string `xml:"ModelType,attr"`
	Name          string `xml:"BrainStructure,attr"`
	Vertices      int64  `xml:"SurfaceNumberOfVertices,attr"`
	VoxelText     string `xml:"VoxelIndicesIJK"`
	VertexText    string `xml:"VertexIndices"`
}
type cSurface struct {
	Name  string `xml:"BrainStructure,attr"`
	Count int64  `xml:"SurfaceNumberOfVertices,attr"`
}
type cParcel struct {
	Name     string `xml:"Name,attr"`
	Voxels   string `xml:"VoxelIndicesIJK"`
	Vertices []struct {
		Name string `xml:"BrainStructure,attr"`
		Text string `xml:",chardata"`
	} `xml:"Vertices"`
}
type cNamed struct {
	Name string `xml:"MapName"`
	Meta []struct {
		Name  string `xml:"Name"`
		Value string `xml:"Value"`
	} `xml:"MetaData>MD"`
	Labels []struct {
		Key  string  `xml:"Key,attr"`
		R    float64 `xml:"Red,attr"`
		G    float64 `xml:"Green,attr"`
		B    float64 `xml:"Blue,attr"`
		A    float64 `xml:"Alpha,attr"`
		Name string  `xml:",chardata"`
	} `xml:"LabelTable>Label"`
}
type cMap struct {
	Dims                    string     `xml:"AppliesToMatrixDimension,attr"`
	Type                    string     `xml:"IndicesMapToDataType,attr"`
	Volume                  *cVolume   `xml:"Volume"`
	Models                  []cModel   `xml:"BrainModel"`
	Surfaces                []cSurface `xml:"Surface"`
	Parcels                 []cParcel  `xml:"Parcel"`
	Named                   []cNamed   `xml:"NamedMap"`
	SeriesCount             int64      `xml:"NumberOfSeriesPoints,attr"`
	SeriesExponent          int        `xml:"SeriesExponent,attr"`
	SeriesStart, SeriesStep float64
	Start                   float64 `xml:"SeriesStart,attr"`
	Step                    float64 `xml:"SeriesStep,attr"`
	Unit                    string  `xml:"SeriesUnit,attr"`
}

func cErr(s string) error { return fmt.Errorf("CIFTI: %s", s) }
func cInts(s string, comma bool) ([]int64, error) {
	var parts []string
	if comma {
		parts = strings.Split(s, ",")
	} else {
		parts = strings.Fields(s)
	}
	out := make([]int64, 0, len(parts))
	for _, p := range parts {
		v, e := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, nil
}
func cVoxels(text string, shape []int64) ([][3]int64, error) {
	x, e := cInts(text, false)
	if e != nil || len(x)%3 != 0 || len(x) > 0 && len(shape) != 3 {
		return nil, cErr("voxel geometry")
	}
	out := make([][3]int64, 0, len(x)/3)
	for i := 0; i < len(x); i += 3 {
		var v [3]int64
		for j := range 3 {
			if x[i+j] < 0 || x[i+j] >= shape[j] {
				return nil, cErr("voxel bounds")
			}
			v[j] = x[i+j]
		}
		out = append(out, v)
	}
	return out, nil
}
func cVolumeInfo(m cMap) ([]int64, [][]float64, error) {
	if m.Volume == nil {
		return nil, nil, nil
	}
	shape, e := cInts(m.Volume.Dimensions, true)
	if e != nil || len(shape) != 3 || shape[0] < 1 || shape[1] < 1 || shape[2] < 1 {
		return nil, nil, cErr("volume shape")
	}
	p := strings.Fields(m.Volume.Transform.Text)
	if len(p) != 16 {
		return nil, nil, cErr("transform shape")
	}
	a := make([][]float64, 4)
	scale := math.Pow10(m.Volume.Transform.Exponent + 3)
	if !niFinite(scale) || scale == 0 {
		return nil, nil, cErr("transform scale")
	}
	for i := range 4 {
		a[i] = make([]float64, 4)
		for j := range 4 {
			v, e := strconv.ParseFloat(p[4*i+j], 64)
			if e != nil || !niFinite(v) {
				return nil, nil, cErr("transform value")
			}
			if i < 3 {
				v *= scale
			}
			if !niFinite(v) {
				return nil, nil, cErr("transform overflow")
			}
			a[i][j] = v
		}
	}
	return shape, a, nil
}
func cAxis(m cMap, n int64) (map[string]any, error) {
	if n < 0 {
		return nil, cErr("axis size")
	}
	d := map[string]any{"size": n}
	switch m.Type {
	case "CIFTI_INDEX_TYPE_BRAIN_MODELS":
		shape, a, e := cVolumeInfo(m)
		if e != nil {
			return nil, e
		}
		names := []string{}
		voxels := [][3]int64{}
		vertices := []int64{}
		nv := map[string]int64{}
		for _, b := range m.Models {
			if b.IndexOffset != int64(len(names)) || b.IndexCount <= 0 || b.IndexCount > n-int64(len(names)) || b.Name == "" {
				return nil, cErr("brain model extent")
			}
			switch b.Type {
			case "CIFTI_MODEL_TYPE_VOXELS":
				v, e := cVoxels(b.VoxelText, shape)
				if e != nil || int64(len(v)) != b.IndexCount {
					return nil, cErr("voxel count")
				}
				voxels = append(voxels, v...)
				for range v {
					vertices = append(vertices, -1)
				}
			case "CIFTI_MODEL_TYPE_SURFACE":
				v, e := cInts(b.VertexText, false)
				if e != nil || int64(len(v)) != b.IndexCount || b.Vertices < 1 {
					return nil, cErr("vertex count")
				}
				if prior, ok := nv[b.Name]; ok && prior != b.Vertices {
					return nil, cErr("surface size")
				}
				nv[b.Name] = b.Vertices
				for _, x := range v {
					if x < 0 || x >= b.Vertices {
						return nil, cErr("vertex bounds")
					}
					vertices = append(vertices, x)
					voxels = append(voxels, [3]int64{-1, -1, -1})
				}
			default:
				return nil, cErr("brain model type")
			}
			for i := int64(0); i < b.IndexCount; i++ {
				names = append(names, b.Name)
			}
		}
		if int64(len(names)) != n {
			return nil, cErr("brain coverage")
		}
		d["type"] = "BrainModelAxis"
		d["names"] = names
		d["voxel"] = voxels
		d["vertex"] = vertices
		d["nvertices"] = nv
		d["volume_shape"] = shape
		d["affine"] = a
	case "CIFTI_INDEX_TYPE_PARCELS":
		shape, a, e := cVolumeInfo(m)
		if e != nil {
			return nil, e
		}
		nv := map[string]int64{}
		for _, s := range m.Surfaces {
			if s.Name == "" || s.Count < 1 || nv[s.Name] != 0 {
				return nil, cErr("surface declaration")
			}
			nv[s.Name] = s.Count
		}
		if int64(len(m.Parcels)) != n {
			return nil, cErr("parcels count")
		}
		names := []string{}
		voxels := [][][3]int64{}
		vertices := []map[string][]int64{}
		for _, p := range m.Parcels {
			names = append(names, p.Name)
			v, e := cVoxels(p.Voxels, shape)
			if e != nil {
				return nil, e
			}
			voxels = append(voxels, v)
			row := map[string][]int64{}
			for _, x := range p.Vertices {
				cap, ok := nv[x.Name]
				_, dup := row[x.Name]
				q, e := cInts(x.Text, false)
				if !ok || dup || e != nil {
					return nil, cErr("parcel surface")
				}
				for _, j := range q {
					if j < 0 || j >= cap {
						return nil, cErr("parcel vertex bounds")
					}
				}
				row[x.Name] = q
			}
			vertices = append(vertices, row)
		}
		d["type"] = "ParcelsAxis"
		d["names"] = names
		d["voxels"] = voxels
		d["vertices"] = vertices
		d["nvertices"] = nv
		d["volume_shape"] = shape
		d["affine"] = a
	case "CIFTI_INDEX_TYPE_SERIES":
		scale := math.Pow10(m.SeriesExponent)
		if m.SeriesCount != n || !niFinite(scale) || !niFinite(m.Start*scale) || !niFinite(m.Step*scale) || m.Unit == "" {
			return nil, cErr("series geometry")
		}
		d["type"] = "SeriesAxis"
		d["start"] = m.Start * scale
		d["step"] = m.Step * scale
		d["unit"] = m.Unit
	case "CIFTI_INDEX_TYPE_SCALARS", "CIFTI_INDEX_TYPE_LABELS":
		if int64(len(m.Named)) != n {
			return nil, cErr("named map count")
		}
		names := []string{}
		meta := []map[string]string{}
		labels := []map[string]any{}
		for _, a := range m.Named {
			names = append(names, a.Name)
			mm := map[string]string{}
			for _, v := range a.Meta {
				if _, dup := mm[v.Name]; dup {
					return nil, cErr("duplicate metadata")
				}
				mm[v.Name] = v.Value
			}
			meta = append(meta, mm)
			lab := map[string]any{}
			for _, l := range a.Labels {
				if _, dup := lab[l.Key]; dup {
					return nil, cErr("duplicate label")
				}
				for _, x := range []float64{l.R, l.G, l.B, l.A} {
					if !niFinite(x) || x < 0 || x > 1 {
						return nil, cErr("label color")
					}
				}
				lab[l.Key] = []any{l.Name, []float64{l.R, l.G, l.B, l.A}}
			}
			labels = append(labels, lab)
		}
		d["type"] = "ScalarAxis"
		d["names"] = names
		d["meta"] = meta
		if m.Type == "CIFTI_INDEX_TYPE_LABELS" {
			d["type"] = "LabelAxis"
			d["labels"] = labels
		}
	default:
		return nil, cErr("unsupported axis mapping")
	}
	return d, nil
}

type cInfo struct {
	Nifti    niInfo
	Shape    []int64
	Axes     []map[string]any
	XMLSHA   string
	XMLBytes int
	Intent   int32
}

func cOpen(r *niReader, p string) (cInfo, error) {
	var out cInfo
	m, e := r.open(p)
	if e != nil {
		return out, e
	}
	if m.Version != 2 || m.Pair || len(m.Shape) < 6 || len(m.Shape) > 7 || m.Shape[0] != 1 || m.Shape[1] != 1 || m.Shape[2] != 1 || m.Shape[3] != 1 {
		return out, cErr("matrix physical shape")
	}
	shape := m.Shape[4:]
	var order binary.ByteOrder = binary.LittleEndian
	if m.BigEndian {
		order = binary.BigEndian
	}
	buf, e := r.read(p, 504, 4)
	if e != nil {
		return out, e
	}
	intent := int32(order.Uint32(buf))
	if intent < 3000 || intent > 3099 {
		return out, cErr("intent")
	}
	var raw []byte
	for _, ext := range m.Extensions {
		if ext.Code != 32 {
			continue
		}
		if raw != nil {
			return out, cErr("duplicate matrix extension")
		}
		raw, e = r.read(p, ext.Offset+8, ext.Size-8)
		if e != nil {
			return out, e
		}
		raw = bytes.TrimRight(raw, "\x00")
	}
	if len(raw) == 0 {
		return out, cErr("missing XML")
	}
	var doc cDoc
	if e = xml.Unmarshal(raw, &doc); e != nil || doc.Version != "2" && doc.Version != "2.0" {
		return out, cErr("XML version")
	}
	axes := make([]map[string]any, len(shape))
	for _, m := range doc.Maps {
		dim, e := cInts(m.Dims, true)
		if e != nil || len(dim) == 0 {
			return out, cErr("axis map")
		}
		for _, i := range dim {
			if i < 0 || i >= int64(len(shape)) || axes[i] != nil {
				return out, cErr("axis duplicate or bounds")
			}
			axes[i], e = cAxis(m, shape[i])
			if e != nil {
				return out, e
			}
		}
	}
	for _, a := range axes {
		if a == nil {
			return out, cErr("missing axis")
		}
	}
	return cInfo{m, shape, axes, fmt.Sprintf("%x", sha256.Sum256(raw)), len(raw), intent}, nil
}

type CiftiSelector struct {
	Kind, Name        string
	Indices, Vertices []int64
	Lo, Hi            json.RawMessage
}

func cPositions(axis map[string]any, s CiftiSelector, maxN int64) ([]int64, error) {
	n, ok := axis["size"].(int64)
	if !ok || n < 0 || maxN < 0 {
		return nil, cErr("axis size")
	}
	var out []int64
	add := func(i int64) error {
		if i < 0 || i >= n || int64(len(out)) >= maxN || len(out) > 0 && i <= out[len(out)-1] {
			return cErr("projection order/budget")
		}
		out = append(out, i)
		return nil
	}
	switch s.Kind {
	case "all":
		if n > maxN {
			return nil, cErr("projection position limit")
		}
		out = make([]int64, int(n))
		for i := range out {
			out[i] = int64(i)
		}
	case "indices":
		for _, i := range s.Indices {
			if e := add(i); e != nil {
				return nil, e
			}
		}
	case "name", "structure":
		names, ok := axis["names"].([]string)
		if !ok || s.Kind == "structure" && axis["type"] != "BrainModelAxis" {
			return nil, cErr("semantic name axis")
		}
		for i, name := range names {
			if name == s.Name {
				if e := add(int64(i)); e != nil {
					return nil, e
				}
			}
		}
	case "surface":
		names, ok := axis["names"].([]string)
		vertices, vok := axis["vertex"].([]int64)
		if !ok || !vok {
			return nil, cErr("surface axis")
		}
		allowed := map[int64]bool{}
		for _, v := range s.Vertices {
			if v < 0 {
				return nil, cErr("surface vertex")
			}
			allowed[v] = true
		}
		for i, v := range vertices {
			if v >= 0 && names[i] == s.Name && allowed[v] {
				if e := add(int64(i)); e != nil {
					return nil, e
				}
			}
		}
	case "voxel-box":
		names, ok := axis["names"].([]string)
		voxels, vok := axis["voxel"].([][3]int64)
		if !ok || !vok {
			return nil, cErr("voxel axis")
		}
		var lo, hi []int64
		if e := json.Unmarshal(s.Lo, &lo); e != nil {
			return nil, e
		}
		if e := json.Unmarshal(s.Hi, &hi); e != nil {
			return nil, e
		}
		if len(lo) != 3 || len(hi) != 3 {
			return nil, cErr("voxel box")
		}
		for j := range 3 {
			if lo[j] < 0 || hi[j] < lo[j] {
				return nil, cErr("voxel box bounds")
			}
		}
		for i, v := range voxels {
			if names[i] != s.Name {
				continue
			}
			inside := true
			for j := range 3 {
				inside = inside && v[j] >= lo[j] && v[j] < hi[j]
			}
			if inside {
				if e := add(int64(i)); e != nil {
					return nil, e
				}
			}
		}
	case "series":
		start, ok := axis["start"].(float64)
		step, sok := axis["step"].(float64)
		if !ok || !sok || n > maxN {
			return nil, cErr("series reference scan budget")
		}
		var lo, hi float64
		if e := json.Unmarshal(s.Lo, &lo); e != nil {
			return nil, e
		}
		if e := json.Unmarshal(s.Hi, &hi); e != nil {
			return nil, e
		}
		if !niFinite(lo) || !niFinite(hi) || hi < lo {
			return nil, cErr("series bounds")
		}
		for i := int64(0); i < n; i++ {
			t := start + float64(i)*step
			if !niFinite(t) {
				return nil, cErr("series coordinate")
			}
			if t >= lo && t < hi {
				if e := add(i); e != nil {
					return nil, e
				}
			}
		}
	default:
		return nil, cErr("selector type")
	}
	if out == nil {
		out = []int64{}
	}
	return out, nil
}

type cRun struct{ lo, hi, dst int64 }

func cRuns(pos []int64) []cRun {
	var out []cRun
	for i, p := range pos {
		if len(out) > 0 && out[len(out)-1].hi == p {
			out[len(out)-1].hi++
		} else {
			out = append(out, cRun{p, p + 1, int64(i)})
		}
	}
	return out
}

type CiftiReadOptions struct{Selectors []CiftiSelector;MaxInputBytes,MaxDecodedBytes,MaxResultBytes,MaxMetadataBytes,MaxRanges,MaxRunProducts int64;ScaledFloat64,InspectOnly bool}
type CiftiAxisRun struct{Start,End,OutputStart int64}
type CiftiReadReceipt struct{
 Tree string `json:"tree"`;TreeGeneration uint64 `json:"tree_generation"`;TreeCommitment string `json:"tree_commitment"`
 Nifti niInfo;MatrixShape,ResultShape []int64;Intent int32;XMLSHA256 string;XMLBytes int;Axes []map[string]any;SelectedAxisRuns [][]CiftiAxisRun
 OutputRepresentation,RawSHA256,ResultSHA256 string;LogicalInputBytes,GzipDecodedBytes,MetadataBytes,ResultBytes,RangeReads int64
}
func cAxisPlanNative(axis map[string]any,s CiftiSelector,maxN int64)([]cRun,int64,error){
 n,ok:=axis["size"].(int64);if !ok||n<0{return nil,0,cErr("axis size")}
 contiguous:=func(lo,hi int64)([]cRun,int64,error){if lo<0||hi<lo||hi>n||hi-lo>maxN{return nil,0,cErr("projection size")};if lo==hi{return []cRun{},0,nil};return []cRun{{lo,hi,0}},hi-lo,nil}
 if s.Kind=="all"{return contiguous(0,n)}
 if s.Kind=="series"{
  start,ok:=axis["start"].(float64);step,k:=axis["step"].(float64);var lo,hi float64
  if !ok||!k||json.Unmarshal(s.Lo,&lo)!=nil||json.Unmarshal(s.Hi,&hi)!=nil||!niFinite(lo)||!niFinite(hi)||hi<lo||!niFinite(start)||!niFinite(step){return nil,0,cErr("series selector")}
  if n==0{return contiguous(0,0)};at:=func(i int64)float64{return start+float64(i)*step};if !niFinite(at(n-1)){return nil,0,cErr("series extent")}
  if step==0{if lo<=start&&start<hi{return contiguous(0,n)};return contiguous(0,0)}
  search:=func(pred func(float64)bool)int64{l,h:=int64(0),n;for l<h{i:=l+(h-l)/2;if pred(at(i)){h=i}else{l=i+1}};return l}
  if step>0{return contiguous(search(func(v float64)bool{return v>=lo}),search(func(v float64)bool{return v>=hi}))}
  return contiguous(search(func(v float64)bool{return v<hi}),search(func(v float64)bool{return v<lo}))
 }
 positions,e:=cPositions(axis,s,maxN);if e!=nil{return nil,0,e};return cRuns(positions),int64(len(positions)),nil
}
func cProjectNative(r *niReader,m cInfo,selectors []CiftiSelector,maxProducts int64)([]int64,[][]CiftiAxisRun,[]byte,error){
 rank:=len(m.Shape);if len(selectors)==0{selectors=make([]CiftiSelector,rank);for i:=range selectors{selectors[i].Kind="all"}};if len(selectors)!=rank{return nil,nil,nil,cErr("selector rank")}
 w:=int64(niWidth(m.Nifti.DataType));maxN:=min(r.lim.Output/w,int64(math.MaxInt));shape:=make([]int64,rank);runs:=make([][]cRun,rank);receipts:=make([][]CiftiAxisRun,rank);count:=make([]int64,rank)
 for i:=range rank{var e error;runs[i],shape[i],e=cAxisPlanNative(m.Axes[i],selectors[i],maxN);if e!=nil{return nil,nil,nil,e};receipts[i]=make([]CiftiAxisRun,0,len(runs[i]));for _,a:=range runs[i]{receipts[i]=append(receipts[i],CiftiAxisRun{a.lo,a.hi,a.dst})};count[i]=int64(len(runs[i]))}
 if slices.Contains(shape,int64(0)){return shape,receipts,[]byte{},nil}
 n,e:=niProd(shape);if e!=nil||n>maxN{return nil,nil,nil,cErr("projection output bound")}
 products,e:=niProd(count);if e!=nil||products>maxProducts{return nil,nil,nil,cErr("projection product budget")}
 bounds:=func(selected []cRun)([]int64,[]int64,[]int64){lo,hi:=[]int64{0,0,0,0},[]int64{1,1,1,1};size:=make([]int64,rank);for i,a:=range selected{lo=append(lo,a.lo);hi=append(hi,a.hi);size[i]=a.hi-a.lo};return lo,hi,size}
 if products==1{one:=make([]cRun,rank);for i:=range rank{one[i]=runs[i][0]};lo,hi,_:=bounds(one);b,e:=r.selection(m.Nifti,lo,hi);return shape,receipts,b,e}
 out:=make([]byte,n*w);selected:=make([]cRun,0,rank);var visit func(int)error
 visit=func(i int)error{if i<rank{for _,a:=range runs[i]{selected=append(selected,a);if e:=visit(i+1);e!=nil{return e};selected=selected[:len(selected)-1]};return nil}
  lo,hi,size:=bounds(selected);b,e:=r.selection(m.Nifti,lo,hi);if e!=nil{return e};at:=make([]int64,rank);zero:=make([]int64,rank);src:=int64(0)
  for{dst:=int64(0);for j,a:=range selected{dst=dst*shape[j]+a.dst+at[j]};copy(out[dst*w:dst*w+w],b[src:src+w]);src+=w;if !niNext(at,zero,size){break}};return nil
 }
 if e=visit(0);e!=nil{return nil,nil,nil,e};return shape,receipts,out,nil
}
func(r *FileTreeReader) CiftiRead(p string,o CiftiReadOptions)([]byte,*CiftiReadReceipt,error){
 if o.MaxInputBytes==0{o.MaxInputBytes=128<<20};if o.MaxDecodedBytes==0{o.MaxDecodedBytes=256<<20};if o.MaxResultBytes==0{o.MaxResultBytes=64<<20};if o.MaxMetadataBytes==0{o.MaxMetadataBytes=16<<20};if o.MaxRanges==0{o.MaxRanges=65536};if o.MaxRunProducts==0{o.MaxRunProducts=65536}
 if o.MaxInputBytes<1||o.MaxDecodedBytes<1||o.MaxDecodedBytes>=math.MaxInt64||o.MaxResultBytes<1||o.MaxMetadataBytes<1||o.MaxRanges<1||o.MaxRunProducts<1||o.InspectOnly&&(len(o.Selectors)>0||o.ScaledFloat64){return nil,nil,cErr("invalid query or budget")}
 core:=&niReader{src:niNativeSource{r},lim:niBudget{o.MaxInputBytes,o.MaxDecodedBytes,o.MaxResultBytes,o.MaxMetadataBytes,o.MaxRanges},cached:map[string][]byte{}}
 m,e:=cOpen(core,p);if e!=nil{return nil,nil,e};receipt:=&CiftiReadReceipt{Tree:r.root.Tree,TreeGeneration:r.root.Gen,TreeCommitment:fmt.Sprintf("%x",r.root.commit),Nifti:m.Nifti,MatrixShape:m.Shape,Intent:m.Intent,XMLSHA256:m.XMLSHA,XMLBytes:m.XMLBytes,Axes:m.Axes}
 var data []byte
 if o.InspectOnly{receipt.OutputRepresentation="semantic axis metadata only"}else{
  if o.ScaledFloat64{w:=int64(niWidth(m.Nifti.DataType));core.lim.Output=min(core.lim.Output,o.MaxResultBytes/8*w)}
  shape,positions,b,e:=cProjectNative(core,m,o.Selectors,o.MaxRunProducts);if e!=nil{return nil,nil,e};receipt.ResultShape=shape;receipt.SelectedAxisRuns=positions;receipt.RawSHA256=fmt.Sprintf("%x",sha256.Sum256(b));data=b;receipt.OutputRepresentation="raw numeric matrix C-order little-endian"
  if o.ScaledFloat64{data,e=niScale(b,m.Nifti,o.MaxResultBytes);if e!=nil{return nil,nil,e};receipt.OutputRepresentation="scaled float64 matrix C-order little-endian"};receipt.ResultSHA256=fmt.Sprintf("%x",sha256.Sum256(data))
 }
 receipt.LogicalInputBytes,receipt.GzipDecodedBytes,receipt.MetadataBytes,receipt.ResultBytes,receipt.RangeReads=core.stats.Input,core.stats.Decoded,core.stats.Metadata,int64(len(data)),core.stats.Reads
 return data,receipt,nil
}
func runCiftiRead(args []string){
 f:=flag.NewFlagSet("tree cifti-read",flag.ExitOnError);db:=f.String("store","./zeros3-data","offline native store");gen:=f.Uint64("gen",0,"pinned native generation");sel:=f.String("selectors","","JSON axis selectors");receipt:=f.Bool("receipt",false,"print receipt instead of matrix bytes");var o CiftiReadOptions
 f.BoolVar(&o.InspectOnly,"inspect",false,"inspect semantic axis metadata without matrix output");f.BoolVar(&o.ScaledFloat64,"scaled-f64",false,"explicit float64 scale");f.Int64Var(&o.MaxInputBytes,"max-input-bytes",0,"physical input budget");f.Int64Var(&o.MaxDecodedBytes,"max-decoded-bytes",0,"gzip decoded budget");f.Int64Var(&o.MaxResultBytes,"max-result-bytes",0,"selected output budget");f.Int64Var(&o.MaxMetadataBytes,"max-metadata-bytes",0,"header/XML metadata budget");f.Int64Var(&o.MaxRanges,"max-ranges",0,"physical range calls");f.Int64Var(&o.MaxRunProducts,"max-run-products",0,"Cartesian region count budget")
 av:=recordsArgs(f,args);if len(av)!=2{treeFail(cErr("provide TREE PATH"))};if *sel!=""{treeFail(json.Unmarshal([]byte(*sel),&o.Selectors))}
 treeFail(func()error{if _,e:=os.Stat(filepath.Join(*db,"FORMAT.json"));e!=nil{return e};lock,e:=acquireStoreLock(*db,false);if e!=nil{return e};defer lock.release();s,e:=OpenStoreShared(*db);if e!=nil{return e};defer s.Close();r,e:=s.FileTreeOpenReader(av[0],*gen);if e!=nil{return e};defer r.Close();b,p,e:=r.CiftiRead(av[1],o);if e!=nil{return e};if *receipt||o.InspectOnly{return ckShow(os.Stdout,p)};n,e:=os.Stdout.Write(b);if e==nil&&n!=len(b){return io.ErrShortWrite};return e}())
}
