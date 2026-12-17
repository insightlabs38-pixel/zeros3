# MA4820: bounded JSON emission avoids the full response allocation

Standalone native Go encoding on a validated typed response,
before any HTTP integration. Both arms write to the same SHA-256
sink and must match exact byte length and digest. Normal and
race passed the empty/small and wide responses, escaped
Unicode/HTML, invalid summary before any output, and writer
failure. Four rotated ordinary/race rounds per size.

For 150,000 rows (42.0 MB response), ordinary encode+sink time
was 103 ms against stock 140 and 158 ms medians, faster than
both in 3/4 rounds. Total allocation in this phase was ~35 KB
instead of 168–294 MB. Under race it was 49.4 MB instead of
293.6 MB median; timing won just 1/4 wide rounds. Ordinary
40k timing won only 2/4. Stock variability reflects encoder
buffer pool retention; no claim of a fixed-size saving.

Existing live descriptor memory, socket/TLS, validation and
client decode costs are not counted. MA4824 will test the actual
signed HTTP path, exact bodies, early close, and TLS. No default
or format change yet.
