#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
start=s.index('func scrubSealedPacks(')
owner_scrub=s[start:s.index('func listPackInventory(',start)]
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new,1)
once('func scrubSealedPacks(','''const maxScrubIssues = 256

func compareScrubPosition(a, b packScrubIssue) int {
	if n := cmp.Compare(a.Pack, b.Pack); n != 0 {
		return n
	}
	if n := cmp.Compare(a.Offset, b.Offset); n != 0 {
		return n
	}
	return cmp.Compare(a.Kind, b.Kind)
}

func comparePackScrubIssue(a, b packScrubIssue) int {
	if n := compareScrubPosition(a, b); n != 0 {
		return n
	}
	x, y := -1, -1
	if a.Record != nil {
		x = *a.Record
	}
	if b.Record != nil {
		y = *b.Record
	}
	if n := cmp.Compare(x, y); n != 0 {
		return n
	}
	return cmp.Compare(a.Detail, b.Detail)
}

// Keep the canonical prefix, not whichever workers happened to finish first.
// The largest retained issue is at the root of the bounded max heap.
func recordPackScrubIssue(r *packScrubReport, id, kind string, ordinal int, record packEntry, err error) {
	r.IssueCount++
	issue := packScrubIssue{Pack: id, Kind: kind, Offset: record.off}
	rows := r.Issues
	if len(rows) == maxScrubIssues {
		// Most dropped events can be rejected without constructing strings
		// or making their ordinal escape.
		root := rows[0]
		if compareScrubPosition(issue, root) > 0 {
			return
		}
	}
	issue.Detail = err.Error()
	if ordinal >= 0 {
		ordinalCopy := ordinal
		issue.Record = &ordinalCopy
	}
	if len(rows) == maxScrubIssues && comparePackScrubIssue(issue, rows[0]) >= 0 {
		return
	}
	if ordinal >= 0 {
		issue.SHA256, issue.Length = hex.EncodeToString(record.sha[:]), record.logical
	}
	if len(rows) < maxScrubIssues {
		r.Issues = append(rows, issue)
		rows = r.Issues
		for i := len(rows)-1; i > 0; {
			parent := (i-1)/2
			if comparePackScrubIssue(rows[parent], rows[i]) >= 0 {
				break
			}
			rows[parent], rows[i] = rows[i], rows[parent]
			i = parent
		}
		return
	}
	rows[0] = issue
	for i := 0; ; {
		child := 2*i+1
		if child >= len(rows) {
			break
		}
		if child+1 < len(rows) && comparePackScrubIssue(rows[child+1], rows[child]) > 0 {
			child++
		}
		if comparePackScrubIssue(rows[i], rows[child]) >= 0 {
			break
		}
		rows[i], rows[child] = rows[child], rows[i]
		i = child
	}
}

func scrubSealedPacks(''')
once('''	const maxScrubIssues = 256
	var mu sync.Mutex''','''	var mu sync.Mutex''')
once('''		p := files[i]
		report := func(kind string, ordinal int, record packEntry, err error) {
			issue := packScrubIssue{Pack: p.scrubID(), Kind: kind, Detail: err.Error()}
			if ordinal >= 0 {
				issue.Record, issue.SHA256 = &ordinal, hex.EncodeToString(record.sha[:])
				issue.Offset, issue.Length = record.off, record.logical
			}
			mu.Lock()
			result.IssueCount++
			if len(result.Issues) < maxScrubIssues {
				result.Issues = append(result.Issues, issue)
			}
			mu.Unlock()
		}''','''		p := files[i]
		var id string
		report := func(kind string, ordinal int, record packEntry, err error) {
			mu.Lock()
			if id == "" { id = p.scrubID() }
			recordPackScrubIssue(&result, id, kind, ordinal, record, err)
			mu.Unlock()
		}''')
once('''	slices.SortFunc(result.Issues, func(a, b packScrubIssue) int {
		if n := cmp.Compare(a.Pack, b.Pack); n != 0 {
			return n
		}
		if n := cmp.Compare(a.Offset, b.Offset); n != 0 {
			return n
		}
		return cmp.Compare(a.Kind, b.Kind)
	})''','''	slices.SortFunc(result.Issues, comparePackScrubIssue)''')
Path(sys.argv[2]).write_text(s)

if len(sys.argv) == 4:
    original = owner_scrub.replace("func scrubSealedPacks(", "func ma3150StockScrub(", 1)
    Path(sys.argv[3]).write_text('package main\n\nimport ("cmp";"encoding/hex";"errors";"fmt";"os";"slices";"sync")\n\n'+original)
