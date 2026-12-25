# 480: native relative reference pointer-table reuse (accepted independent improvement)

Unit480 accepted: independent native reuse of temporary relative reference pointer tables, clearing page references before recycling, same exact native representation and proof. New actual ELF15.1.0 and DEX calendar23 512-object archived histories with 16KiB objects. Five paired stock/native reps of four scans; actual records 1018/1016 respectively, exact stock/native logical maps. Median allocation ELF31,086,000→4,367,048 B (-85.95%), DEX31,092,152→4,377,448 B (-85.92%); mallocs37510/37506→33409, GC2→0; wall15.495→10.941ms and16.259→7.697ms. Idle heap +109/+107KB. Actual eight concurrent local readers ×64 mixed valid whole and range reads, full/deep and reopened owner records exact. Native normal, DF45 identity, focused race pass; race allocation timings not representative of production. Final generated engine c00c6891d713298edf5e66cf7304eb0d12c35de2, final zero-fuzz patch replay PASS. No new storage representation or universal read-speed claim. Supersedes 477 reference; 127 independently qualified/81 remotely published.

Apply native.patch independently to exact DF151 owner engine 41fabe8c60e7769a411d3dde0321347790e42840. Provisional archive [private Library locator omitted] preserved.

Publication note: private Library identifiers omitted; original remains separately preserved.
