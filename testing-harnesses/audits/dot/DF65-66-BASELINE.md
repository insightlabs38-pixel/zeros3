# Audit compatibility baseline after DF65/DF66 integration

Verified read-only integration commit `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`, engine Git blob `ad201b7b62de76304dc5e85d80a3d9c9cb400a08`, SHA-256 `971ed414ae91b1d2e044a32dd2d6743bf89ffcdf4236cfd2693bda29bdf1e7f7`. DF65 changed pack staging/publication; DF66 changed manifest decode/serialization. The old ZIP/SQLite audit artifacts retain their DF64 pins.

The MA973 ZIP and MA974 short SQLite **behavioral hunks** replay with zero fuzz against the integrated source after removing only their old audit producer stamps. This is only a textual compatibility check so far. [MA981](MA981/PLAN.md) is qualifying the replay, including native signed behavior and producer identity; generation uses the three root-test blobs changed from DF64 and its new pinned production source. No write to development refs. New audit experiments should pin the integrated source unless they intentionally finish an older preregistered holdout.
