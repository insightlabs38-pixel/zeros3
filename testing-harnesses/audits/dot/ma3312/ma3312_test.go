package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync/atomic"
	"testing"
)

type ma3312Class struct {
	Protocol        int    `json:"protocol"`
	CDC             string `json:"cdc"`
	Hash            string `json:"hash"`
	Bucket          string `json:"bucket"`
	Key             string `json:"key"`
	VersionID       string `json:"version_id"`
	RetainedVersion string `json:"retained_version,omitempty"`
	Authoritative   bool   `json:"authoritative,omitempty"`
}

type ma3312Response struct {
	http.ResponseWriter
	count *atomic.Int64
}

func (r ma3312Response) Write(b []byte) (int, error) {
	n, e := r.ResponseWriter.Write(b)
	r.count.Add(int64(n))
	return n, e
}

func TestMA3312SignedDescriptorCost(t *testing.T) {
	for _, work := range []string{"small", "mixed", "wide"} {
		t.Run(work, func(t *testing.T) {
			var s *Store
			var objects []nativeBatchObject
			var logical int64
			if work == "mixed" {
				a, cur, _ := df99Chains(t, 16)
				s = a.s
				for k, v := range cur {
					objects = append(objects, nativeBatchObject{Bucket: "b", Key: k})
					logical += int64(len(v))
				}
			} else {
				var e error
				s, e = OpenStore(t.TempDir())
				mustOK(t, e)
				defer s.Close()
				mustOK(t, s.CreateBucket("b"))
			}
			size, n := 8192, 32
			if work == "wide" {
				size = 4 << 20
			}
			if work == "mixed" {
				n = 16
			}
			noise := make([]byte, size)
			rng := rand.New(rand.NewPCG(133, 812))
			for i := range noise {
				noise[i] = byte(rng.Uint64())
			}
			for i := range n {
				k := fmt.Sprintf("cur/plain%03d", i)
				b := bytes.Clone(noise)
				b[len(b)-1] = byte(i)
				_, e := s.PutObject("b", k, b, "application/octet-stream", map[string]string{"fixture": "df99-descriptor-budget"})
				mustOK(t, e)
				logical += int64(len(b))
				objects = append(objects, nativeBatchObject{Bucket: "b", Key: k})
			}
			sort.Slice(objects, func(i, j int) bool { return objects[i].Key < objects[j].Key })
			creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
			var wire atomic.Int64
			h := NewServer(s, creds, defaultRegion)
			front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				h.ServeHTTP(ma3312Response{w, &wire}, r)
			}))
			defer front.Close()
			cfg := syncClientConfig{Endpoint: front.URL, Bucket: "b", Creds: creds, Region: defaultRegion}
			in, e := nativeBatchItems(cfg, nativeBatchDescribe, objects)
			mustOK(t, e)
			if len(in) != len(objects) {
				t.Fatal("wrong signed describe count", len(in))
			}
			normal := nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion, Items: in}
			class := nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion}
			identity := nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion}
			chunks, authority := 0, 0
			for i, item := range in {
				d, e := nativeObjectDescription(item, objects[i])
				mustOK(t, e)
				if d.Authoritative {
					authority++
				}
				chunks += len(d.Chunks)
				small, e := json.Marshal(ma3312Class{Protocol: d.Protocol, CDC: d.CDC, Hash: d.Hash, Bucket: d.Bucket, Key: d.Key, VersionID: d.VersionID, RetainedVersion: d.RetainedVersion, Authoritative: d.Authoritative})
				mustOK(t, e)
				class.Items = append(class.Items, nativeBatchItem{Status: item.Status, Body: small})
				var round ma3312Class
				mustOK(t, json.Unmarshal(small, &round))
				if round.Bucket != objects[i].Bucket || round.Key != objects[i].Key || round.Authoritative != d.Authoritative {
					t.Fatal("class model changed")
				}
				original := descriptorIdentity(d)
				d.Chunks = nil
				lean, e := json.Marshal(d)
				mustOK(t, e)
				identity.Items = append(identity.Items, nativeBatchItem{Status: item.Status, Body: lean})
				var same syncObjectDescriptor
				mustOK(t, json.Unmarshal(lean, &same))
				eq, known := original.match(descriptorIdentity(same))
				if !known || !eq || same.ETag != d.ETag {
					t.Fatal("identity model lost conflict fields")
				}
			}
			if work == "mixed" && authority == 0 {
				t.Fatal("no authoritative source controls")
			}
			full, e := json.Marshal(normal)
			mustOK(t, e)
			classify, e := json.Marshal(class)
			mustOK(t, e)
			ident, e := json.Marshal(identity)
			mustOK(t, e)
			if wire.Load() != int64(len(full)) && wire.Load() != int64(len(full)+1) {
				t.Fatal("unexpected HTTP body encoding length", wire.Load(), len(full))
			}
			if len(classify) >= len(full) || len(ident) >= len(full) {
				t.Fatal("unexpected projections not smaller")
			}
			t.Logf("MA3312 exact case=%s items=%d authority=%d chunks=%d logical=%d full=%d http_body=%d class_model=%d identity_model=%d", work, len(objects), authority, chunks, logical, len(full), wire.Load(), len(classify), len(ident))
		})
	}
}
