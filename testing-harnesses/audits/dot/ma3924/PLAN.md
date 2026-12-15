# MA3924: retry MA3918 after test-only toggle name repair
The experimental source expects ma3918Mode while the test-preparation
step retained the donor's ma3908Mode declaration. Rename the generated
test state only; the runtime candidate, 1x/8x/32x scale,
disk-block receipt and all exact gates remain. No receipt was lost.
