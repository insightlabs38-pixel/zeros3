package main

import (
	"encoding/binary"
	"fmt"
	"math"
)

type pqGeoDecl3121 struct {
	Kind                 int16
	CRS                  string
	HasCRS, HasAlgorithm bool
	Algorithm            int32
}
type pqGeoStat3121 struct {
	Present bool
	Mask    uint16
	Bounds  [8]float64
	Types   []int32
}
type pqGeoRow3121 struct {
	Column int
	Group  int
	Stat   pqGeoStat3121
}
type pqGeoView3121 struct {
	Columns map[int]pqGeoDecl3121
	Rows    []pqGeoRow3121
}

// Additional explicit footer walk only. Existing generic parser and storage
// recipe behavior are not changed or interpreted as a spatial truth proof.
func pqGeoInspect3121(f *repPQFile, maxCols, maxStats, maxTypes, maxCRS int) (pqGeoView3121, error) {
	out := pqGeoView3121{Columns: map[int]pqGeoDecl3121{}}
	if maxCols < 0 || maxStats < 0 || maxTypes < 0 || maxCRS < 0 {
		return out, fmt.Errorf("geo budget")
	}
	r := repTCNewReader(f.Raw, f.lim.Thrift)
	err := r.Struct(func(id int16, t repTCType) error {
		switch {
		case id == 2 && t == repTCList:
			et, n, e := r.ListHeader()
			if e != nil {
				return e
			}
			if et != repTCStruct {
				return fmt.Errorf("geo schema type")
			}
			ordinal := 0
			for i := 0; i < n; i++ {
				leaf := false
				var d pqGeoDecl3121
				e = r.Struct(func(id int16, t repTCType) error {
					if id == 1 && t == repTCI32 {
						v, e := r.I32()
						leaf = true
						if e == nil && v < 0 {
							return fmt.Errorf("geo physical type")
						}
						return e
					}
					if id != 10 || t != repTCStruct {
						return r.Skip(t)
					}
					count := 0
					e := r.Struct(func(uid int16, ut repTCType) error {
						count++
						if uid != 17 && uid != 18 {
							return r.Skip(ut)
						}
						if ut != repTCStruct || d.Kind != 0 {
							return fmt.Errorf("geo logical shape")
						}
						d.Kind = uid
						return r.Struct(func(fid int16, ft repTCType) error {
							switch {
							case fid == 1 && ft == repTCBinary:
								if d.HasCRS {
									return fmt.Errorf("duplicate CRS")
								}
								x, e := r.Binary()
								if e != nil {
									return e
								}
								if len(x) > maxCRS {
									return fmt.Errorf("geo CRS budget")
								}
								maxCRS -= len(x)
								d.CRS = string(x)
								d.HasCRS = true
								return nil
							case fid == 2 && ft == repTCI32 && uid == 18:
								if d.HasAlgorithm {
									return fmt.Errorf("duplicate geography algorithm")
								}
								x, e := r.I32()
								d.Algorithm = x
								d.HasAlgorithm = true
								return e
							}
							return r.Skip(ft)
						})
					})
					if e != nil {
						return e
					}
					if d.Kind != 0 && count != 1 {
						return fmt.Errorf("geo logical union")
					}
					return nil
				})
				if e != nil {
					return e
				}
				if d.Kind != 0 {
					if !leaf || ordinal >= len(f.Columns) || f.Columns[ordinal].Phys != repPQTByteArr || maxCols == 0 {
						return fmt.Errorf("geo column identity/budget")
					}
					maxCols--
					out.Columns[ordinal] = d
				}
				if leaf {
					ordinal++
				}
			}
			if ordinal != len(f.Columns) {
				return fmt.Errorf("geo leaf count")
			}
			return nil
		case id == 4 && t == repTCList:
			et, n, e := r.ListHeader()
			if e != nil {
				return e
			}
			if et != repTCStruct || n != len(f.RowGroups) {
				return fmt.Errorf("geo row groups")
			}
			for gi := 0; gi < n; gi++ {
				e = r.Struct(func(id int16, t repTCType) error {
					if id != 1 || t != repTCList {
						return r.Skip(t)
					}
					et, n, e := r.ListHeader()
					if e != nil {
						return e
					}
					if et != repTCStruct || n != len(f.Columns) {
						return fmt.Errorf("geo chunks")
					}
					for ci := 0; ci < n; ci++ {
						var st pqGeoStat3121
						e = r.Struct(func(id int16, t repTCType) error {
							if id != 3 || t != repTCStruct {
								return r.Skip(t)
							}
							return r.Struct(func(id int16, t repTCType) error {
								if id != 17 || t != repTCStruct {
									return r.Skip(t)
								}
								if st.Present || maxStats == 0 {
									return fmt.Errorf("geo stats duplicate/budget")
								}
								st.Present = true
								maxStats--
								return r.Struct(func(id int16, t repTCType) error {
									switch {
									case id == 1 && t == repTCStruct:
										if st.Mask != 0 {
											return fmt.Errorf("duplicate geo box")
										}
										return r.Struct(func(id int16, t repTCType) error {
											if id < 1 || id > 8 || t != repTCDouble {
												return r.Skip(t)
											}
											bit := uint16(1) << uint(id-1)
											if st.Mask&bit != 0 || r.Remaining() < 8 {
												return fmt.Errorf("geo box field")
											}
											st.Mask |= bit
											st.Bounds[id-1] = math.Float64frombits(binary.LittleEndian.Uint64(r.b[r.pos:]))
											r.pos += 8
											return nil
										})
									case id == 2 && t == repTCList:
										if st.Types != nil {
											return fmt.Errorf("duplicate geo types")
										}
										et, n, e := r.ListHeader()
										if e != nil {
											return e
										}
										if et != repTCI32 || n > maxTypes {
											return fmt.Errorf("geo type budget")
										}
										maxTypes -= n
										st.Types = make([]int32, n)
										for i := range st.Types {
											x, e := r.I32()
											if e != nil {
												return e
											}
											st.Types[i] = x
										}
										return nil
									}
									return r.Skip(t)
								})
							})
						})
						if e != nil {
							return e
						}
						if st.Present {
							out.Rows = append(out.Rows, pqGeoRow3121{ci, gi, st})
						}
					}
					return nil
				})
				if e != nil {
					return e
				}
			}
			return nil
		}
		return r.Skip(t)
	})
	if err != nil {
		return out, err
	}
	if r.Remaining() != 0 {
		return out, fmt.Errorf("geo trailing footer")
	}
	for _, x := range out.Rows {
		d, ok := out.Columns[x.Column]
		if !ok {
			return out, fmt.Errorf("stats without geo column")
		}
		st := x.Stat
		if st.Mask != 0 {
			if st.Mask&15 != 15 || st.Mask&48 != 0 && st.Mask&48 != 48 || st.Mask&192 != 0 && st.Mask&192 != 192 {
				return out, fmt.Errorf("incomplete geo bounds")
			}
			for i, v := range st.Bounds {
				if st.Mask&(1<<uint(i)) != 0 && (math.IsNaN(v) || math.IsInf(v, 0)) {
					return out, fmt.Errorf("nonfinite geo bounds")
				}
			}
			if d.Kind == 17 && st.Bounds[0] > st.Bounds[1] || st.Bounds[2] > st.Bounds[3] || st.Mask&48 != 0 && st.Bounds[4] > st.Bounds[5] || st.Mask&192 != 0 && st.Bounds[6] > st.Bounds[7] {
				return out, fmt.Errorf("reversed geo bounds")
			}
		}
	}
	return out, nil
}
