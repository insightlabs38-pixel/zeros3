package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMA359DictionaryWitness(t *testing.T) {
	wire := ma355Fixture(t, 0)
	want, err := parseRemoteReadIndex(wire)
	if err != nil {
		t.Fatal(err)
	}
	got, err := parseRemoteReadIndex(wire)
	if err != nil {
		t.Fatal(err)
	}
	got.detachRemoteDictionaries359()
	if len(got.witnesses) == 0 || got.bytes >= want.bytes {
		t.Fatal("no native detached bytes")
	}
	path := filepath.Join(t.TempDir(), "stub")
	if err = os.WriteFile(path, append(make([]byte, packHeaderSize), wire...), 0600); err != nil {
		t.Fatal(err)
	}
	for i := range got.starts {
		row := wire[remoteReadIndexHeader+i*remoteReadIndexEntry:]
		off := binary.LittleEndian.Uint64(row)
		a, oka := want.find(off)
		b, okb := got.find(off)
		if !oka || !okb || a.kind != b.kind || a.off != b.off {
			t.Fatal(i, a, b)
		}
		if b.data == nil {
			b.data = got.dictionaryBytes359(path, off, len(a.data))
		}
		if !bytes.Equal(a.data, b.data) {
			t.Fatal("different record bytes", i)
		}
	}
	source, err := os.Open(strings.TrimSuffix(os.Getenv("MA355_NATIVE_SIDECAR"), ".remote") + ".pack")
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	st, err := source.Stat()
	if err != nil {
		t.Fatal(err)
	}
	var footer [packFooterSize]byte
	if _, err = source.ReadAt(footer[:], st.Size()-packFooterSize); err != nil {
		t.Fatal(err)
	}
	indexAt := binary.LittleEndian.Uint64(footer[16:24])
	rows := binary.LittleEndian.Uint64(footer[8:16])
	for _, w := range got.witnesses {
		var row [packIndexEntrySize]byte
		var found bool
		for i := uint64(0); i < rows; i++ {
			if _, err = source.ReadAt(row[:], int64(indexAt+i*packIndexEntrySize)); err != nil {
				t.Fatal(err)
			}
			if binary.LittleEndian.Uint64(row[32:40]) != w.off {
				continue
			}
			logical := binary.LittleEndian.Uint32(row[44:48])
			sha := [32]byte(row[:32])
			base, _ := want.find(w.off)
			eager, e := decodeNativeDict(base.data, logical, sha)
			if e != nil {
				t.Fatal(e)
			}
			lazy, e := decodeNativeDict(got.dictionaryBytes359(path, w.off, w.n), logical, sha)
			if e != nil || !bytes.Equal(eager.value.data, lazy.value.data) {
				t.Fatal(e, "decoded native dictionary differs")
			}
			ma359CheckFallback(t, wire, w, base.data, eager.value.data, sha, logical)
			found = true
			break
		}
		if !found {
			t.Fatal("missing witness's native locator")
		}
		fd, err := os.OpenFile(path, os.O_RDWR, 0600)
		if err != nil {
			t.Fatal(err)
		}
		where := int64(packHeaderSize + w.start)
		old := wire[w.start]
		if _, err = fd.WriteAt([]byte{old ^ 1}, where); err != nil {
			t.Fatal(err)
		}
		fd.Close()
		if got.dictionaryBytes359(path, w.off, w.n) != nil {
			t.Fatal("changed dictionary accepted")
		}
	}
	t.Logf("charged bytes %d -> %d", want.bytes, got.bytes)
}

func ma359CheckFallback(t *testing.T, wire []byte, w remoteDictionaryWitness359, encoded, dictionary []byte, sha [32]byte, logical uint32) {
	t.Helper()
	serverStore, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer serverStore.Close()
	const bucket = "ma359-fixture"
	if err = serverStore.CreateBucket(bucket); err != nil {
		t.Fatal(err)
	}
	cred := Credentials{AccessKeyID: "AKIAZEROLOCALMA35901", SecretAccessKey: "ZeroS3MA359FixtureOnlySecret000000000000"}
	ts := httptest.NewServer(NewServer(serverStore, cred, "us-east-1"))
	defer ts.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	limit := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	defer func() { remoteDiskCacheBytes = limit }()
	root := t.TempDir()
	if err = RemoteInit(root, remoteConfig{Endpoint: ts.URL, Bucket: bucket, Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	rs, err := remoteStoreFor(root)
	if err != nil {
		t.Fatal(err)
	}
	defer closeRemoteStore(root)
	file := filepath.Join(root, "witness.pack")
	if err = os.WriteFile(file, append(make([]byte, packHeaderSize), wire...), 0600); err != nil {
		t.Fatal(err)
	}
	body := make([]byte, w.off+uint64(len(encoded)))
	off := int64(w.off)
	putPackRecordHeader(body[off-packRecordHeaderSize:off], packEntry{sha: sha, stored: uint32(len(encoded)), logical: logical, codec: packCodecNativeDict})
	copy(body[off:], encoded)
	size := int64(len(body))
	objectSHA := sha256.Sum256(body)
	key := "packs/" + hex.EncodeToString(objectSHA[:]) + packFileSuffix
	if _, err = rs.put(context.Background(), key, "", body); err != nil {
		t.Fatal(err)
	}
	indexSHA := sha256.Sum256(wire)
	b := &remoteBody{root: root, side: remoteSidecar{Key: key, Size: size, ObjectSize: size, IndexOffset: size,
		ObjectSHA256: hex.EncodeToString(objectSHA[:]), ReadIndexBytes: int64(len(wire)), ReadIndexSHA256: hex.EncodeToString(indexSHA[:])}}
	registerRemoteBody(file, b)
	defer unregisterRemoteBody(file)
	st := &packState{packs: []packInfo{{path: file}}}
	loc := packLoc{off: w.off, logical: logical, stored: uint32(len(encoded)), codec: packCodecNativeDict}
	before := rs.snapshot()
	first, err := st.readNativeDict(sha, loc)
	if err != nil || !bytes.Equal(first.data, dictionary) || remoteStatsDelta(rs.snapshot(), before).Gets != 0 {
		t.Fatal(err, "initial dictionary must be served from the witnessed local stub")
	}
	f, err := os.OpenFile(file, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.WriteAt([]byte{encoded[0] ^ 1}, int64(packHeaderSize+w.start)); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := st.readNativeDict(sha, loc)
	delta := remoteStatsDelta(rs.snapshot(), before)
	if err != nil || !bytes.Equal(second.data, dictionary) || delta.Gets == 0 {
		t.Fatal(err, "unverified local dictionary did not fall back to exact remote bytes", delta.Gets)
	}
	t.Logf("verified local dictionary: no GET; changed local witness: %d verified fallback GET", delta.Gets)
}
