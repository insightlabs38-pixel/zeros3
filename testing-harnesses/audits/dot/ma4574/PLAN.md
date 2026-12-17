# MA4574: own only inventory paths, not their full digest/size lines
During an interrupted restore, retaining the path substrings can retain
their whole text lines as backing storage. Parse the already-buffered
line in bytes, own only the path and compare decimal canonicality without
formatting it again. Verify exact accepted rows, authenticated inventory
digest, length and refusal grammar. Use actual Go-distribution names
and measured retained Go heap rather than estimating by line widths.
