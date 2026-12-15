# MA4000: clean detach of oversized managed spool index after spill
Retain only MA3986's trim after the memory-first index has been
materialized as the first successful disk run. Do not change the
nominal memory gate, sort choices, run format or durability.
An index-heavy native spill and independent stable ordering oracle,
managed component spill and full managed lifecycle, producer stamp,
normal/race, both Linux and exact forward/inverse on DF110/111.
Does not include capacity-comparison experiment or performance
claims outside the measured index retention.
