//go:build linux

package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestDF8FrozenConfirmation(t *testing.T) {
	df8Confirmation(t, "confirmation", "ZEROS3_DF8_CONFIRMATION")
}

func TestDF8ReserveConfirmation(t *testing.T) {
	df8Confirmation(t, "reserve", "ZEROS3_DF8_RESERVE")
}

func df8Confirmation(t *testing.T, split, env string) {
	t.Helper()
	root := os.Getenv(env)
	if root == "" {
		t.Skip("requires independently pinned DF8 confirmation inputs")
	}
	fixtures := df8Fixtures(t, split)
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
				wire := f.original(t, root)
				objects = append(objects, df0Object{key: fmt.Sprintf("version/%02d", i), raw: wire})
				off, st, err := splitTranslationGzip(wire)
				if errors.Is(err, repDFErrLimit) {
					df0Log(t, "DF8_CONFIRMATION_ELIGIBILITY", map[string]any{"family": family, "name": f.name, "reason": err.Error()})
					inputs = append(inputs, df8Compressed{wire: wire})
					continue
				}
				mustOK(t, err)
				f.prove(t, wire, off, st)
				inputs = append(inputs, df8Compressed{wire, off, st})
				streams = append(streams, st)
				df8AnalyzeObject(t, f, wire, off, st)
			}
			if len(streams) >= 2 {
				df8Coverage(t, family, streams, 128, df8Shape)
				df8FieldCoverage(t, family, streams, 128)
			}
			counts := []int{2, len(inputs)}
			if reverse {
				slices.Reverse(counts)
			}
			for _, count := range counts {
				t.Run(fmt.Sprintf("n%d", count), func(t *testing.T) {
					for _, lane := range lanes {
						t.Run(lane, func(t *testing.T) {
							requiresTokens := strings.HasPrefix(lane, "detached-") || strings.HasSuffix(lane, "-bit-spans")
							for _, item := range inputs[:count] {
								if item.stream == nil && requiresTokens {
									t.Skip("cohort includes a documented native token-limit refusal")
								}
							}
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
