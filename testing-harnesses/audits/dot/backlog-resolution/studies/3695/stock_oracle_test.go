package main
import("errors";"sort";"slices";"fmt";"os";"path/filepath")
func (s *Store) planTierMoveIndex3695(opt tierMoveOptions) ([]TierMoveItem, error) {
	if opt.From == opt.To {
		return nil, errors.New("tier move: -from and -to must differ")
	}
	ids := opt.IDs
	st := s.packSnap()
	if opt.All {
		ids = nil
		for _, p := range st.packs {
			if p.tier == opt.From && !p.open {
				ids = append(ids, p.id)
			}
		}
	} else if len(ids) == 0 {
		return nil, errors.New("tier move: name packs with -pack, or pass -all to move every pack in the source tier")
	}
	sort.Strings(ids)
	ids = slices.Compact(ids)
	type key struct{tier tier;id string}
 by:=make(map[key]*packInfo,len(st.packs))
 for i:=range st.packs{p:=&st.packs[i];k:=key{p.tier,p.id};if by[k]==nil{by[k]=p}}
 find:=func(t tier,id string)*packInfo{return by[key{t,id}]}
	var items []TierMoveItem
	for _, id := range ids {
		if !isPackFileName(id + packFileSuffix) {
			return nil, fmt.Errorf("tier move: %q is not a pack id", id)
		}
		src := find(opt.From, id)
		if src == nil {
			if dst := find(opt.To, id); dst != nil {
				items = append(items, TierMoveItem{ID: id, Size: dst.size, Records: dst.records, Action: "already-moved"})
				continue
			}
			return nil, fmt.Errorf("tier move: pack %s is not in the %s tier", id, opt.From)
		}
		action := "move"
		if _, err := os.Stat(filepath.Join(tierPackDir(s.root, opt.To), id+packFileSuffix)); err == nil {
			action = "adopt-target"
		}
		items = append(items, TierMoveItem{ID: id, Size: src.size, Records: src.records, Action: action})
	}
	return items, nil
}

