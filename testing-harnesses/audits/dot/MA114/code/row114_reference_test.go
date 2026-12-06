package main

func row114Reference(set uint8, v uint32) (table int, row uint32, ok bool) {
	if v == 0 {
		return -1, 0, true
	}
	switch {
	case set < repCLNumTables:
		return int(set), v, true
	case set >= repCLSetCoded0 && set < repCLSetCoded0+repCLNumCoded, set == repCLSetEmbType:
		fam := int(set) - repCLSetCoded0
		if set == repCLSetEmbType {
			fam = repCLCTypeDefOrRef
		}
		t, r, ok := repCLDecodeCoded(fam, v)
		if !ok || r == 0 {
			return -1, 0, false
		}
		if set == repCLSetEmbType && t == repCLTTypeSpec {
			return -1, 0, false
		}
		return t, r, true
	}
	t, r := int(v>>24), v&0xffffff
	if r == 0 {
		return -1, 0, false
	}
	for _, x := range repCLSetTables(set) {
		if x == t {
			return t, r, true
		}
	}
	return -1, 0, false
}

// Port source: zeros3-z3/clrz3/slots.go
// ValOf is the inverse of RowOf.
func val114Reference(set uint8, table int, row uint32) (uint32, bool) {
	if row == 0 {
		return 0, true
	}
	switch {
	case set < repCLNumTables:
		if int(set) != table {
			return 0, false
		}
		return row, true
	case set >= repCLSetCoded0 && set < repCLSetCoded0+repCLNumCoded, set == repCLSetEmbType:
		fam := int(set) - repCLSetCoded0
		if set == repCLSetEmbType {
			fam = repCLCTypeDefOrRef
		}
		return repCLEncodeCoded(fam, table, row)
	}
	for _, x := range repCLSetTables(set) {
		if x == table {
			if row > 0xffffff {
				return 0, false
			}
			return uint32(table)<<24 | row, true
		}
	}
	return 0, false
}
