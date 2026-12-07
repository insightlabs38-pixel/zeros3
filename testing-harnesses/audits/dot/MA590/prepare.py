import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text()
def swap(a,b):
    global s
    assert s.count(a)==1, a
    s=s.replace(a,b)
swap('func repPQParsePageHeader(b []byte, lim repPQLimits) (*repPQPage, error) {\n\tlim = lim.norm()\n\tr := repTCNewReader(b, lim.Thrift)\n\tp := &repPQPage{IsComp: true}',
'''func repPQParsePageHeader(b []byte, lim repPQLimits) (*repPQPage, error) {
	p := new(repPQPage)
	if err := repPQParsePageHeaderInto(b, lim, p); err != nil {
		return nil, err
	}
	return p, nil
}

// Keep complete header validation independent of how the caller stores the result.
func repPQParsePageHeaderInto(b []byte, lim repPQLimits, p *repPQPage) error {
	lim = lim.norm()
	r := repTCNewReader(b, lim.Thrift)
	*p = repPQPage{IsComp: true}''')
a=s.index('func repPQParsePageHeaderInto')
b=s.index('// Port source:',a+10)
p=s[a:b]
assert p.count('return nil, ')==6,p[-1800:]
p=p.replace('return nil, ','return ').replace('return p, nil','return nil')
s=s[:a]+p+s[b:]
swap('type repPQSeg struct {','''// The immutable replay has already validated the complete raw header. Keep
// just the original-width fields read during replay, without narrowing them.
type repPQReplayPage struct {
	Type, Comp, NumValues, Enc int32
}

type repPQSeg struct {''')
swap('Page       *repPQPage\n\tOff, Total int64','Page       *repPQReplayPage\n\tOff, Total int64')
swap('var lastPage *repPQPage','var lastPage *repPQReplayPage')
swap('''				var err error
				pg, err = repPQParsePageHeader(s.Hdr, lim)
				if err != nil || pg.HdrLen != len(s.Hdr) {
					r.fail("segment %d: page header (%v)", i, err)
					break
				}
				lastHeader, lastPage = nil, nil
				if ncols > 32 && pg.Comp == pg.Uncomp {
					lastHeader, lastPage = s.Hdr, pg
				}
			}
			s.Page = pg
			s.Total = int64(pg.HdrLen) + int64(pg.Comp)''','''				var full repPQPage
				err := repPQParsePageHeaderInto(s.Hdr, lim, &full)
				if err != nil || full.HdrLen != len(s.Hdr) {
					r.fail("segment %d: page header (%v)", i, err)
					break
				}
				pg = &repPQReplayPage{full.Type, full.Comp, full.NumValues, full.Enc}
				lastHeader, lastPage = nil, nil
				if ncols > 32 && full.Comp == full.Uncomp {
					lastHeader, lastPage = s.Hdr, pg
				}
			}
			s.Page = pg
			s.Total = int64(len(s.Hdr)) + int64(pg.Comp)''')
swap('func (l repPQsegLayout) encodeLevels(pg *repPQPage','func (l repPQsegLayout) encodeLevels(pg *repPQReplayPage')
swap('func (l repPQsegLayout) encodeValues(pg *repPQPage','func (l repPQsegLayout) encodeValues(pg *repPQReplayPage')
swap('return repPQencodeLevelFields(pg, c, defs, lay.','return repPQencodeLevelFields(pg.Type, c, defs, lay.')
swap('return repPQencodeLevelFields(pg, c, defs, l.','return repPQencodeLevelFields(pg.Type, c, defs, l.')
swap('func repPQencodeLevelFields(pg *repPQPage','func repPQencodeLevelFields(typ int32')
swap('return repPQencodeValueFields(pg, c, d, pc, lay.','return repPQencodeValueFields(pg.Enc, c, d, pc, lay.')
swap('return repPQencodeValueFields(pg, c, d, pc, l.','return repPQencodeValueFields(pg.Enc, c, d, pc, l.')
swap('func repPQencodeValueFields(pg *repPQPage','func repPQencodeValueFields(enc int32')
a=s.index('func repPQencodeLevelFields')
b=s.index('func repPQencodeValues',a)
s=s[:a]+s[a:b].replace('pg.Type','typ')+s[b:]
a=s.index('func repPQencodeValueFields')
b=s.index('// Port source:',a)
s=s[:a]+s[a:b].replace('pg.Enc','enc')+s[b:]
pathlib.Path(sys.argv[2]).write_text(s)
