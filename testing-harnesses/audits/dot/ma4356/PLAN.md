# MA4356: clean lexical prefix factor for directory sync discovery
Carry only MA4342's matched normalized prefix shortcut; preserve
the original Rel fallback even on directories. Keep OS WalkDir,
ordering, names, symlink/FIFO exclusions and error reporting.
Compare exact stock discovery for real root variants and existing
signed directory-sync behavior. One clean owner stamp, race, both
Linux builds and exact inverse. No end-to-end throughput claim.
