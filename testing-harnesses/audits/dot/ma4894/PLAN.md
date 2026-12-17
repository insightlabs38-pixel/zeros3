# MA4894: proposed bounded small-item coalescer

If MA4890 confirms the fanout reversal and coalescer advantage, compose
the native envelope-only producer from pristine with a coalescer for at
least 64 captured items whose largest single body is at most 4 KiB.
Keep the existing wide aggregate threshold and complete admission gate.
Do not use the extra buffer for the few-large-item shape; do not
change the existing complete-before-write budget admission.
This replaces MA4886's standalone patch if selected; do not stack stamps.

Both clean routed tests and synthetic sink tests should verify exact
JSON, Content-Length, write-count bounds, mixed/large controls, short
writes, native retained/missing, 413 split/accepted, and late-close
behavior. Do not start native qualification until MA4890 is interpreted.
