package main

import (
	"encoding/json"
	"math"
	"slices"
)

type cSelector struct {
	Kind, Name        string
	Indices, Vertices []int64
	Lo, Hi            json.RawMessage
}

func cPositions(axis map[string]any, s cSelector, maxN int64) ([]int64, error) {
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
func cProject(r *niReader, m cInfo, selectors []cSelector) ([]int64, [][]int64, []byte, error) {
	rank := len(m.Shape)
	if len(selectors) != rank {
		return nil, nil, nil, cErr("selector rank")
	}
	w := int64(niWidth(m.Nifti.DataType))
	shape := make([]int64, rank)
	positions := make([][]int64, rank)
	runs := make([][]cRun, rank)
	var e error
	maxN := min(r.lim.Output/w, int64(math.MaxInt))
	for i := range rank {
		positions[i], e = cPositions(m.Axes[i], selectors[i], maxN)
		if e != nil {
			return nil, nil, nil, e
		}
		shape[i] = int64(len(positions[i]))
		runs[i] = cRuns(positions[i])
	}
	if slices.Contains(shape, int64(0)) {
		return shape, positions, []byte{}, nil
	}
	n, e := niProd(shape)
	if e != nil || n > maxN {
		return nil, nil, nil, cErr("projection output")
	}
	out := make([]byte, n*w)
	var selected []cRun
	var visit func(int) error
	visit = func(i int) error {
		if i < rank {
			for _, a := range runs[i] {
				selected = append(selected, a)
				if e := visit(i + 1); e != nil {
					return e
				}
				selected = selected[:len(selected)-1]
			}
			return nil
		}
		lo, hi := []int64{0, 0, 0, 0}, []int64{1, 1, 1, 1}
		size := make([]int64, rank)
		for j, a := range selected {
			lo = append(lo, a.lo)
			hi = append(hi, a.hi)
			size[j] = a.hi - a.lo
		}
		b, e := r.selection(m.Nifti, lo, hi)
		if e != nil {
			return e
		}
		at := make([]int64, rank)
		zero := make([]int64, rank)
		src := int64(0)
		for {
			dst := int64(0)
			for j, a := range selected {
				dst = dst*shape[j] + a.dst + at[j]
			}
			copy(out[dst*w:dst*w+w], b[src:src+w])
			src += w
			if !niNext(at, zero, size) {
				break
			}
		}
		return nil
	}
	if e := visit(0); e != nil {
		return nil, nil, nil, e
	}
	return shape, positions, out, nil
}
