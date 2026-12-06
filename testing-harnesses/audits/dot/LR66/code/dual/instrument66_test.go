package main

import (
	"encoding/binary"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

var lr66Policy = os.Getenv("LR66_POLICY")
var lr66CompileN, lr66CompileNS, lr66AltN atomic.Int64

func lr66Compile(c *xdProgCache, f xdFrame, ops []xdOp) *xdProg {
	now := time.Now()
	defer func() { lr66CompileN.Add(1); lr66CompileNS.Add(time.Since(now).Nanoseconds()) }()
	var alt lr65Plan
	mode := lr66Policy
	if lr66DualOn {
		if value, ok := lr66DualPolicies.Load(c); ok {
			mode = value.(string)
		}
	}
	switch mode {
	case "packed":
		alt = lr65CompilePacked(f, ops)
	case "flat":
		alt = lr65CompileCombo(f, ops, false)
	case "direct":
		alt = lr66CompileFlatDirect(f, ops, false)
	case "direct-lite":
		alt = lr66CompileFlatDirect(f, ops, true)
	case "guard-direct":
		st := c.stats()
		if st.Bytes > st.Budget*3/4 && len(ops) >= 64 {
			alt = lr66CompileFlatDirect(f, ops, true)
		}
	case "pressure":
		st := c.stats()
		if st.Bytes > st.Budget*3/4 && len(ops) >= 64 {
			alt = lr65CompileCombo(f, ops, false)
		}
	}
	if alt == nil {
		return xdCompile(f, ops)
	}
	if p, ok := alt.(*lr65Prog); ok && len(p.entries) == 0 {
		return p.inner
	}
	if !alt.ready() {
		return nil
	}
	// Do not retain an alternate for frames that cannot pay for its wrapper.
	if alt.resident() <= 960 {
		return xdCompile(f, ops)
	}
	lr66AltN.Add(1)
	return &xdProg{tpos: f.tpos, span: f.span, lr66Alt: alt}
}

var lr66BasisOn = os.Getenv("LR66_BASIS") == "1"
var lr66Basis struct {
	mu   sync.Mutex
	n, b int
	hash uint64
}

func lr66NoteBasis(sha [32]byte, off int64, n int) {
	lr66Basis.mu.Lock()
	const prime uint64 = 1099511628211
	lr66Basis.n++
	lr66Basis.b += n
	lr66Basis.hash = (lr66Basis.hash ^ binary.LittleEndian.Uint64(sha[:])) * prime
	lr66Basis.hash = (lr66Basis.hash ^ uint64(off)) * prime
	lr66Basis.hash = (lr66Basis.hash ^ uint64(n)) * prime
	lr66Basis.mu.Unlock()
}
func lr66TakeBasis() (n, b int, h uint64) {
	lr66Basis.mu.Lock()
	n, b, h = lr66Basis.n, lr66Basis.b, lr66Basis.hash
	lr66Basis.n, lr66Basis.b, lr66Basis.hash = 0, 0, 0
	lr66Basis.mu.Unlock()
	return
}

var lr66DecodeN, lr66DecodeNS atomic.Int64

func lr66DecodeStart() func() {
	now := time.Now()
	return func() { lr66DecodeN.Add(1); lr66DecodeNS.Add(time.Since(now).Nanoseconds()) }
}

var lr66Extra [2]struct{ n, ns atomic.Int64 }

func lr66ExtraDecode(lane int) func() {
	now := time.Now()
	return func() { lr66Extra[lane].n.Add(1); lr66Extra[lane].ns.Add(time.Since(now).Nanoseconds()) }
}

var lr66Route struct {
	mu             sync.Mutex
	cold, compiled int
	h              uint64
}

func lr66NoteRoute(isCompiled, fi int, off int64, n int) {
	lr66Route.mu.Lock()
	const prime uint64 = 1099511628211
	if isCompiled == 1 {
		lr66Route.compiled++
	} else {
		lr66Route.cold++
	}
	lr66Route.h = (lr66Route.h ^ uint64(isCompiled)) * prime
	lr66Route.h = (lr66Route.h ^ uint64(fi)) * prime
	lr66Route.h = (lr66Route.h ^ uint64(off)) * prime
	lr66Route.h = (lr66Route.h ^ uint64(n)) * prime
	lr66Route.mu.Unlock()
}
func lr66TakeRoute() (a, b int, h uint64) {
	lr66Route.mu.Lock()
	a, b, h = lr66Route.cold, lr66Route.compiled, lr66Route.h
	lr66Route.cold, lr66Route.compiled, lr66Route.h = 0, 0, 0
	lr66Route.mu.Unlock()
	return
}

var lr66DualOn = os.Getenv("LR66_DUAL") != ""
var lr66DualPolicies sync.Map
