//go:build linux

package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

// Uses the native archive optimizer and signed loopback GET, with only
// scratch stores and already verified ordinary Lua releases.
func TestLR28SignedArchives(t *testing.T) {
	for _, family := range []struct {
		suffix string
		kind   repKind
	}{{".gz", repKindGzip}, {".zst", repKindZstd}} {
		t.Run(family.suffix, func(t *testing.T) {
			objs := []df0Object{
				{key: "version/base" + family.suffix, raw: lr28Read(t, "lua.tar"+family.suffix)},
				{key: "version/next" + family.suffix, raw: lr28Read(t, "lua-next.tar"+family.suffix)},
			}
			var l *authLab
			if family.kind == repKindZstd {
				// The normal optimizer leaves this pair in CDC. Use the engine's
				// existing economic "forced" lane to exercise native replay,
				// without relaxing any proof or signed-read checks.
				l = newAuthLab(t)
				for _, obj := range objs {
					l.put(obj.key, obj.raw)
				}
				l.migrate(AuthPolicy{Strategy: "forced", MinSaving: -10, MinObject: 1, AllowRep: true, CodecReplay: true, HardCodecs: true, Workers: 2})
				l.offline(func() {})
			} else {
				l = df0Prepare(t, "archive", objs)
				if l == nil {
					t.Fatal("native archive not prepared")
				}
				l.open()
			}
			defer l.close()
			forms := df0PackSizes(t, l.s, objs)
			found := false
			for i, o := range objs {
				if forms[i]["kind"] != family.kind {
					continue
				}
				found = true
				tape := df0SignedRun(t, l, o, df0Queries(len(o.raw), 24, 9189324), 1, false)
				tape["archive_sha256"], tape["suffix"] = fmt.Sprintf("%x", sha256.Sum256(o.raw)), family.suffix
				df0Log(t, "LR28_SIGNED", tape)
			}
			if !found {
				t.Fatalf("native representation %v unused: %+v", family.kind, forms)
			}
			l.verifyOK("after verified signed archive reads")
		})
	}
}
