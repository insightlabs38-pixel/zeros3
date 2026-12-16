# LR1024: Arrow reverses the DuckDB-tail layout recommendation

[PyArrow 26.0.1](https://pypi.org/project/pyarrow/26.0.1/) opens all
eight immutable files with a 64 KiB file read, clamped to file size.
Six fit in one read. On the two wider footers, Arrow asks for the
entire footer body next and repeats 65,528 logical bytes. The first
read is identical with data pre-buffer on or off, including for
metadata-only queries.

Feeding those actual requests into the footer calculator reverses
LR1018's thinner tail result: replacing End-64 with the precise
16,376-byte tail adds **16,376** logical source bytes per wide open
under no component reuse. Ideal reuse leaves the body union unchanged.
The same thinner layout saves about 49 KB in the DuckDB 2.0.1
model. A two-shape mix is near break-even at 25% DuckDB opens before
frame costs; that is a sensitivity illustration, not fleet traffic.
A native Arrow pair is the next test.

Data pre-buffer is a second knob: for the wide 192-column ends
projection it cuts observed query calls 18→9 but requests
22,886→28,368 bytes; the other tested projections reduce or tie calls without that
byte increase. All 48 file-interface cases match direct file access,
including one and two-column data and schema metadata. The two small
files read whole at open are explicitly retained as controls.
These are real client adapter extents and a conditional layout model,
not SDK HTTP requests, engine pack I/O, or timing.
