//go:build linux

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"
	"time"
)

func df8DetachedInputs(l *authLab, objects []df0Object) []detachedDeflateInput {
	var inputs []detachedDeflateInput
	for _, object := range objects {
		inputs = append(inputs, detachedDeflateInput{manifest: l.man(object.key), wire: object.raw})
	}
	return inputs
}

func TestDF8NativeDetachedCompilerEquivalence(t *testing.T) {
	root := os.Getenv("ZEROS3_DF8_DEVELOPMENT")
	if root == "" {
		t.Skip("requires pinned DF8 development fixtures")
	}
	fixtures := df8Fixtures(t, "development")
	for _, family := range slices.Sorted(maps.Keys(fixtures)) {
		t.Run(family, func(t *testing.T) {
			var input []df8Compressed
			var objects []df0Object
			l := newAuthLab(t)
			for i, f := range fixtures[family] {
				raw, off, st := f.read(t, root)
				o := df0Object{key: fmt.Sprintf("version/%02d", i), raw: raw}
				objects = append(objects, o)
				input = append(input, df8Compressed{raw, off, st})
				l.put(o.key, o.raw)
			}
			native := df8DetachedInputs(l, objects)
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if c, err := prepareDetachedDeflate(ctx, native); !errors.Is(err, context.Canceled) || c != nil {
				t.Fatalf("canceled cohort yielded %d candidates and %v", len(c), err)
			}
			invalid := slices.Clone(native)
			invalid[0].manifest.TotalLength--
			if c, err := prepareDetachedDeflate(t.Context(), invalid); !errors.Is(err, errRepMismatch) || c != nil {
				t.Fatalf("wrong target manifest yielded %d candidates and %v", len(c), err)
			}

			got, err := prepareDetachedDeflate(t.Context(), native)
			mustOK(t, err)
			frozen := df8IncumbentCatalog(t, input, "detached-overlap-shared")
			tape := df8DecisionTape(t, &frozen, true)
			for i, object := range objects {
				prior, err := df8TapeAuthority(t, &frozen, tape, i, object, l.man(object.key))
				mustOK(t, err)
				df8AssertDetached(t, l, objects, got[i])
				if prior.root.Rep != got[i].root.Rep || !maps.EqualFunc(prior.records, got[i].records, bytes.Equal) {
					t.Fatalf("native candidate changed frozen bytes at %s", object.key)
				}
			}
			df0Log(t, "DF8_NATIVE_EQUIVALENT", map[string]any{"family": family, "compared": len(got)})
		})
	}
}

func TestDF8NativeDetachedReserve(t *testing.T) {
	root := os.Getenv("ZEROS3_DF8_RESERVE")
	if root == "" {
		t.Skip("requires independently pinned DF8 reserve")
	}
	var objects []df0Object
	for i, f := range df8Fixtures(t, "reserve")["gawk"] {
		raw := f.original(t, root)
		objects = append(objects, df0Object{key: fmt.Sprintf("version/%02d", i), raw: raw})
	}
	df8NativeHistory(t, "gawk", "detached-native", objects, func(ctx context.Context, l *authLab) {
		start, cpu := time.Now(), fb13CPU()
		candidates, err := prepareDetachedDeflate(ctx, df8DetachedInputs(l, objects))
		mustOK(t, err)
		df0Log(t, "DF8_NATIVE_PHASE", map[string]any{"phase": "compile", "cpu_ns": (fb13CPU() - cpu).Nanoseconds(),
			"wall_ns": time.Since(start).Nanoseconds(), "targets": len(candidates)})
		records := make([]*authRecord, len(candidates))
		for i, c := range candidates {
			df8AssertDetached(t, l, objects, c)
			mustOK(t, l.s.stageCompiledAuthority(ctx, c, 0))
			records[i] = &authRecord{SHA: c.root.ObjSHA, Size: c.root.ObjSize, Gen: 1, Form: authFormRep, Root: c.root}
		}
		start, cpu = time.Now(), fb13CPU()
		for _, record := range records {
			_, _, err := l.s.authProveContext(ctx, record, nil, 0)
			mustOK(t, err)
		}
		df0Log(t, "DF8_NATIVE_PHASE", map[string]any{"phase": "proof", "cpu_ns": (fb13CPU() - cpu).Nanoseconds(),
			"wall_ns": time.Since(start).Nanoseconds(), "targets": len(candidates)})
		for _, record := range records {
			mustOK(t, l.s.authPublish(record))
		}
	})
}

func TestDF8NativeDetachedLimits(t *testing.T) {
	root := os.Getenv("ZEROS3_DF8_CONFIRMATION")
	if root == "" {
		t.Skip("requires the pinned M4 boundary control")
	}
	var objects []df0Object
	l := newAuthLab(t)
	for i, f := range df8Fixtures(t, "confirmation")["m4"] {
		o := df0Object{key: fmt.Sprintf("version/%02d", i), raw: f.original(t, root)}
		l.put(o.key, o.raw)
		objects = append(objects, o)
	}
	inputs := df8DetachedInputs(l, objects)
	for _, trial := range []struct {
		n   int
		err error
	}{{2, errRepLimit}, {4, repDFErrLimit}} {
		got, err := prepareDetachedDeflate(t.Context(), inputs[:trial.n])
		if !errors.Is(err, trial.err) || got != nil {
			t.Fatalf("expected bounded refusal for cohort %d, got %d candidates and %v", trial.n, len(got), err)
		}
		df0Log(t, "DF8_NATIVE_REFUSAL", map[string]any{"versions": trial.n, "error": err.Error()})
	}
	l.exact("native refusal preserves every original")
}
