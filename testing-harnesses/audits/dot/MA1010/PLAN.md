# MA1010: qualify bounded 2/3-occupancy exact executable replay metadata

Optional internal-memory patch combining the already qualified MA994 single-map cleanup with only the 2/3 exact flat lookup from MA1006. Key and address values remain exact, every row is validated, and unsuccessful construction falls back to the same stock validation and map. The 96-probe bound applies to build and reads. Leave cache cost, budget, placement, root ids and stored bytes unchanged. Retain the ordinary map for small tables, wide address spans, excessive probes or incompatible rows.

Use four independently built stock tools spanning ELF/PE, exact full roster comparison and native whole/signed reads against original bytes, zero-key and wide-span controls, producer/descriptor and legacy replay-edge race checks, zero-fuzz patch replay and both Linux targets. Requalification only; no default adoption or latency claim.
