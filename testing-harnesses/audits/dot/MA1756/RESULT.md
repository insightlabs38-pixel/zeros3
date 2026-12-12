# MA1756: combined DF79 authority portfolio, one producer stamp

One ready-to-review engine patch for `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1` / `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Apply the adjacent patch with `patch --fuzz=0 -p1`. This is an alternative to independently applying MA1744, MA1751 and MA1753, not a patch to apply on top of them.

The bundle keeps verified pin/delta pieces binary when an observer is absent, enumerates the same authority records without two temporary group maps, and avoids constructing a whole-store inventory for a one-body copy/restore check. It preserves ordered observation, exact record and component checks, tombstones and both formats. No threshold or cache policy changed.

Tested together: six focused checks (including producer identity), five race checks, both Linux architectures, and exact zero-fuzz application. The optional accompanying Go tests match those used for the three standalone patches. [MA1752](../MA1752/) measured the combined whole-mark behavior separately; [MA1750](../MA1750/) isolates the availability phase. Avoid adding their percentages or applying them to entire copy, restore, or GC operations. Nothing was merged into the development branch.
