#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
ha=s.index("func (s *Store) historyRows(")
hb=s.index("// ListVersions returns",ha)
pa=s.index("func (s *Store) PlanHistoryPrune(")
pb=s.index("// buildPruneFrames",pa)
oldrows,oldplan=s[ha:hb],s[pa:pb]
assert ha<hb<pa<pb
def sub(x,a,b):
    if x.count(a)!=1:
        raise ValueError(a)
    return x.replace(a,b,1)

rows=sub(oldrows,"""func (s *Store) historyRows(bucket, prefix, only string) (map[string][]*historyVersionEntry, error) {
	out := map[string][]*historyVersionEntry{}""","""func (s *Store) historyRows(bucket, prefix, only string) (map[string][]*historyVersionEntry, error) {
	rows, _, _, err := s.historyRowsWithProtectedCount(bucket, prefix, only, 0)
	return rows, err
}

// historyRowsWithProtectedCount omits validated persisted rows that cannot
// contribute any selected version. Single-key and overlay reads stay on
// their normal decoder. Keep zero disables this optimization.
func (s *Store) historyRowsWithProtectedCount(bucket, prefix, only string, keep int) (map[string][]*historyVersionEntry, int, int, error) {
	out := map[string][]*historyVersionEntry{}
	protectedKeys, protectedVersions := 0, 0""")
rows=sub(rows,"return out, nil","return out, 0, 0, nil")
rows=sub(rows,"return out, err\n\t}","return out, 0, 0, err\n\t}")
rows=sub(rows,"return nil, err\n\t}","return nil, 0, 0, err\n\t}")
rows=sub(rows,"""	for v.next() && bytes.HasPrefix(v.key, []byte(lo)) {
		l, err := v.value()""","""	var uuidBuf [36]byte
	scratch := uuidBuf[:0]
	for v.next() && bytes.HasPrefix(v.key, []byte(lo)) {
		if keep > 0 && v.from < 0 {
			n, rest, ok := countProtectedHistory(v.payload, v.base.t.g.strs, scratch, keep)
			scratch = rest
			if ok {
				protectedKeys++
				protectedVersions += n
				continue
			}
			// Use value when the cheaper check cannot validate the row. The
			// ordinary decoder remains responsible for exact error semantics.
		}
		l, err := v.value()""")
rows=sub(rows,"return nil, s.nsFailed(err)","return nil, 0, 0, s.nsFailed(err)")
rows=sub(rows,"return out, s.nsFailed(v.err)","return out, protectedKeys, protectedVersions, s.nsFailed(v.err)")
rows+="""func countProtectedHistory(payload []byte, strs []string, scratch []byte, keep int) (int, []byte, bool) {
	n, width := binary.Uvarint(payload)
	if keep < 1 || width < 1 || n == 0 || n > uint64(len(payload)) || n > uint64(keep) {
		return 0, scratch, false
	}
	scratch, err := historyRoots(payload, scratch, strs, func([]byte, [32]byte) {})
	return int(n), scratch, err == nil
}

"""
plan=sub(oldplan,"snap, err := s.historyRows(opt.Bucket, opt.Prefix, opt.Key)","""keep := 0
	if opt.KeepLast != nil {
		keep = *opt.KeepLast
	}
	snap, protectedKeys, protectedVersions, err := s.historyRowsWithProtectedCount(opt.Bucket, opt.Prefix, opt.Key, keep)""")
plan=sub(plan,"keys := slices.Sorted(maps.Keys(snap))","""res.KeysMatched += protectedKeys
	res.HistoricalExamined += protectedVersions
	keys := slices.Sorted(maps.Keys(snap))""")
Path(sys.argv[2]).write_text(s[:ha]+rows+s[hb:pa]+plan+s[pb:])
if len(sys.argv)==4:
    oldrows=oldrows.replace(") historyRows(",") ma3154StockHistoryRows(",1)
    oldplan=oldplan.replace(") PlanHistoryPrune(",") ma3154StockPlan(",1)
    oldplan=oldplan.replace("s.historyRows(","s.ma3154StockHistoryRows(",1)
    Path(sys.argv[3]).write_text('package main\nimport ("bytes";"errors";"maps";"slices";"strings";"time")\n'+oldrows+oldplan)
