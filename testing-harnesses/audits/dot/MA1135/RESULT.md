# MA1135: sparse virtual-offset tables on signed packed-store replay

**PROMISING for retained offset storage.** Three real manifest-backed scratch objects used deterministic irregular 48-, 128-, and 640-reference descriptors. Reclaim/repack/reopen left one native pack. Focused and race each ran 2,160 timed signed reads, mixing 4 and 16 KiB with equal starts and lengths in the duplicate controls, plus warm controls and deep Verify. Every range matched the source bytes, and no read fell back.

Stride 32 retained **392, 32, and 160 bytes** of cached offset arrays, versus **392, 1,032, and 5,128** dense. The 48-ref root stayed dense. That is 584 versus 6,552 array bytes combined, not a 91% reduction in all root metadata, disk bytes, or RSS. Charge policy is deliberately stock.

Per-request allocated bytes were essentially unchanged. Ordinary stride-32 CPU ratios vs paired dense were 0.864, 0.881 and 0.946, but race CPU varied substantially and both modes share the new iteration scaffold. No broad throughput claim. Keep stride 32 and the tested large-root gate in the standalone MA1136 candidate; treat any change to how sparse geometry is charged as separate work from the current proof.
