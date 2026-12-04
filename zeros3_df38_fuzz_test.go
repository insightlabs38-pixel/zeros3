package main

// DF38 fuzz targets (C11), run locally for a bounded time, e.g.
//   go test -run '^$' -fuzz '^FuzzDF38RootManifest$' -fuzztime 60s .
// Malformed registry, root manifest, inventory and BACKUP.json bytes are
// refused without a panic or an allocation beyond the input's own size; what
// is accepted re-encodes to the identical bytes (one spelling only).

import (
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func df38FuzzManifest() []byte {
	m := remoteRootManifest{Repository: strings.Repeat("a", 32), Backup: "20261204-120000-0123456789abcdef", StoreID: "store-1", Created: time.Unix(1, 0), InventoryBytes: 10}
	for i := range 3 {
		var e remoteRootEntry
		e.Kind, e.Size = 1, int64(100+i)
		e.ID[0], e.SHA256[0] = byte(i+1), byte(i+7)
		m.Entries = append(m.Entries, e)
	}
	b, err := m.encode()
	if err != nil {
		panic(err)
	}
	return b
}

func FuzzDF38RootManifest(f *testing.F) {
	good := df38FuzzManifest()
	f.Add(good)
	f.Add(good[:len(good)-32])
	f.Add(good[:40])
	f.Fuzz(func(t *testing.T, b []byte) {
		// Raw bytes, and the same bytes with a correct trailing digest so the
		// fuzzer reaches the structural checks behind the digest.
		sum := sha256.Sum256(b)
		for _, in := range [][]byte{b, append(append([]byte(nil), b...), sum[:]...)} {
			m, err := decodeRemoteRootManifest(in)
			if err != nil {
				continue
			}
			if len(m.Entries)*remoteRootEntryBytes > len(in) {
				t.Fatalf("decoded %d entries from %d bytes", len(m.Entries), len(in))
			}
			again, err := m.encode()
			if err != nil || string(again) != string(in) {
				t.Fatalf("accepted manifest does not re-encode identically: %v", err)
			}
		}
	})
}

func FuzzDF38Registry(f *testing.F) {
	g := remoteRegistry{Format: remoteRegistryVersion, Repository: strings.Repeat("b", 32), StoreID: "s", Bucket: "bk", Generation: 2, Prev: strings.Repeat("c", 64), OwnerEpoch: 1, Instance: strings.Repeat("d", 32), Updated: "x",
		Roots:    []remoteRootRef{{ID: "20261204-120000-0123456789abcdef", ManifestSHA256: strings.Repeat("e", 64), ManifestBytes: 200, InventorySHA256: strings.Repeat("f", 64)}},
		Released: []remoteReleased{{ID: "20261203-120000-0123456789abcdef"}}}
	good, err := g.encode()
	if err != nil {
		f.Fatal(err)
	}
	f.Add(good)
	f.Add([]byte(`{"format":1}`))
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		check := func(in []byte) {
			r, err := decodeRemoteRegistry(in)
			if err != nil {
				return
			}
			if err := r.validate(); err != nil {
				t.Fatalf("accepted an invalid registry: %v", err)
			}
			again, err := r.encode()
			if err != nil || string(again) != string(in) {
				t.Fatalf("accepted registry does not re-encode identically: %v", err)
			}
		}
		check(b)
		// Loosely parsed and resealed: reaches validate() behind the digest.
		var loose remoteRegistry
		if json.Unmarshal(b, &loose) == nil {
			if sealed, err := sealJSON(&loose, &loose.Sum); err == nil {
				check(sealed)
			}
		}
	})
}

func FuzzDF38Inventory(f *testing.F) {
	f.Add([]byte(backupInventoryHeader + "dir 0 chunks\n" + strings.Repeat("a", 64) + " 5 chunks/x\n"))
	f.Add([]byte(backupInventoryHeader + strings.Repeat("a", 64) + " 05 FORMAT.json\n"))
	f.Add([]byte(backupInventoryHeader + "dir 0 ../x\n"))
	f.Add([]byte("zeros3-backup-inventory 2\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		name := filepath.Join(t.TempDir(), backupInventoryName)
		if err := os.WriteFile(name, b, 0o600); err != nil {
			t.Fatal(err)
		}
		prev := ""
		_, size, err := readBackupInventory(name, func(l backupInventoryLine) error {
			if !backupPathOK(l.path) || l.size < 0 || l.dir && l.size != 0 || prev != "" && backupPathCompare(prev, l.path) >= 0 {
				t.Fatalf("accepted line %+v after %q", l, prev)
			}
			if filepath.IsAbs(l.path) || strings.Contains("/"+l.path+"/", "/../") {
				t.Fatalf("accepted an escaping path %q", l.path)
			}
			prev = l.path
			return nil
		})
		if err == nil && size != int64(len(b)) {
			t.Fatalf("size %d of %d bytes", size, len(b))
		}
	})
}

func FuzzDF38BackupRecord(f *testing.F) {
	r := backupRecord{Format: backupRecordVersion, Backup: "20261204-120000-0123456789abcdef", Repository: strings.Repeat("a", 32), Generation: 1, ManifestSHA256: strings.Repeat("b", 64), InventorySHA256: strings.Repeat("c", 64)}
	good, err := sealJSON(&r, &r.Sum)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(good)
	f.Add([]byte(`{"format":1,"extra":2}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		ins := [][]byte{b}
		var loose backupRecord
		if json.Unmarshal(b, &loose) == nil {
			if sealed, err := sealJSON(&loose, &loose.Sum); err == nil {
				ins = append(ins, sealed) // reaches the field checks behind the digest
			}
		}
		for _, in := range ins {
			rec, err := parseBackupRecord(in)
			if err != nil {
				continue
			}
			if !validBackupID(rec.Backup) || !isLowerHex(rec.Repository, 32) || rec.Generation == 0 {
				t.Fatalf("accepted record %+v", rec)
			}
			again, err := sealJSON(rec, &rec.Sum)
			if err != nil || string(again) != string(in) {
				t.Fatalf("accepted record does not re-encode identically: %v", err)
			}
		}
	})
}
