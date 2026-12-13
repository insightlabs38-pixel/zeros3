# MA2658: seal the compatible native metadata fast paths together

Apply after the MA2634 compatible DF88 guard bundle.
Combine negotiated destination projection, bounded fitting-
prefix advice for oversized describes, directory-only
fallback reporting, and conservative local commit-size
preflight on valid descriptors. The actual sender and
receiver byte limits remain in force.

Do not include the optional strict CLI flag, fallback spool,
conservative lost-reply policy, shared-source roster wire
format or source/commit roster experiments. This bundle
keeps existing durability, persisted formats and write
semantics. Regenerate producer stamps and certify signed
routing, restore behavior, exact metadata, real cap
pressure, race and both Linux architectures.

Sixteen focused and eight race tests passed, including
actual 16 MiB cap pressure, native checksum/restore
checks and the legacy fallback control. Both static
CGO-free Linux amd64 and arm64 builds passed. Source
stamp regeneration changed neither producer closure
checksums nor ordinary selected fixtures, and the
patch reapplied at zero fuzz with exact engine bytes.

The compatible chain at stock DF88 is MA2615, MA2622,
MA2634, then this additive patch. This is targeted
validation, not a claim that the full repository suite ran.
