# MA1570: existing native block widths, codecs and narrow-byte cost

Test native restart block logs 13–17 at DF71/72, with the real
codec selection retained (independent DEFLATE can win; raw is
unchanged). Corpus: eight actual curl/nginx CDC records from
decoded release tar streams, two Go ELF .text slices, two
compressed archive controls. Preset packs are not modeled yet.
Every selected representation round-tripped exactly, all 60 cells.

- At 16 KiB blocks all eight source-text records switch from
  native to independent DEFLATE, with 4.8–11.1% larger selected
  output. 32 KiB still switches six of eight. Picking smaller
  native frames cannot buy narrow reads if native loses selection.
- At 32 vs 64 KiB, both ELF slices remain native and charge
  3.1–3.8% more stored bytes. Their modeled selected block payload
  for 4 KiB reads drops 45–46%; excludes table charge, cache-page
  rounding, HTTP overhead and decode CPU.
- At 128 vs 64 KiB, four larger native records gain 1.5–6.4%
  storage but the selected 4 KiB payload grows 60–86%.
- The compressed Git and FFmpeg archive controls remain raw at
  all widths. Do not interpret zeros in native-only columns as
  zero fetch or zero decode work.

No default selection. Next check actual cold packs, paid dictionary
copies, allocated files, and signed sparse/wide/whole remote reads.
