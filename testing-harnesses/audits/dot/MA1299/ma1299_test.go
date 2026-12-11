package main

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func (s *Store) ma1299ReferenceFind(bucket, key, version string) (*historyVersionEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.buckets[bucket]; !exists {
		return nil, errNoSuchBucket
	}
	list, err := s.histFind(bucket, key)
	if err != nil {
		return nil, err
	}
	for _, e := range list {
		if e.versionID == version {
			return e, nil
		}
	}
	return nil, errNoSuchVersion
}

func TestMA1299LookupAndRestore(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, versions := range []int{12, 112} {
		t.Run(fmt.Sprint(versions), func(t *testing.T) {
			root, s := pruneFixture(t, []string{"a/short", "tenant/deeper/path/file", "z/unrelated"}, versions)
			target := "tenant/deeper/path/file"
			for _, phase := range []string{"live", "reopen"} {
				if phase == "reopen" {
					mustOK(t, s.nsConsolidate(true))
					mustOK(t, s.Close())
					var e error
					s, e = OpenStore(root)
					mustOK(t, e)
					s.mu.Lock()
					_, ok := s.ns.histMut.find(nsKey("b", target))
					_, base, e := s.ns.hist.get(nsKey("b", target))
					s.mu.Unlock()
					mustOK(t, e)
					if ok || !base {
						t.Fatal("did not exercise persisted point row")
					}
				}
				versionsList, _, e := s.ListVersions("b", target)
				mustOK(t, e)
				if len(versionsList) != versions {
					t.Fatal("wrong history count", len(versionsList))
				}
				for _, tc := range []struct{ name, id string }{
					{"oldest", versionsList[0].versionID}, {"middle", versionsList[versions/2].versionID},
					{"newest", versionsList[versions-1].versionID}, {"absent", "00000000-0000-4000-8000-000000000000"},
				} {
					expected, lookupErr := s.ma1299ReferenceFind("b", target, tc.id)
					if tc.name == "absent" {
						if !errors.Is(lookupErr, errNoSuchVersion) {
							t.Fatal(lookupErr)
						}
					} else {
						mustOK(t, lookupErr)
					}
					for pair := range 5 {
						for slot := range 2 {
							mode := (pair + slot) % 2
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start := time.Now()
							var got *historyVersionEntry
							var gotErr error
							for j := range 30 {
								if mode == 0 {
									got, gotErr = s.ma1299ReferenceFind("b", target, tc.id)
								} else {
									got, gotErr = s.findHistoryVersion("b", target, tc.id)
								}
								if !errors.Is(gotErr, lookupErr) {
									t.Fatal(j, gotErr, lookupErr)
								}
							}
							elapsed := time.Since(start)
							runtime.ReadMemStats(&b)
							if !reflect.DeepEqual(got, expected) {
								t.Fatal("version lookup changed", distVersion(versions, phase, tc.name), mode)
							}
							if got != nil {
								own, e := s.readVerifiedManifest(got.manifestUUID, got.manifestSHA256)
								mustOK(t, e)
								orig, e := s.readVerifiedManifest(expected.manifestUUID, expected.manifestSHA256)
								mustOK(t, e)
								if !reflect.DeepEqual(own, orig) {
									t.Fatal("manifest changed", tc.name)
								}
							}
							t.Logf("versions=%d phase=%s lane=%s pair=%d mode=%d wall=%d alloc=%d mallocs=%d",
								versions, phase, tc.name, pair, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
						}
					}
				}
			}
			list, _, e := s.ListVersions("b", target)
			mustOK(t, e)
			old := list[0]
			entry, head, e := s.headReplicaVersion("b", target, old.versionID)
			mustOK(t, e)
			if entry.manifestSHA256 != old.manifestSHA256 || entry.size != old.size || head.TotalLength != old.size {
				t.Fatal("replica metadata changed", entry, old)
			}
			restored, _, e := s.RestoreObjectVersion("b", target, old.versionID)
			mustOK(t, e)
			if restored.manifestSHA256 != old.manifestSHA256 {
				t.Fatal("restore identity changed")
			}
			_, payload, e := s.GetObject("b", target)
			mustOK(t, e)
			if !bytes.Equal(payload, []byte(fmt.Sprintf("%s generation 0", target))) {
				t.Fatal("restored bytes differ")
			}
			mustOK(t, s.Close())
		})
	}
}
func distVersion(n int, phase, lane string) string { return fmt.Sprintf("%d/%s/%s", n, phase, lane) }
