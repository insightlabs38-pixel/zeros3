package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"math"
	"strconv"
	"strings"
)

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
