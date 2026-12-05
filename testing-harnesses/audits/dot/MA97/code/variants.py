from pathlib import Path
import sys
base,out=map(Path,sys.argv[1:3]); modes=set(sys.argv[3:]); s=base.read_text()
def edit(fn,old,new):
 global s
 start=s.index("func "+fn+"(")
 end=s.index("\n// Port source:",start)
 p=s[start:end]
 assert p.count(old)==1,(fn,old,p.count(old))
 s=s[:start]+p.replace(old,new)+s[end:]
if "bulk" in modes:
 edit("repSNParse",'''for i := uint32(0); i < c.Len; i++ { // byte by byte: copies may overlap
				out = append(out, out[len(out)-int(c.Off)])
			}''','''pos := len(out)
			end := pos + int(c.Len)
			out = out[:end]
			off := int(c.Off)
			// Nonoverlapping matches need one copy. An overlapping match
			// starts with its exact available period, then doubles.
			n := copy(out[pos:end], out[pos-off:pos])
			for n < end-pos {
				n += copy(out[pos+n:end], out[pos:pos+n])
			}''')
if "verify" in modes:
 edit("repSNReplay",'''for k := pos; k < end; k++ {
				if child[k] != child[k-int(c.Off)] {
					return fmt.Errorf("%w: command %d copy differs from the child at %d", repSNErrMismatch, i, k)
				}
			}''','''prior := pos - int(c.Off)
			if !bytes.Equal(child[pos:end], child[prior:prior+end-pos]) {
				for k := pos; k < end; k++ {
					if child[k] != child[k-int(c.Off)] {
						return fmt.Errorf("%w: command %d copy differs from the child at %d", repSNErrMismatch, i, k)
					}
				}
			}''')
if "uv" in modes:
 edit("repSNuvLen",'''var b [binary.MaxVarintLen64]byte
	return binary.PutUvarint(b[:], v)''','''return max(1, (bits.Len64(v)+6)/7)''')
