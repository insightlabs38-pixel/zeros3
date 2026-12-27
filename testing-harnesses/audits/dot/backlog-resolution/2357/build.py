from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a="""	if err == nil && h.p.Version != consumeVersion {
		err = fmt.Errorf("version %d; this program reads %d", h.p.Version, consumeVersion)
	}
	if err != nil {"""
b="""	if err == nil && h.p.Version != consumeVersion {
		err = fmt.Errorf("version %d; this program reads %d", h.p.Version, consumeVersion)
	}
	if err == nil && !strings.HasPrefix(h.p.Source, consumeFeedSource) {
		// The rooted state and its cursor describe the same stream prefix.
		// Generation numbering may differ for a fork or revert; the offset
		// and source receipt identity may not.
		p := &h.p
		if p.Receipt == nil || p.Receipt.Version != streamCursorVersion ||
			p.Receipt.Stream != p.Stream || p.Receipt.Offset != p.Offset ||
			p.Origin < 0 || p.Offset < p.Origin {
			err = fmt.Errorf("%w: progress does not match stream receipt", errConsumeSource)
		}
	}
	if err != nil {"""
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b,1))
