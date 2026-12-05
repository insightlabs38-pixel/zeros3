from pathlib import Path

s=Path('tmp/control/zeros3.go').read_text()
x=s
key='func recoverPackParity(pack io.ReaderAt, packSize int64, sidecar io.Reader, sideSize int64, dst io.Writer) (packParityReport, error) {'
needle=x.index(key)
x=x[:needle]+x[needle:].replace(key,key+'''
	return recoverPackParityOnDamage(pack, packSize, sidecar, sideSize, dst, nil)
}

// onDamage is called before emitting the first repaired stripe. The bytes
// emitted so far have all matched the sidecar and have no reconstruction.
func recoverPackParityOnDamage(pack io.ReaderAt, packSize int64, sidecar io.Reader, sideSize int64, dst io.Writer, onDamage func(int64) error) (packParityReport, error) {''',1)
i=x.index('func recoverPackParityOnDamage(')
j=x.index('// stagePackParityOutput',i)
chunk=x[i:j].replace('''			restored++
''','''			if restored == 0 && onDamage != nil {
				if err := onDamage(off); err != nil {
					return report, err
				}
			}
			restored++
''')
x=x[:i]+chunk+x[j:]
p=x.index('func restorePackParity(')
j=x.index('// installPackParity',p)
old=x[p:j]
i=old.index('\tf, err :=')
end=old.index('\treturn stagePackParityOutput')
x=x[:p]+'''func restorePackParity(pack, sidecar, output string) (packParityReport, error) {
	return withPackParityInputs(pack, sidecar, func(f *packFile, p *os.File, packSize, sideSize int64) (packParityReport, error) {
		return stagePackParityOutput(output, func(dst *os.File) (packParityReport, error) {
			return recoverPackParity(f, packSize, p, sideSize, dst)
		}, true)
	})
}

func withPackParityInputs(pack, sidecar string, use func(*packFile, *os.File, int64, int64) (packParityReport, error)) (packParityReport, error) {
'''+old[i:end]+'''	return use(f, p, fi.Size(), pi.Size())
}

// packParityLazyWriter initially discards already checked stripes. After the
// first reconstruction, it writes to the install staging file.
type packParityLazyWriter struct{ file *os.File }

func (w *packParityLazyWriter) Write(p []byte) (int, error) {
	if w.file == nil {
		return len(p), nil
	}
	return w.file.Write(p)
}

func stageInstallPackParity(pack, sidecar, output string) (packParityReport, error) {
	return withPackParityInputs(pack, sidecar, func(f *packFile, p *os.File, packSize, sideSize int64) (packParityReport, error) {
		var out packParityLazyWriter
		defer func() {
			if out.file != nil {
				out.file.Close()
			}
		}()
		report, err := recoverPackParityOnDamage(f, packSize, p, sideSize, &out, func(off int64) error {
			var err error
			out.file, err = os.OpenFile(output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
			if err != nil {
				return err
			}
			// The copy is checked again by whole-pack and record validation on
			// the staged output before publication. The caller holds the store lock.
			n, err := io.Copy(out.file, io.NewSectionReader(f, 0, off))
			if err == nil && n != off {
				err = io.ErrUnexpectedEOF
			}
			return err
		})
		if err != nil {
			return report, err
		}
		path := pack
		if out.file != nil {
			if err := errors.Join(out.file.Sync(), out.file.Close()); err != nil {
				return report, err
			}
			out.file = nil
			if err := syncDir(filepath.Dir(output)); err != nil {
				return report, err
			}
			path = output
		}
		info, _, err := verifyPackFile(path)
		if err != nil {
			return report, err
		}
		if info.size != packSize && path == pack {
			return report, errors.New("pack changed during parity install")
		}
		report.PackID = info.id
		return report, nil
	})
}

'''+x[j:]
x=x.replace('report, err = restorePackParity(pack, sidecar, recovered)','report, err = stageInstallPackParity(pack, sidecar, recovered)',1)
Path('tmp/lazy/zeros3.go').write_text(x)

# Candidate B: write the sidecar from the same sequential bytes that the native
# verifier validates. Capture exactly the footer consumed by layout validation.
i=s.index('func verifyPackFileReport(')
j=s.index('// verifyPackExact',i)
f=s[i:j]
a=f.index('\tbody := sha256.New()')
f=f[:a]+'''	return verifyPackOpened(f, info, entries, accept, damaged, nil)
}

func verifyPackOpened(f *packFile, info packInfo, entries []packEntry, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error), tap io.Writer) (packInfo, []packEntry, error) {
'''+f[a:]
f=f.replace('''	r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, info.size-packFooterSize), body), 1<<20)''','''	var proof io.Writer = body
	if tap != nil {
		proof = io.MultiWriter(body, tap)
	}
	r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, info.size-packFooterSize), proof), 1<<20)''')
