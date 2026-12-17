# MA4554: compact verified index without changing the wire
Qualify a stand-alone wire-backed parser. Uniform payload lengths are
directly addressable; mixed payload lengths use one native integer per
entry. Account for owned auxiliary capacity. Prove exact entry payloads
from genuine uniform and mixed packs, absence/fallback, cache admission
under pressure and existing signed read replay. Candidate stands apart
from MA4546 because the mechanisms and tradeoffs differ.
