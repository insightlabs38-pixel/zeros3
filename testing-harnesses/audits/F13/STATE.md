# F13 state

- Audit: F13 Competitive positioning and unexplored storage architectures
- State: active (checkpoint)
- Run token: c53d82a2a4b512d1db3e87375e4ae1a2
- Claimed: 2026-12-03T08:07:40Z (commit 0b828ff)
- Lease-until: 2026-12-03T09:09:27Z
- Audit branch base: 6e24966 (DF26 close: DF26_EFFECTIVE), branch created by an earlier session
- Primary source pin: e8e86c5 (DF27 close; zeros3.go identical to DF27 qualified fcc250c)
- Development state at claim: research/next 0a1e815 (DF28 active, claimed 08:02 UTC; ledger only, no engine change vs e8e86c5). DF28 is plan-cache economics, not a comparative benchmark; it has no comparative claims to audit yet.
- Launch context: launched alone by the owner's coordinator (F7-F12 closed on this branch). Coordinator assignment: F13 only, no successor claim.

## Decisions (owner away; recorded here)
- No subagents (campaign rule; an attempt to start a web-fetch helper was refused by the runtime, so external facts come from pinned source archives fetched with go mod download / npm / PyPI, and from the two Hugging Face doc pages that the proxy allowed).
- github.com, jsdelivr, sources.debian.org and aws.amazon.com are refused by the egress proxy (403). Prices for the request/byte economics are therefore parameters, not fetched facts.
- Pilot P1 uses the engine's own LZRC encoder and a generated verbatim copy of lzrcDecode with a hook; inputs are local authentic files plus pinned npm tarballs (integrity checked) and two synthetic controls.

## Completed work
- P1 fixed-layout run (one record per object, blocks 16 KiB-1 MiB, no dict / self pack dict): all blocks decode exactly; 16k+ prefix decodes from truncated streams match. Receipts raw/p1/.

- P1 CDC-record run (engine chunker: 717 records, mean 94 KiB; codec-6 1/16 rule per record; blocks 32-256 KiB, self pack dict): every block decodes exactly; 13,186 prefix decodes from truncated streams match. 128 KiB blocks store 1.69% less than 64 KiB; with prefix fetch a 4 KiB read costs 0.9% fewer pages and 0.25% more decode than today's 64 KiB whole-block read. Receipts raw/p1/p1_cdc.*.

## In progress / next
- A (contract matrix from pinned sources, audit of prior comparative claims), P2 economics, C roadmap, deliverables.
