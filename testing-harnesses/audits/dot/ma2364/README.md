# MA2364: refresh retained-metadata hints during normal placement

Candidate: only a complete, verified placement mark reconciles the negative offload hints with already-computed exact usage. Retain IDs if any tier still supplies their live metadata, matching the existing ID-keyed behavior. An incomplete mark leaves hints alone. The offload action still performs the complete normal scan, checks role/lease, verifies the uploaded object, and publishes by the same durability path. Test both scheduler decisions on the MA2361 retained-data fixture, including the live metadata and incomplete mark controls and a subsequent idle pass. Pending native qualification.

## Result

The stock scheduler still did not attempt offload after ordinary retirement; the candidate automatically found and offloaded exactly one pack. In both arms the live metadata and incomplete-mark checks left the pack local, fresh verification restored shared data, and no extra offload occurred in the subsequent idle step. Physical size for this fixture was 53,248 bytes before and 8,192 bytes after. The prototype maps old IDs to a new hint map. MA2367 stages an allocation-free reconciliation under the same existing maintenance mutex and an additional snapshot-root control.
