package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"os"
	"strings"
)

func (c *protCapture) openStock1623(rel string, f *os.File) error {
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("protect: %s is not a regular file", rel)
	}
	e := protStatEnt(rel, fi)
	if o := c.old[rel]; o != nil && o.kind == protEntFile && o.ctime != 0 && o.ctime == e.ctime && o.ino == e.ino &&
		o.size == e.size && o.mtime == e.mtime && c.reusable(o.rows) {
		e.rows = o.rows
		c.ents = append(c.ents, e)
		return nil
	}
	if c.started.UnixNano()-e.ctime < protMetaRacy.Nanoseconds() {
		e.ctime = 0
	}
	var h hash.Hash
	name := rel[strings.LastIndexByte(rel, '/')+1:]
	if strings.HasPrefix(rel, "chunks/") && isLowerHex(name, 64) {
		h = sha256.New()
	}
	if err := c.read(&e, f, 0, e.size, h); err != nil {
		return fmt.Errorf("protect: reading %s: %w", rel, err)
	}
	if h != nil && hex.EncodeToString(h.Sum(nil)) != name {
		return fmt.Errorf("%w: %s does not hold the bytes its name says", errProtMetaDamaged, rel)
	}
	// Section 16j3: only files that prove themselves replace what the last generation has of them.
	if h == nil && rel != "FORMAT.json" {
		why := mendJudge(rel, f, e.size, 0)
		if o := c.old[rel]; errors.Is(why, errMendUnknown) && (o == nil || o.kind != protEntFile || rel == tierPolicyFileName || o.sameRows(&e)) {
			why = nil
		}
		if why != nil {
			return fmt.Errorf("%w: %s: %v", errProtMetaDamaged, rel, why)
		}
	}
	c.ents = append(c.ents, e)
	return nil
}
