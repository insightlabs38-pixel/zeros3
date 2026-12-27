package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

func stockAskRemote2406(root string, rep *mendReport, all bool) {
	var sides []string
	if all {
		sides = storeSidecars(root)
	} else {
		sides = slices.Sorted(maps.Keys(rep.asked))
	}
	if len(sides) == 0 {
		return
	}
	rr := &mendRemote{}
	rep.Remote = rr
	keys := map[string][]remoteSidecar{}
	for _, rel := range sides {
		side, err := readRemoteSidecar(filepath.Join(root, rel))
		if err == nil {
			keys[side.Key] = append(keys[side.Key], side)
		}
	}
	rs, down := remoteStoreFor(root)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		rr.Objects++
		var ids []string
		for _, side := range keys[key] {
			ids = append(ids, side.ID)
		}
		what := key + " (pack " + strings.Join(ids, ", ") + ")"
		err := down // once the bucket does not answer, the others are not asked
		var size int64
		if err == nil {
			size, err = rs.head(ctx, key)
		}
		switch {
		case errors.Is(err, errRemoteMissing):
			rep.list(&rr.Missing, what+": the bucket has no such object")
		case err != nil:
			down = err
			rep.list(&rr.Unavailable, what+": "+err.Error())
		case size != keys[key][0].ObjectSize:
			rep.list(&rr.Missing, fmt.Sprintf("%s: the bucket has an object of %d bytes there, the sidecar names %d", what, size, keys[key][0].ObjectSize))
		default:
			rr.Present++
		}
	}
}
