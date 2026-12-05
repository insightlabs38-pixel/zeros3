# ZeroS3 Dot research state

- MA58 ACTIVE, owner 0f4895057336cb1d3a49be9c777291cc, lease through 2026-12-05T12:45:20Z.
- Selected five-pair rerun completed; bounded exact candidate ranking stays materially faster, full native builder timing is variable. Separate writer fix: standard io.Copy observed a false short write on stock even though all bytes and piece boundaries were correct; isolated fix and standalone build pass.
- Next: finish alias-heavy native builder cohort and selected/composed optimizer, indexed regressions, CAS envelope and race qualification.
