package main
import("bytes";"encoding/json";"fmt";"strings")
func (s *consumeState) stockGet2340(i int) error {
	if s.loaded[i] {
		return nil
	}
	s.shards[i], s.ids[i], s.loaded[i] = map[string]*consumeEntry{}, map[string]bool{}, true
	if s.load == nil {
		return nil
	}
	ents, ids, err := s.load(i)
	if err != nil {
		return err
	}
	for n, line := range bytes.Split(ents, []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		e := &consumeEntry{}
		if err := json.Unmarshal(line, e); err != nil {
			return fmt.Errorf("consume: shard %02x, line %d: %w", i, n+1, err)
		}
		s.shards[i][e.K] = e
	}
	s.size[i] = int64(len(ents))
	for _, id := range strings.Split(string(ids), "\n") {
		if id != "" {
			s.ids[i][id], s.order[i] = true, append(s.order[i], id)
		}
	}
	s.added[i] = len(s.order[i])
	return nil
}
