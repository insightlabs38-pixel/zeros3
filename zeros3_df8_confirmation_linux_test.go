//go:build linux

package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestDF8FrozenConfirmation(t *testing.T) {
	root := os.Getenv("ZEROS3_DF8_CONFIRMATION")
	if root == "" {
		t.Skip("requires independently pinned DF8 confirmation inputs")
	}
	fixtures := df8Fixtures(t, "confirmation")
	families := slices.Sorted(maps.Keys(fixtures))
	lanes := []string{"cdc", "archive", "archive-read", "gf2", "dense-adjacent", "relative-adjacent", "relative-oldest", "mixed",
		"detached-tape", "detached-overlap-shared", "factor-relative-bit-spans", "hierarchical-bit-spans"}
	reverse := os.Getenv("ZEROS3_DF8_REVERSE") == "1"
	if reverse {
		slices.Reverse(families)
		slices.Reverse(lanes)
	}
	for _, family := range families {
		t.Run(family, func(t *testing.T) {
			var inputs []df8Compressed
			var objects []df0Object
			var streams []*repDFStream
			for i, f := range fixtures[family] {
				wire, off, st := f.read(t, root)
				inputs = append(inputs, df8Compressed{wire, off, st})
				objects = append(objects, df0Object{key: fmt.Sprintf("version/%02d", i), raw: wire})
				streams = append(streams, st)
				df8AnalyzeObject(t, f, wire, off, st)
			}
			df8Coverage(t, family, streams, 128, df8Shape)
			df8FieldCoverage(t, family, streams, 128)
			counts := []int{2, len(inputs)}
			if reverse {
				slices.Reverse(counts)
			}
			for _, count := range counts {
				t.Run(fmt.Sprintf("n%d", count), func(t *testing.T) {
					for _, lane := range lanes {
						t.Run(lane, func(t *testing.T) {
							switch {
							case strings.HasPrefix(lane, "detached-"):
								df8TapeHistory(t, family, lane, inputs[:count], objects[:count], 128)
							case strings.HasSuffix(lane, "-bit-spans"):
								model := df8CatalogPlan(inputs[:count], 128, lane+"-page-cut")
								roots := make([]int, count)
								for i := range roots {
									roots[i] = i
								}
								df8MaterializeCatalog(t, lane, inputs, &model, roots)
								df8MaterializeCatalog(t, lane, inputs, &model, roots[count-1:])
							default:
								df8NativeControl(t, family, lane, objects[:count])
							}
						})
					}
				})
			}
		})
	}
}

func TestDF8PriorBytePhrasesConfirmation(t *testing.T) {
	df8PriorBytePhrases(t, "confirmation", "ZEROS3_DF8_CONFIRMATION")
}
