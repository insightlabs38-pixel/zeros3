# MA4120: test fragmented match criteria on held-out ELF bytes

Literal share failed in MA4094: the genuinely changing
checkpoint slices formed one giant literal, and the one useful
relocation case had a small literal fraction and many operations.
Before choosing any guard, compare never/always deferring the
frame program against two predeclared match-program thresholds
(8,192 and 32,768 operations per MiB) on actual `.text` and
`.rodata` from two adjacent x86-64 releases of
[ripgrep](https://github.com/BurntSushi/ripgrep/releases/tag/14.1.1)
and [jq](https://github.com/jqlang/jq/releases/tag/jq-1.8.0).

Verify official SHA-256 manifests, keep the releases inert, and
cap measured sections at 4 MiB. Preserve references, copy layout,
encoded wire and exact decoder bytes in normal/race. No install or
execution of the release artifacts. No general gate if the paired
real corpus does not improve; leave the qualified MA4092 sizing
patch separate.
