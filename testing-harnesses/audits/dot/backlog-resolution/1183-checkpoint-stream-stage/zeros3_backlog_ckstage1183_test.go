package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"
	"time"
)

type stageTensor1183 struct {
	Name    string
	Dtype   string
	Shape   []int64
	Offsets [2]int64
}
type stage1183 struct {
	dir                 string
	header              []byte
	target              int
	rows                []stageTensor1183
	at                  int64
	index               int
	file                *os.File
	h                   hash.Hash
	total               int64
	maxWrite, maxHeader int
}

func parseStage1183(b []byte) ([]stageTensor1183, error) {
	var m map[string]struct {
		Dtype   string
		Shape   []int64
		Offsets [2]int64 `json:"data_offsets"`
	}
	if e := json.Unmarshal(b, &m); e != nil {
		return nil, e
	}
	rows := []stageTensor1183{}
	for k, v := range m {
		rows = append(rows, stageTensor1183{k, v.Dtype, v.Shape, v.Offsets})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Offsets[0] < rows[j].Offsets[0] })
	var pos int64
	for _, r := range rows {
		if r.Offsets[0] != pos || r.Offsets[1] <= pos || r.Dtype != "BF16" || len(r.Shape) != 2 || r.Shape[0] <= 0 || r.Shape[1] <= 0 || r.Shape[0] > 1<<20 || r.Shape[1] > 1<<20 || r.Offsets[1]-pos != 2*r.Shape[0]*r.Shape[1] {
			return nil, fmt.Errorf("unexpected known tensor layout")
		}
		pos = r.Offsets[1]
	}
	return rows, nil
}
func (s *stage1183) Write(b []byte) (int, error) {
	original := len(b)
	s.maxWrite = max(s.maxWrite, len(b))
	s.h.Write(b)
	s.total += int64(original)
	for len(b) > 0 {
		if s.rows == nil {
			if s.target == 0 {
				s.target = 8
			}
			k := min(s.target-len(s.header), len(b))
			s.header = append(s.header, b[:k]...)
			b = b[k:]
			s.maxHeader = max(s.maxHeader, cap(s.header))
			if len(s.header) < s.target {
				continue
			}
			if s.target == 8 {
				n := binary.LittleEndian.Uint64(s.header)
				if n == 0 || n > 1<<20 {
					return 0, fmt.Errorf("unexpected known header size")
				}
				s.target = 8 + int(n)
				continue
			}
			rows, e := parseStage1183(s.header[8:])
			if e != nil || len(rows) == 0 {
				return 0, fmt.Errorf("known header: %v", e)
			}
			s.rows = rows
			continue
		}
		if s.index >= len(s.rows) {
			return 0, fmt.Errorf("unexpected extra bytes")
		}
		r := s.rows[s.index]
		if s.file == nil {
			f, e := os.Create(filepath.Join(s.dir, fmt.Sprintf("%03d", s.index)))
			if e != nil {
				return 0, e
			}
			s.file = f
		}
		n := int(min(int64(len(b)), r.Offsets[1]-s.at))
		if n == 0 {
			return 0, fmt.Errorf("empty tensor segment")
		}
		k, e := s.file.Write(b[:n])
		if e != nil || k != n {
			return 0, io.ErrShortWrite
		}
		s.at += int64(n)
		b = b[n:]
		if s.at == r.Offsets[1] {
			if e := s.file.Close(); e != nil {
				return 0, e
			}
			s.file = nil
			s.index++
		}
	}
	return original, nil
}
func TestBacklogCKStage1183(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1183_ROOT")
	for _, m := range []struct{ name, sum string }{{"base", "db11b2e63335e52fee44adc7058b459926296664c92a967f429db6c61aa8fed3"}, {"instruct", "19618577644f98fdfab8d6c2f14605f129a370927c3b1312e6f97933f1c61678"}} {
		t.Run(m.name, func(t *testing.T) {
			path := filepath.Join(root, "ckshard700-native", m.name+"-qkv.safetensors")
			raw, e := os.ReadFile(path)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != m.sum {
				t.Fatal("source identity", e)
			}
			tt := woven677Load(t, path)
			want := map[string][]byte{}
			for _, x := range tt {
				want[x.name] = x.data
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			full := t.TempDir()
			woven677Write(t, full, tt, 1)
			a, e := s.CheckpointSave(full, "", 0, nil, false, false)
			if e != nil {
				t.Fatal(e)
			}
			shard := t.TempDir()
			woven677Write(t, shard, tt, 4)
			r, e := s.CheckpointSave(shard, a.Root.Tree, 0, []string{volKeyOf(a.Root.Tree, a.Root.Gen)}, false, false)
			if e != nil {
				t.Fatal(e)
			}
			creds := Credentials{AccessKeyID: "LOCAL1183TESTACCESS", SecretAccessKey: "LocalOnlyStageTest1183DummySecret"}
			ts := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer ts.Close()
			cfg := syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: "us-east-1"}
			desc, e := describeCheckpoint(cfg, r.Root.Tree, r.Root.Gen, true)
			if e != nil || desc.Commitment != fmt.Sprintf("%x", r.Root.commit) {
				t.Fatal("exact root", e)
			}
			for _, match := range []string{".*", "(^|/)" + regexp.QuoteMeta(tt[0].name) + "$"} {
				req := &CheckpointRequest{Match: match}
				var baseline bytes.Buffer
				if e = fetchCheckpoint(cfg, r.Root.Tree, r.Root.Gen, req, &baseline); e != nil {
					t.Fatal(e)
				}
				b := baseline.Bytes()
				n := int(binary.LittleEndian.Uint64(b))
				rows, e := parseStage1183(b[8 : 8+n])
				if e != nil {
					t.Fatal(e)
				}
				if len(rows) == 0 {
					t.Fatal("empty answer")
				}
				for rot := 0; rot < 4; rot++ {
					recv := &stage1183{dir: t.TempDir(), h: sha256.New()}
					start := time.Now()
					if e = fetchCheckpoint(cfg, r.Root.Tree, r.Root.Gen, req, recv); e != nil {
						t.Fatal(e)
					}
					duration := time.Since(start)
					if recv.file != nil || recv.index != len(rows) || recv.total != int64(len(b)) || fmt.Sprintf("%x", recv.h.Sum(nil)) != fmt.Sprintf("%x", sha256.Sum256(b)) {
						t.Fatal("complete framed answer")
					}
					for i, row := range recv.rows {
						got, e := os.ReadFile(filepath.Join(recv.dir, fmt.Sprintf("%03d", i)))
						if e != nil || !bytes.Equal(got, want[row.Name]) || !bytes.Equal(got, b[8+n+int(row.Offsets[0]):8+n+int(row.Offsets[1])]) {
							t.Fatal("actual tensor exact", row.Name, e)
						}
					}
					t.Logf("stage1183 model=%s tensors=%d rot=%d bytes=%d baseline_cap=%d header_cap=%d max_write=%d wall_ns=%d generation=%s sha=%x", m.name, len(rows), rot, len(b), cap(b), recv.maxHeader, recv.maxWrite, duration.Nanoseconds(), desc.Commitment, recv.h.Sum(nil))
				}
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("deep", e, vr.Issues)
			}
		})
	}
}