tap=s[:i]+f+s[j:]
i=tap.index('func makePackParity(')
j=tap.index('func restorePackParity(',i)
tap=tap[:i]+'''// Capture the precise footer read by the structural validator. The resulting
// sidecar never uses footer bytes from a second pathname or a later read.
type parityLayoutReader struct {
	io.ReaderAt
	footerAt int64
	footer   [packFooterSize]byte
}

func (r *parityLayoutReader) ReadAt(p []byte, off int64) (int, error) {
	n, err := r.ReaderAt.ReadAt(p, off)
	if err == nil && off == r.footerAt && n == len(r.footer) {
		copy(r.footer[:], p)
	}
	return n, err
}

func makePackParity(pack, sidecar string) (packParityReport, error) {
	f, err := openPackScan(pack)
	if err != nil {
		return packParityReport{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return packParityReport{}, err
	}
	layout := &parityLayoutReader{ReaderAt: f, footerAt: st.Size() - packFooterSize}
	entries, id, err := readPackLayout(layout, st.Size())
	if err != nil {
		return packParityReport{}, err
	}
	info := newPackInfo(hex.EncodeToString(id[:]), pack, st.Size(), entries)
	return stagePackParityOutput(sidecar, func(dst *os.File) (packParityReport, error) {
		in, out := io.Pipe()
		type result struct {
			report packParityReport
			err    error
		}
		done := make(chan result, 1)
		go func() {
			report, err := encodePackParity(in, info.size, info.id, dst)
			in.CloseWithError(err)
			done <- result{report, err}
		}()
		_, _, err := verifyPackOpened(f, info, entries, nil, nil, out)
		if err == nil {
			_, err = out.Write(layout.footer[:])
		}
		out.CloseWithError(err)
		res := <-done
		if err != nil {
			return res.report, errors.Join(err, res.err)
		}
		return res.report, res.err
	}, false)
}

'''+tap[j:]
Path('tmp/tap/zeros3.go').write_text(tap)

# Strictly gate the lazy behavior by valid v1 sidecar geometry: if the sidecar
# can describe only one stripe, no already-verified prefix can be reread.
gated=x
a=gated.index('// packParityLazyWriter')
b=gated.index('// installPackParity',a)
sect=gated[a:b].replace('''		var out packParityLazyWriter''','''		if sideSize > packParitySize(packParityStripe) {
			return stagePackParityOutput(output, func(dst *os.File) (packParityReport, error) {
				return recoverPackParity(f, packSize, p, sideSize, dst)
			}, true)
		}
		var out packParityLazyWriter''')
p=sect.index('\t\t\t// The copy is checked')
q=sect.index('\t\t})',p)
sect=sect[:p]+'''			return nil
'''+sect[q:]
sect=sect.replace('''			var err error
			out.file, err''','''			if off != 0 {
				return errors.New("single-stripe recovery has a verified prefix")
			}
			var err error
			out.file, err''')
sect=sect.replace('''			if err := errors.Join(out.file.Sync(), out.file.Close()); err != nil {
				return report, err
			}
			out.file = nil''','''			err := errors.Join(out.file.Sync(), out.file.Close())
			out.file = nil
			if err != nil {
				return report, err
			}''')
gated=gated[:a]+sect+gated[b:]
p=Path('tmp/gated/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(gated)

# The parity encoder independently checks the same verified byte stream
# against info.id before publishing. In that strict path, it can own the only
# body digest; un-tapped readers retain the ordinary verifier.
proof=tap.replace('''	var proof io.Writer = body
	if tap != nil {
		proof = io.MultiWriter(body, tap)
	}''','''	var proof io.Writer = body
	if tap != nil {
		proof = tap
	}''',1)
a=proof.index('func verifyPackOpened(')
b=proof.index('// verifyPackExact',a)
slow=proof[a:b].replace('if hex.EncodeToString(body.Sum(nil)) != info.id {','if tap == nil && hex.EncodeToString(body.Sum(nil)) != info.id {',1)
proof=proof[:a]+slow+proof[b:]
p=Path('tmp/tap-hash/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(proof)
# Narrow the proof delegation in the retained, single-digest patch.
proof=proof.replace(
    'func verifyPackOpened(f *packFile, info packInfo, entries []packEntry, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error), tap io.Writer)',
    '''// parityBodyProof is used only by makePackParity. Its encoder checks the
// same stream against the original footer's body SHA before any sidecar is
// published. Ordinary native verification never uses a delegated proof.
type parityBodyProof struct{ stream *io.PipeWriter }

func verifyPackOpened(f *packFile, info packInfo, entries []packEntry, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error), tap *parityBodyProof)''',
    1,
).replace('proof = tap\n','proof = tap.stream\n',1).replace(
    'verifyPackOpened(f, info, entries, nil, nil, out)',
    'verifyPackOpened(f, info, entries, nil, nil, &parityBodyProof{stream: out})',1,
)
p.write_text(proof)