if {"lazy","wire"} & modes:
 fn="repSNParse"
 edit(fn,'''(decoded []byte, cmds []repSNCmd, err error) {
	lim = lim.norm()''','''(decoded []byte, cmds []repSNCmd, err error) {
	out, cmds, _, err := repSNParseCapture(src, lim, 1)
	return out, cmds, err
}

// Capture mode 0 validates and returns only decoded bytes; 1 also records
// command structs; 2 records identical marshal bytes directly.
func repSNParseCapture(src []byte, lim repSNLimits, capture uint8) (decoded []byte, cmds []repSNCmd, wire []byte, err error) {
	lim = lim.norm()''')
 # Only alter returns inside the shared implementation.
 start=s.index('func repSNParseCapture('); end=s.index('\n// Port source:',start)
 inner=s[start:end].replace("return nil, nil, ", "return nil, nil, nil, ").replace("return out, cmds, nil","return out, cmds, wire, nil")
 s=s[:start]+inner+s[end:]
 edit("repSNParseCapture",'''s := n
	for s < len(src) {
		if len(cmds) >= lim.MaxCommands''','''s := n
	var count int
	for s < len(src) {
		if count >= lim.MaxCommands''')
 edit("repSNParseCapture",'''cmds = append(cmds, c)''','''switch capture {
		case 1:
			cmds = append(cmds, c)
		case 2:
			wire = repSNAppendCommand(wire, c)
		}
		count++''')
 old='''		code := uint64(c.Kind)
		if c.Kind == repSNLiteral && c.Form != repSNminForm(c.Len) {
			code = 3 + uint64(c.Form)
		}
		b = binary.AppendUvarint(b, uint64(c.Len)<<3|code)
		if c.Kind != repSNLiteral {
			b = binary.AppendUvarint(b, uint64(c.Off))
		}
	}
	return b'''
 edit("repSNMarshal",old,'''		b = repSNAppendCommand(b, c)
	}
	return b
}

func repSNAppendCommand(b []byte, c repSNCmd) []byte {
	code := uint64(c.Kind)
	if c.Kind == repSNLiteral && c.Form != repSNminForm(c.Len) {
		code = 3 + uint64(c.Form)
	}
	b = binary.AppendUvarint(b, uint64(c.Len)<<3|code)
	if c.Kind != repSNLiteral {
		b = binary.AppendUvarint(b, uint64(c.Off))
	}
	return b''')
 if "lazy" in modes:
  edit("(c *repPQCompressor) Analyze",'''body, cmds, err := repSNParse(payload, repSNLimits{MaxDecoded: c.lim.MaxPage})''','''lim := repSNLimits{MaxDecoded: c.lim.MaxPage}
		var capture uint8
		if c.NoPredict {
			capture = 2
		}
		body, _, wire, err := repSNParseCapture(payload, lim, capture)''')
  edit("(c *repPQCompressor) Analyze",'''return body, repPQCompRec{ID: repPQCompSnapCmds, Cmds: repSNMarshal(cmds)}, nil''','''if !c.NoPredict {
			// On a miss, reconstruct the exact side recipe. Keep this
			// non-default path explicit; successful predictions keep no commands.
			_, _, wire, err = repSNParseCapture(payload, lim, 2)
			if err != nil {
				return nil, rec, repPQcorrupt("snappy page: %v", err)
			}
		}
		if wire == nil {
			wire = []byte{} // old Marshal's empty result was non-nil
		}
		return body, repPQCompRec{ID: repPQCompSnapCmds, Cmds: wire}, nil''')
 else:
  edit("(c *repPQCompressor) Analyze",'''body, cmds, err := repSNParse(payload, repSNLimits{MaxDecoded: c.lim.MaxPage})''','''body, _, wire, err := repSNParseCapture(payload, repSNLimits{MaxDecoded: c.lim.MaxPage}, 2)''')
  edit("(c *repPQCompressor) Analyze",'''return body, repPQCompRec{ID: repPQCompSnapCmds, Cmds: repSNMarshal(cmds)}, nil''','''if wire == nil {
			wire = []byte{}
		}
		return body, repPQCompRec{ID: repPQCompSnapCmds, Cmds: wire}, nil''')
out.write_text(s)
if "reserve" in modes:
 edit("(c *repPQCompressor) Replay",'''var out bytes.Buffer
		if err := repSNReplay(&out, body, cmds); err != nil {''','''var out bytes.Buffer
		// The checked command list determines the exact compressed length.
		// Cap the eager reserve independently of caller-configured limits.
		n := repSNuvLen(uint64(len(body)))
		for _, cmd := range cmds {
			switch cmd.Kind {
			case repSNLiteral:
				n += 1 + int(cmd.Form) + int(cmd.Len)
			case repSNCopy1:
				n += 2
			case repSNCopy2:
				n += 3
			case repSNCopy4:
				n += 5
			}
			if n > 4<<20 {
				break
			}
		}
		if n <= 4<<20 {
			out.Grow(n)
		}
		if err := repSNReplay(&out, body, cmds); err != nil {''')
 out.write_text(s)
