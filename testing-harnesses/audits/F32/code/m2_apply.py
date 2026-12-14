#!/usr/bin/env python3
"""m2_apply.py ZEROS3_GO: F32 M2 research patch (model range reads, off by default) in place.
Kind 8 (model) representations have an exact range reader (repMDReadModelRange: only the tensor windows a
range overlaps, recursively through XOR bases) that served reads never use: a range of a model body falls back
to reconstructing the whole object. With ZEROS3_MODEL_RANGES=1 served ranges use it."""
import sys
p=sys.argv[1]; s=open(p).read()
def rep(old,new):
    global s
    assert s.count(old)==1, old[:80]
    s=s.replace(old,new)
rep('''	case repKindBitPatch:
		return func(w io.Writer) error { return bitPatchRead(c, off, n, w) }, nil
	case repKindDeflateTranslate:
		return func(w io.Writer) error { return deflateTranslateRead(c, off, n, w) }, nil
	}
	return nil, nil
}''','''	case repKindBitPatch:
		return func(w io.Writer) error { return bitPatchRead(c, off, n, w) }, nil
	case repKindDeflateTranslate:
		return func(w io.Writer) error { return deflateTranslateRead(c, off, n, w) }, nil
	case repKindModel: // F32 (research): only the tensor windows the range overlaps
		if repModelRanges && n <= 64<<20 {
			return func(w io.Writer) error {
				b, err := repMDReadModelRange(c, off, n)
				if err == nil {
					_, err = w.Write(b)
				}
				return err
			}, nil
		}
	}
	return nil, nil
}

// repModelRanges (F32 research, ZEROS3_MODEL_RANGES=1) serves ranges of model (kind 8) representations through
// repMDReadModelRange instead of reconstructing the whole object for every range. Off by default.
var repModelRanges = os.Getenv("ZEROS3_MODEL_RANGES") == "1"''')
rep('''	default:
		b.noSeek = true
		return 0, false, nil
	}
	if int64(len(buf)) != want {
		return 0, true, fmt.Errorf("%w: range read returned %d of %d bytes", errAuthMismatch, len(buf), want)''','''	case repKindModel:
		if !repModelRanges || want > 64<<20 {
			b.noSeek = true
			return 0, false, nil
		}
		part, err := repMDReadModelRange(call, off, want)
		if errors.Is(err, errRepUnsupported) { // a framed member: the whole-object path still serves it
			b.noSeek = true
			return 0, false, nil
		}
		if err != nil {
			return 0, true, err
		}
		buf = append(buf, part...)
	default:
		b.noSeek = true
		return 0, false, nil
	}
	if int64(len(buf)) != want {
		return 0, true, fmt.Errorf("%w: range read returned %d of %d bytes", errAuthMismatch, len(buf), want)''')
open(p,'w').write(s)
