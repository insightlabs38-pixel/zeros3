from pathlib import Path
import difflib,sys
base=Path(sys.argv[1]).read_text()
s=base
def once(a,b):
 global s
 assert s.count(a)==1,(a[:150],s.count(a))
 s=s.replace(a,b)
once('''\tentries int64
}

func newStateRunWriter()''','''\tentries int64
\tspoolLimit int64
\tspool *os.File
\tspoolN int64
\tspoolHash hash.Hash
\tspoolErr error
\tspoolDisabled bool
\tspoolIndex, spoolSet []byte
}

func newStateRunWriter()''')
once('''func (w *stateRunWriter) add(k, v []byte) error {''','''// The local temporary output is private and is never itself referenced by a catalog.
func newAdaptiveStateRunWriter(limit int64) *stateRunWriter {
 w := newStateRunWriter()
 w.spoolLimit = limit
 return w
}

func (w *stateRunWriter) close() {
 if w.spool != nil {
  name := w.spool.Name()
  _ = w.spool.Close()
  _ = os.Remove(name)
  w.spool = nil
 }
}

func (w *stateRunWriter) runSize() int64 {
 if w.spool != nil { return w.spoolN }
 return int64(w.buf.Len())
}

func (w *stateRunWriter) writeRun(b []byte) {
 if w.spoolErr != nil { return }
 if w.spool == nil && !w.spoolDisabled && w.spoolLimit > 0 && int64(w.buf.Len())+int64(len(b)) > w.spoolLimit {
  f, err := os.CreateTemp("", "zeros3-state-run-*")
  if err != nil {
   // Availability of temporary storage is not a prerequisite for the old memory path.
   w.spoolDisabled = true
  } else {
   w.spool, w.spoolHash = f, sha256.New()
   old := w.buf.Bytes()
   w.writeRun(old)
   w.buf = bytes.Buffer{}
  }
 }
 if w.spool == nil { w.buf.Write(b); return }
 if w.spoolErr != nil { return }
 n, err := w.spool.Write(b)
 if err == nil && n != len(b) { err = io.ErrShortWrite }
 if err != nil { w.spoolErr = err; return }
 w.spoolN += int64(n)
 _, _ = w.spoolHash.Write(b)
}

func (w *stateRunWriter) add(k, v []byte) error {''')
once('''\t\tw.endBlock()
\t}
\treturn nil
}

func (w *stateRunWriter) endBlock()''','''\t\tw.endBlock()
\t}
\treturn w.spoolErr
}

func (w *stateRunWriter) endBlock()''')
once('''stateBlockRef{off: int64(w.buf.Len()), size: int64(len(b)), sum: sha256.Sum256(b), first: w.first})
\tw.buf.Write(b)''','''stateBlockRef{off: w.runSize(), size: int64(len(b)), sum: sha256.Sum256(b), first: w.first})
\tw.writeRun(b)''')
once('''r.SetAt, r.Set, r.IDs = int64(w.buf.Len()), hex.EncodeToString(ysum[:]), int64(len(w.ids))
\t\tw.buf.Write(y)
\t}
\tr.IndexAt = int64(w.buf.Len())''','''r.SetAt, r.Set, r.IDs = w.runSize(), hex.EncodeToString(ysum[:]), int64(len(w.ids))
        w.writeRun(y)
        if w.spoolLimit > 0 { w.spoolSet = y }
\t}
\tr.IndexAt = w.runSize()''')
once('''\tw.buf.Write(x)
\tb := w.buf.Bytes()
\tsum, isum := sha256.Sum256(b), sha256.Sum256(x)
\tr.Sum, r.Size, r.Index, r.Entries = hex.EncodeToString(sum[:]), int64(len(b)), hex.EncodeToString(isum[:]), w.entries
\treturn b, r''','''\tw.writeRun(x)
\tb := w.buf.Bytes()
\tisum := sha256.Sum256(x)
    if w.spool != nil {
        w.spoolIndex = x
        r.Sum = hex.EncodeToString(w.spoolHash.Sum(nil))
    } else {
        sum := sha256.Sum256(b)
        r.Sum = hex.EncodeToString(sum[:])
    }
    r.Size, r.Index, r.Entries = w.runSize(), hex.EncodeToString(isum[:]), w.entries
\treturn b, r''')
once('''\t\tw := newStateRunWriter()
\t\tfor _, k := range keys''','''\t\tw := newAdaptiveStateRunWriter(16 << 20)
        defer w.close()
\t\tfor _, k := range keys''')
once('''\t\tb, row := w.finish()
\t\trow.Written = next.Gen
\t\tif err := c.putRun(ctx, b, row); err != nil''','''\t\tif err := ctx.Err(); err != nil { return StateGeneration{}, err }
        row, err := c.putRunWriter(ctx, w, next.Gen)
        w.close()
\t\tif err != nil''')
once('''\tw := newStateRunWriter()
\tfor {
\t\tvar low []byte''','''\tw := newAdaptiveStateRunWriter(16 << 20)
    defer w.close()
\tfor {
        if err := ctx.Err(); err != nil { return stateRun{}, err }
\t\tvar low []byte''')
once('''\tb, row := w.finish()
\trow.Written = gen
\tif err := c.putRun(ctx, b, row); err != nil''','''\trow, err := c.putRunWriter(ctx, w, gen)
\tif err != nil''')
once('''// seenIDs says which of ids the runs hold:''','''// putRunWriter preserves the ordinary single PUT and its receipt. The
// transport must release the file reader before the caller removes the spool.
func (c *streamStateClient) putRunWriter(ctx context.Context, w *stateRunWriter, gen uint64) (stateRun, error) {
 if err := ctx.Err(); err != nil { return stateRun{},err }
 b, r := w.finish()
 if w.spoolErr != nil { return stateRun{}, w.spoolErr }
 r.Written = gen
 if w.spool == nil { return r, c.putRun(ctx, b, r) }
 ix, err := parseStateRunIndex(r, w.spoolIndex)
 if err == nil && r.IDs > 0 { err = ix.parseSet(w.spoolSet) }
 if err != nil { return stateRun{}, err }
 cfg := c.s.cfg
 key := c.runKey(r)
 var wg sync.WaitGroup
 wg.Add(1)
 body := &trackedBody{Reader: io.NewSectionReader(w.spool, 0, r.Size), wg: &wg}
 req, err := http.NewRequestWithContext(ctx, http.MethodPut, strings.TrimRight(cfg.Endpoint, "/")+syncObjectPath(cfg.Bucket, key), body)
 if err != nil { body.Close(); return stateRun{}, err }
 req.ContentLength = r.Size
 if err = signSigV4Request(req, cfg.Creds, cfg.Region, r.Sum, time.Now()); err != nil { body.Close(); return stateRun{}, err }
 c.stats.Requests++
 resp, err := cfg.client().Do(req)
 defer wg.Wait()
 if err != nil { return stateRun{}, err }
 defer resp.Body.Close()
 data, err := readPeerBody(resp, maxPeerResponseBytes)
 if err != nil { return stateRun{}, err }
 switch resp.StatusCode {
 case http.StatusOK:
  c.stats.Written += r.Size
  c.stats.RunsWritten++
  c.cache[r.Sum] = ix
  return r, nil
 case http.StatusPreconditionFailed, http.StatusConflict:
  return stateRun{}, errStateConflict
 }
 return stateRun{}, fmt.Errorf("stream state: PUT %s: %w", key, nativeError(resp,data))
}

// seenIDs says which of ids the runs hold:''')
Path(sys.argv[2]).write_text(s)