if "rewire" in modes:
 assert "lazy" in modes
 edit("(c *repPQCompressor) Analyze",'''_, _, wire, err = repSNParseCapture(payload, lim, 2)''','''_, _, wire, err = repSNParseCapture(payload, lim, 3)''')
 # The second pass follows the already validated stream and retains its
 # command bounds without repeating output copies.
 edit("repSNParseCapture",'''out := make([]byte, 0, ulen)
	s := n''','''var out []byte
	if capture != 3 {
		out = make([]byte, 0, ulen)
	}
	pos := 0
	s := n''')
 edit("repSNParseCapture",'''if uint64(len(out))+uint64(ln) > ulen''','''if uint64(pos)+uint64(ln) > ulen''')
 edit("repSNParseCapture",'''out = append(out, src[s:s+int(ln)]...)
			s += int(ln)''','''if capture != 3 {
				out = append(out, src[s:s+int(ln)]...)
			}
			s += int(ln)''')
 edit("repSNParseCapture",'''if c.Off == 0 || uint64(c.Off) > uint64(len(out)) {
				return nil, nil, nil, repSNcorrupt("copy offset %d with %d bytes produced", c.Off, len(out))''','''if c.Off == 0 || uint64(c.Off) > uint64(pos) {
				return nil, nil, nil, repSNcorrupt("copy offset %d with %d bytes produced", c.Off, pos)''')
 edit("repSNParseCapture",'''if uint64(len(out))+uint64(c.Len) > ulen''','''if uint64(pos)+uint64(c.Len) > ulen''')
 start=s.index('func repSNParseCapture('); end=s.index('\n// Port source:',start)
 body=s[start:end]
 i=body.index('			pos := len(out)' if "bulk" in modes else '			for i := uint32(0);')
 j=body.index('\n		}\n		switch capture',i)
 body=body[:i]+'			if capture != 3 {\n'+body[i:j]+'\n			}'+body[j:]
 s=s[:start]+body+s[end:]
 edit("repSNParseCapture",'''case 2:
			wire = repSNAppendCommand(wire, c)
		}
		count++
	}
	if uint64(len(out)) != ulen {
		return nil, nil, nil, repSNcorrupt("decoded %d bytes, declared %d", len(out), ulen)''','''case 2, 3:
			wire = repSNAppendCommand(wire, c)
		}
		count++
		pos += int(c.Len)
	}
	if uint64(pos) != ulen {
		return nil, nil, nil, repSNcorrupt("decoded %d bytes, declared %d", pos, ulen)''')
 out.write_text(s)
if "adaptive" in modes:
 edit("repSNUnmarshal",'''var cmds []repSNCmd
	var total int64''','''var cmds []repSNCmd
	var total int64
	encoded := len(b)''')
 edit("repSNUnmarshal",'''total += int64(c.Len)
		cmds = append(cmds, c)''','''total += int64(c.Len)
		cmds = append(cmds, c)
		if len(cmds) == 4096 && len(b) != 0 && total < decodedLen {
			// Reserve only after the validated prefix supplies a sample.
			// Cap the estimate by remaining input, output, command limit,
			// and an independent allocation bound.
			consumed := encoded - len(b)
			projected := int(min(min(int64(len(b)), int64(consumed)*32)*4096/int64(consumed), int64(128<<10)))
			extra := min(projected, lim.MaxCommands-len(cmds), int(min(decodedLen-total, int64(len(b)))))
			if extra > 2*len(cmds) {
				cmds = slices.Grow(cmds, extra)
			}
		}''')
 out.write_text(s)
if "hybrid" in modes:
 assert "bulk" in modes
 begin=s.index('// Nonoverlapping matches need one copy.')
 a=s.rfind('\n',0,begin)+1
 tail=s.index('n += copy(out[pos+n:end], out[pos:pos+n])',begin)
 b=s.index('}',tail)+1
 x=s[a:b]
 tab=x[:len(x)-len(x.lstrip())]
 s=s[:a]+tab+'''if end-pos < 12 {
				for k := pos; k < end; k++ {
					out[k] = out[k-off]
				}
			} else {
'''+x+'\n'+tab+'}'+s[b:]
 if "verify" in modes:
  edit("repSNReplay",'''if !bytes.Equal(child[pos:end], child[prior:prior+end-pos]) {''','''if end-pos < 12 || !bytes.Equal(child[pos:end], child[prior:prior+end-pos]) {''')
 out.write_text(s)
