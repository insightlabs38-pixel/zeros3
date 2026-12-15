# MA3706: qualified exact endpoint for small STORED ZIP reads

Clean DF106/107 patch caps canonical plaintext read-ahead
at the exact requested endpoint when the last selected
segment is STORED. Only STORED has the necessary one-to-one
offset mapping. RAW/DEFLATE and the verified underlying
readers keep their original rules.

Large and small native archives matched exact whole, edge,
middle, trailing and other clipped bytes, with the old
short-read/no-output behavior and existing indexed integrity
and concurrent first-touch controls. Five normal and four
race groups, producer verification, Linux amd64/arm64 and
exact forward/inverse application passed. MA3694 separately
priced two 4 KiB routes; no physical-device or remote read
claim follows from its canonical-reader counters.
