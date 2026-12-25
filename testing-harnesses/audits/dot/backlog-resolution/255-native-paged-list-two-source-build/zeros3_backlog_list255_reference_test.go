package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"slices"
)

func listAppend255NoOld(ref *listRef, add []byte, get listGetter) (listRef, []segRecord, error) {
	var edge [listMaxLevel + 1][]byte // the rows of ref's last node of each level
	var edgeSum [listMaxLevel + 1][32]byte
	top, held := -1, int64(0)
	if ref != nil {
		top, held = int(ref.level), ref.rows
		for r := *ref; ; r = listChild(edge[r.level][len(edge[r.level])-listChildRow:], r.level-1) {
			data, err := get(&r)
			if err != nil {
				return listRef{}, nil, err
			}
			if edge[r.level], err = parseListNode(&r, data); err != nil {
				return listRef{}, nil, err
			}
			edgeSum[r.level] = r.sum
			if r.level == 0 {
				break
			}
		}
	}
	if len(add) == 0 || held+int64(len(add)/manifestBinChunk) > listMaxRows {
		return listRef{}, nil, errors.New("chunk list: nothing to add, or too long")
	}
	var nodes []segRecord
	for level := 0; level <= listMaxLevel; level++ {
		size := (&listRef{level: uint8(level)}).rowSize()
		old := edge[level]
		if level > 0 && len(old) > 0 { // its last child is the edge below, which add replaces
			old = old[:len(old)-size]
		}
		rows := add
		if len(old) != 0 {
			rows = append(slices.Clip(old), add...)
		}
		add = nil
		var last listRef
		for made := 0; len(rows) > 0; made++ {
			n, r := 0, listRef{level: uint8(level)}
			for {
				row := rows[n*size:]
				if level == 0 {
					r.rows, r.bytes = r.rows+1, r.bytes+int64(binary.LittleEndian.Uint32(row[32:]))
				} else {
					c := listChild(row, 0)
					r.rows, r.bytes = r.rows+c.rows, r.bytes+c.bytes
				}
				if n++; len(rows) == n*size || n == listNodeMax || n >= listNodeMin && binary.LittleEndian.Uint32(row)%listNodeCut == 0 {
					break
				}
			}
			data := make([]byte, listNodeHeader, listNodeHeader+n*size)
			copy(data, listNodeMagic)
			data[4] = byte(level)
			data = append(data, rows[:n*size]...)
			rows = rows[n*size:]
			r.sum, r.n = sha256.Sum256(data), uint32(len(data))
			if made > 0 || r.sum != edgeSum[level] {
				nodes = append(nodes, segRecord{sum: r.sum, data: data})
			}
			add, last = appendListChild(add, &r), r
		}
		if level >= top && len(add) == listChildRow {
			return last, nodes, nil
		}
	}
	return listRef{}, nil, errors.New("chunk list: too many levels")
}

func listAppend255Split(ref *listRef, add []byte, get listGetter) (listRef, []segRecord, error) {
	var edge [listMaxLevel + 1][]byte // the rows of ref's last node of each level
	var edgeSum [listMaxLevel + 1][32]byte
	top, held := -1, int64(0)
	if ref != nil {
		top, held = int(ref.level), ref.rows
		for r := *ref; ; r = listChild(edge[r.level][len(edge[r.level])-listChildRow:], r.level-1) {
			data, err := get(&r)
			if err != nil {
				return listRef{}, nil, err
			}
			if edge[r.level], err = parseListNode(&r, data); err != nil {
				return listRef{}, nil, err
			}
			edgeSum[r.level] = r.sum
			if r.level == 0 {
				break
			}
		}
	}
	if len(add) == 0 || held+int64(len(add)/manifestBinChunk) > listMaxRows {
		return listRef{}, nil, errors.New("chunk list: nothing to add, or too long")
	}
	var nodes []segRecord
	for level := 0; level <= listMaxLevel; level++ {
		size := (&listRef{level: uint8(level)}).rowSize()
		old := edge[level]
		if level > 0 && len(old) > 0 { // its last child is the edge below, which add replaces
			old = old[:len(old)-size]
		}
		rows := add
		add = nil
		var last listRef
		for made := 0; len(old)+len(rows) > 0; made++ {
			n, r := 0, listRef{level: uint8(level)}
			for {
				var row []byte
				if pos := n * size; pos < len(old) {
					row = old[pos:]
				} else {
					row = rows[pos-len(old):]
				}
				if level == 0 {
					r.rows, r.bytes = r.rows+1, r.bytes+int64(binary.LittleEndian.Uint32(row[32:]))
				} else {
					c := listChild(row, 0)
					r.rows, r.bytes = r.rows+c.rows, r.bytes+c.bytes
				}
				if n++; len(old)+len(rows) == n*size || n == listNodeMax || n >= listNodeMin && binary.LittleEndian.Uint32(row)%listNodeCut == 0 {
					break
				}
			}
			data := make([]byte, listNodeHeader, listNodeHeader+n*size)
			copy(data, listNodeMagic)
			data[4] = byte(level)
			take := min(len(old), n*size)
			data = append(data, old[:take]...)
			old = old[take:]
			data = append(data, rows[:n*size-take]...)
			rows = rows[n*size-take:]
			r.sum, r.n = sha256.Sum256(data), uint32(len(data))
			if made > 0 || r.sum != edgeSum[level] {
				nodes = append(nodes, segRecord{sum: r.sum, data: data})
			}
			add, last = appendListChild(add, &r), r
		}
		if level >= top && len(add) == listChildRow {
			return last, nodes, nil
		}
	}
	return listRef{}, nil, errors.New("chunk list: too many levels")
}
