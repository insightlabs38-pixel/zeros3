# MA3676: confirm a singleton LZRC prefetch reads data it cannot use

DF103 trimmed the scan to eligible frame ordinals, but DF106/107
still loads the first missing LZRC payload before determining
whether it has at least two jobs. Record up to eight candidate
ordinals first and skip speculative I/O when fewer than two
qualify. Then keep the same ordered checked reads, parallel
jobs, replay and error handling. Price cached, single and
multi-frame paths on actual verified envelope pieces with
exact outputs. Frame and authority layouts remain unchanged.
