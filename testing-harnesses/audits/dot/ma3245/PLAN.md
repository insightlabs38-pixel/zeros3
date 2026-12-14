# MA3245: Physical packed-expiry reclaim with live mixed-pack survivors

Extend the loose-only proof to genuinely sealed packs after compacting
existing valid multipart and ordinary-object refs. Exercise a mixed
single-pack shape and a smaller-target multi-pack shape. Run bounded
J2 expiry and live repack; verify all old IDs are gone while exact
younger part and shared ordinary object bytes survive owner reopen.
Measure allocated bytes in local pack files after retirement, compare
with bytes rewritten and packs retired, and report logical/physical
units separately. Do not treat expiry itself as reclaiming packs.
