package main

import (
	"context"
	"encoding/binary"
	"fmt"
)

func backlog4214StockTemplate(ctx context.Context, a []ExactKeyPageEntry, l ExactKeyPageLimits) ([]byte, error) {
	ids := map[string]int{}
	var templates [][]byte
	var prior [][]int64
	var body []byte
	var headerBytes int64
	for _, entry := range a {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		q := exactKeySplit(entry.Key)
		p := exactKeyTemplateWire(q.literals)
		id, ok := ids[string(p)]
		if !ok {
			if int64(len(p)) > l.PayloadBytes-headerBytes {
				return nil, fmt.Errorf("key page: template budget")
			}
			id = len(templates)
			ids[string(p)] = id
			templates = append(templates, p)
			prior = append(prior, make([]int64, len(q.values)))
			headerBytes += int64(len(p))
		}
		body = binary.AppendUvarint(body, uint64(id))
		for i, v := range q.values {
			body = binary.AppendUvarint(body, uint64(q.widths[i]))
			body = binary.AppendUvarint(body, exactKeyZigzag(v-prior[id][i]))
			prior[id][i] = v
		}
		body = exactKeyPostings(body, entry)
		if int64(len(body)) > l.PayloadBytes-headerBytes {
			return nil, fmt.Errorf("key page: payload budget")
		}
	}
	b := binary.AppendUvarint(nil, uint64(len(templates)))
	if int64(len(b))+headerBytes > l.PayloadBytes-int64(len(body)) {
		return nil, fmt.Errorf("key page: payload budget")
	}
	for _, t := range templates {
		b = append(b, t...)
	}
	return append(b, body...), nil
}
