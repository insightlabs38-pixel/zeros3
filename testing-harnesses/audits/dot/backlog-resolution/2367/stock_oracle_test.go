package main
import("encoding/json";"fmt";"maps";"slices")
func (s *consumeState) stockFiles2367(every bool) (put, add map[string][]byte, err error) {
	put, add = map[string][]byte{}, map[string][]byte{}
	for i := range s.shards {
		if !every && !s.dirty[i] && !s.newIDs[i] {
			continue
		}
		if err := s.get(i); err != nil {
			return nil, nil, err
		}
		if every || s.dirty[i] {
			keys := slices.Sorted(maps.Keys(s.shards[i]))
			var b []byte
			for _, k := range keys {
				line, err := json.Marshal(s.shards[i][k])
				if err != nil {
					return nil, nil, err
				}
				b = append(append(b, line...), '\n')
			}
			put[fmt.Sprintf("state/%02x.jsonl", i)] = b
		}
		if s.path[1] == nil || !every && !s.newIDs[i] {
			continue
		}
		from := s.added[i]
		if every {
			from = 0
		}
		var t []byte
		for _, id := range s.order[i][from:] {
			t = append(append(t, id...), '\n')
		}
		if name := fmt.Sprintf("ids/%02x.txt", i); every || from == 0 {
			put[name] = t
		} else if len(t) > 0 {
			add[name] = t
		}
	}
	return put, add, nil
}
