package main

import (
	"cmp"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
)

func scrubSealedPacks1079Stock(root string, format int, maxBytes int64, workers int, after string) (packScrubReport, error) {
	files, err := listPackInventory(root, format)
	if err != nil {
		return packScrubReport{}, err
	}
	var result packScrubReport
	if after != "" {
		i := slices.IndexFunc(files, func(p packInventoryFile) bool { return p.scrubID() == after })
		if i < 0 {
			return result, errors.New("scrub cursor is absent from the current sealed inventory")
		}
		result.Last = after
		files = files[i+1:]
	}
	for i, p := range files {
		fi, err := os.Stat(p.path)
		if err != nil {
			return result, fmt.Errorf("scrub: assigning %s: %w", p.scrubID(), err)
		}
		if maxBytes > 0 && fi.Size() > maxBytes-result.AssignedBytes {
			result.Next, result.NextBytes = p.scrubID(), fi.Size()
			files = files[:i]
			break
		}
		result.AssignedBytes += fi.Size()
		result.Last = p.scrubID()
	}
	const maxScrubIssues = 256
	var mu sync.Mutex
	result.Packs = len(files)
	parallelFor(len(files), workers, 1, func(i int) {
		p := files[i]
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
		}
		info, _, _ := verifyPackFileReport(p.path, nil, report)
		if info.id != "" && info.id+packFileSuffix != p.name {
			report("pack-name", -1, packEntry{}, errors.New("published file name differs from the declared pack identity"))
		}
		mu.Lock()
		result.IndexedRecords += info.records
		mu.Unlock()
	})
	slices.SortFunc(result.Issues, func(a, b packScrubIssue) int {
		if n := cmp.Compare(a.Pack, b.Pack); n != 0 {
			return n
		}
		if n := cmp.Compare(a.Offset, b.Offset); n != 0 {
			return n
		}
		return cmp.Compare(a.Kind, b.Kind)
	})
	return result, nil
}
