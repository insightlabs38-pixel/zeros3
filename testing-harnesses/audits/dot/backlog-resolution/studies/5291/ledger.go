package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"syscall"
)

type Part struct {
	Kind, SHA256 string
	Length       int64
}
type Spec struct {
	Bucket, Key, Version, ManifestSHA, BodySHA, WireSHA string
	Size                                                int64
	Parts                                               []Part
}
type Entry struct {
	Spec  Spec
	Token uint64
	Ready bool
	Until int64
}
type State struct {
	Next    uint64
	Cap     int64
	Entries map[string]Entry
}
type Ledger struct {
	Dir string
	Cut func(string)
}

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func canonical(v any) []byte {
	b, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}
	return b
}
func key(s Spec) string { return digest(canonical([]string{s.Bucket, s.Key, s.Version})) }
func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func valid(p Part) bool {
	return (p.Kind == "chunks" || p.Kind == "records" || p.Kind == "manifests") && validDigest(p.SHA256) && p.Length >= 0
}
func (p Part) id() string { return p.Kind + "-" + p.SHA256 }
func (s Spec) validate() error {
	if s.Bucket == "" || s.Key == "" || s.Version == "" || s.Size < 0 || !validDigest(s.ManifestSHA) || !validDigest(s.BodySHA) || !validDigest(s.WireSHA) || len(s.Parts) == 0 {
		return errors.New("invalid spec")
	}
	if s.Parts[0].Kind != "manifests" || s.Parts[0].SHA256 != s.ManifestSHA {
		return errors.New("invalid manifest receipt")
	}
	for _, p := range s.Parts {
		if !valid(p) {
			return errors.New("invalid part")
		}
	}
	return nil
}
func union(s *State) (map[string]Part, int64, error) {
	m := make(map[string]Part)
	var n int64
	for id, e := range s.Entries {
		if key(e.Spec) != id || e.Token == 0 || e.Token > s.Next || e.Until <= 0 || e.Spec.validate() != nil {
			return nil, 0, errors.New("invalid ledger entry")
		}
		for _, p := range e.Spec.Parts {
			if old, ok := m[p.id()]; ok {
				if old != p {
					return nil, 0, errors.New("inconsistent part")
				}
				continue
			}
			if p.Length > math.MaxInt64-n {
				return nil, 0, errors.New("capacity overflow")
			}
			n += p.Length
			m[p.id()] = p
		}
	}
	return m, n, nil
}
func syncdir(p string) error {
	f, e := os.Open(p)
	if e != nil {
		return e
	}
	defer f.Close()
	return f.Sync()
}
func (l Ledger) cut(s string) {
	if l.Cut != nil {
		l.Cut(s)
	}
}
func (l Ledger) save(s *State) error {
	f, e := os.OpenFile(filepath.Join(l.Dir, "state.tmp"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(canonical(s))
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	l.cut("ledger-before-rename")
	if e = os.Rename(f.Name(), filepath.Join(l.Dir, "state.json")); e != nil {
		return e
	}
	if e = syncdir(l.Dir); e != nil {
		return e
	}
	l.cut("ledger-durable")
	return nil
}
func (l Ledger) locked(capacity int64, fn func(*State) error) error {
	if capacity < 0 {
		return errors.New("negative capacity")
	}
	if e := os.MkdirAll(l.Dir, 0700); e != nil {
		return e
	}
	f, e := os.OpenFile(filepath.Join(l.Dir, "lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); e != nil {
		return e
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	if e = os.MkdirAll(filepath.Join(l.Dir, "parts"), 0700); e != nil {
		return e
	}
	for _, name := range []string{"state.tmp", "parts/payload.tmp"} {
		e = os.Remove(filepath.Join(l.Dir, name))
		if e != nil && !os.IsNotExist(e) {
			return e
		}
	}
	s := State{Cap: capacity, Entries: map[string]Entry{}}
	b, e := os.ReadFile(filepath.Join(l.Dir, "state.json"))
	if e == nil {
		if e = json.Unmarshal(b, &s); e != nil {
			return e
		}
		if s.Cap != capacity || s.Entries == nil {
			return errors.New("capacity/ledger mismatch")
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	m, n, e := union(&s)
	if e != nil {
		return e
	}
	if n > s.Cap {
		return errors.New("invalid reservation")
	}
	// Sweep unreferenced owned payloads before trying new reservations.
	files, e := os.ReadDir(filepath.Join(l.Dir, "parts"))
	if e != nil {
		return e
	}
	for _, f := range files {
		if f.IsDir() {
			return errors.New("unexpected part directory")
		}
		if _, ok := m[f.Name()]; !ok {
			if e = os.Remove(filepath.Join(l.Dir, "parts", f.Name())); e != nil {
				return e
			}
		}
	}
	if e = syncdir(filepath.Join(l.Dir, "parts")); e != nil {
		return e
	}
	return fn(&s)
}
func (l Ledger) Reserve(capacity, now, until int64, spec Spec) (uint64, error) {
	if spec.validate() != nil || now < 0 || until <= now {
		return 0, errors.New("invalid reserve")
	}
	var token uint64
	e := l.locked(capacity, func(s *State) error {
		for id, v := range s.Entries {
			if v.Until <= now {
				delete(s.Entries, id)
			}
		}
		id := key(spec)
		if old, ok := s.Entries[id]; ok {
			if digest(canonical(old.Spec)) != digest(canonical(spec)) {
				return errors.New("different receipt")
			}
			token = old.Token
			if until > old.Until {
				old.Until = until
				s.Entries[id] = old
			}
			return l.save(s)
		}
		if s.Next == math.MaxUint64 {
			return errors.New("token exhaustion")
		}
		s.Next++
		token = s.Next
		s.Entries[id] = Entry{Spec: spec, Token: token, Until: until}
		_, n, e := union(s)
		if e != nil {
			return e
		}
		if n > s.Cap {
			return errors.New("capacity")
		}
		// Old expired payloads cannot be reused as unreserved physical capacity.
		if e = l.save(s); e != nil {
			return e
		}
		return nil
	})
	if e != nil {
		token = 0
	}
	return token, e
}
func verify(path string, p Part) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return e
	}
	if !st.Mode().IsRegular() || st.Size() != p.Length {
		return errors.New("part size")
	}
	h := sha256.New()
	n, e := io.Copy(h, f)
	if e != nil {
		return e
	}
	if n != p.Length || hex.EncodeToString(h.Sum(nil)) != p.SHA256 {
		return errors.New("part digest")
	}
	return nil
}
func checked(s *State, spec Spec, token uint64, now int64) (Entry, error) {
	a, ok := s.Entries[key(spec)]
	if !ok || a.Token != token || a.Until <= now || digest(canonical(a.Spec)) != digest(canonical(spec)) {
		return Entry{}, errors.New("stale or unknown reservation")
	}
	return a, nil
}
func (l Ledger) Stage(capacity, now int64, spec Spec, token uint64, p Part, source string) error {
	return l.locked(capacity, func(s *State) error {
		a, e := checked(s, spec, token, now)
		if e != nil {
			return e
		}
		found := false
		for _, q := range a.Spec.Parts {
			if q == p {
				found = true
				break
			}
		}
		if !found {
			return errors.New("part not reserved")
		}
		dir := filepath.Join(l.Dir, "parts")
		dst := filepath.Join(dir, p.id())
		if _, e = os.Stat(dst); e == nil {
			return verify(dst, p)
		} else if !os.IsNotExist(e) {
			return e
		}
		in, e := os.Open(source)
		if e != nil {
			return e
		}
		defer in.Close()
		out, e := os.OpenFile(filepath.Join(dir, "payload.tmp"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		defer os.Remove(out.Name())
		h := sha256.New()
		n, e := io.Copy(io.MultiWriter(out, h), io.LimitReader(in, p.Length))
		if e == nil && (n != p.Length || hex.EncodeToString(h.Sum(nil)) != p.SHA256) {
			e = errors.New("source mismatch")
		}
		var extra [1]byte
		if e == nil {
			n2, e2 := in.Read(extra[:])
			if n2 != 0 || e2 != io.EOF {
				e = errors.New("source not exact length")
			}
		}
		if e == nil {
			e = out.Sync()
		}
		ce := out.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			return e
		}
		l.cut("part-before-rename")
		if e = os.Rename(out.Name(), dst); e != nil {
			return e
		}
		if e = syncdir(dir); e != nil {
			return e
		}
		l.cut("part-durable")
		return nil
	})
}
func (l Ledger) Ready(capacity, now int64, spec Spec, token uint64) error {
	return l.locked(capacity, func(s *State) error {
		a, e := checked(s, spec, token, now)
		if e != nil {
			return e
		}
		for _, p := range a.Spec.Parts {
			if e = verify(filepath.Join(l.Dir, "parts", p.id()), p); e != nil {
				return fmt.Errorf("incomplete: %w", e)
			}
		}
		a.Ready = true
		s.Entries[key(spec)] = a
		return l.save(s)
	})
}
func (l Ledger) Expire(capacity, now int64) error {
	if e := l.locked(capacity, func(s *State) error {
		for k, a := range s.Entries {
			if a.Until <= now {
				delete(s.Entries, k)
			}
		}
		return l.save(s)
	}); e != nil {
		return e
	}
	return l.locked(capacity, func(*State) error { return nil })
}
