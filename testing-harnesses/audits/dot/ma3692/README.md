# MA3692: tiny DEFLATE predictor pool did not pay

Every timed ZIP read remained byte-exact, including whole
and interior inputs with two public wheels and a native
mixed archive. Ordinary and race both matched original ZIP
integrity cases and retained matching candidate order across
consecutive isolated tiny windows.

The special pool actually ran: 28 calls for a whole SQLGlot
wheel and four in each large-binary and mixed control. It
didn't improve SQLGlot time in any of the five paired
interleavings, and median allocation rose from 21.3–22.1
MB to 23.3 MB. Pydantic's 583 ms median was below both
stock medians (622–762 ms), but beat both in only two of
five pairs and added about 0.8 MB. The native mixed case
and interiors showed no reliable improvement.

Hold the additional pool. MA3708 tests reuse through the
existing window pool and counts actual avoided full clears;
the earlier nominal cost of clearing 256 KiB alone is not
evidence that this route helps a whole archive.