if "stream" in modes:
 assert "adaptive" not in modes
 edit("repSNUnmarshal",'''func repSNUnmarshal(b []byte, decodedLen int64, lim repSNLimits) ([]repSNCmd, error) {
	lim = lim.norm()''','''func repSNUnmarshal(b []byte, decodedLen int64, lim repSNLimits) ([]repSNCmd, error) {
	var cmds []repSNCmd
	err := repSNWalkCommands(b, decodedLen, lim, func(c repSNCmd) error {
		cmds = append(cmds, c)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return cmds, nil
}

func repSNWalkCommands(b []byte, decodedLen int64, lim repSNLimits, visit func(repSNCmd) error) error {
	lim = lim.norm()''')
 a=s.index("func repSNWalkCommands(")
 b=s.index("\n// Port source:",a)
 x=s[a:b].replace("return nil, fmt.Errorf(","return fmt.Errorf(").replace("return nil, err","return err")
 x=x.replace("var cmds []repSNCmd","var count int").replace("len(cmds) >= lim.MaxCommands","count >= lim.MaxCommands")
 x=x.replace("cmds = append(cmds, c)",'''count++
		if err := visit(c); err != nil {
			return err
		}''')
 x=x.replace("return cmds, nil","return nil")
 s=s[:a]+x+s[b:]
 edit("repSNReplay",'''func repSNReplay(w io.Writer, child []byte, cmds []repSNCmd) error {
	var hdr''','''func repSNReplay(w io.Writer, child []byte, cmds []repSNCmd) error {
	return repSNReplayCommands(w, child, func(visit func(repSNCmd) error) error {
		for _, c := range cmds {
			if err := visit(c); err != nil {
				return err
			}
		}
		return nil
	})
}

func repSNReplayCommands(w io.Writer, child []byte, walk func(func(repSNCmd) error) error) error {
	var hdr''')
 edit("repSNReplayCommands",'''var buf [8]byte
	for i, c := range cmds {''','''var buf [8]byte
	i := 0
	if err := walk(func(c repSNCmd) error {''')
 edit("repSNReplayCommands",'''pos = end
	}
	if pos != len(child) {''','''pos = end
		i++
		return nil
	}); err != nil {
		return err
	}
	if pos != len(child) {''')
 fn="(c *repPQCompressor) Replay"
 a=s.index('case repPQCompSnapCmds:',s.index('func '+fn+'('))
 b=s.index('case repPQCompZstd:',a)
 old=s[a:b]
 s=s[:a]+'''case repPQCompSnapCmds:
		lim := repSNLimits{MaxDecoded: c.lim.MaxPage}
		// Check the complete recipe before replay, as in the materialized
		// path. Keep the same distinction between recipe and child errors.
		n := repSNuvLen(uint64(len(body)))
		if err := repSNWalkCommands(rec.Cmds, int64(len(body)), lim, func(cmd repSNCmd) error {
			if n > 4<<20 {
				return nil
			}
			switch cmd.Kind {
			case repSNLiteral:
				n += 1 + int(cmd.Form) + int(cmd.Len)
			case repSNCopy1:
				n += 2
			case repSNCopy2:
				n += 3
			case repSNCopy4:
				n += 5
			}
			return nil
		}); err != nil {
			return nil, repPQrecipeErr("snappy commands: %v", err)
		}
		var out bytes.Buffer
		if n <= 4<<20 {
			out.Grow(n)
		}
		err := repSNReplayCommands(&out, body, func(visit func(repSNCmd) error) error {
			return repSNWalkCommands(rec.Cmds, int64(len(body)), lim, visit)
		})
		if err != nil {
			return nil, repPQrecipeErr("snappy replay: %v", err)
		}
		return out.Bytes(), nil
	'''+s[b:]
 out.write_text(s)
if "guard" in modes:
 rep="repSNReplayCommands" if "stream" in modes else "repSNReplay"
 edit(rep,'''n := binary.PutUvarint(hdr[:], uint64(len(child)))
	if uint64(len(child)) > 1<<32-1 {
		return fmt.Errorf("%w: child of %d bytes", repSNErrLimit, len(child))
	}''','''if uint64(len(child)) > 1<<32-1 {
		return fmt.Errorf("%w: child of %d bytes", repSNErrLimit, len(child))
	}
	n := binary.PutUvarint(hdr[:], uint64(len(child)))''')
 out.write_text(s)
