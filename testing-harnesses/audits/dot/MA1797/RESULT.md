# MA1797: qualified bounded repack ranking

Standalone patch on DF79 commit `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Only the existing explicit source-pack cap changes ranking implementation, not eligibility, score, tie order or selected packs. The heap path requires at least 128 candidates and consumes at most 256 winners and no more than one eighth of the list. Otherwise the original stable sort remains. No new knob, storage format, default, or online maintenance logic.

MA1795/MA1796 measured the ranking helper and proved identical native reports. The clean patch's native test matched complete selection rows with stable ordering on a 192-pack fixture at four bounds plus no bound; after separate ordinary dead-pack GC it rewrote eight **partly live** packs, deferred 156, and verified exact signed ranges for all 164 remaining objects. Qualified 8 focused tests, 7 race checks, both Linux builds, exact zero-fuzz application, and regenerated source-only producer stamp.

The measured gain applies to ranking, not to pack liveness capture, physical reclamation, or total repack duration.
