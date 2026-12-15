# MA3798: defer executable exception lookup until a target exists

DF109 code replay checks the exception map for every candidate
instruction slot, even if its raw operand could not decode to any
unit or section target. Price deferring that pure lookup until the
operand has a recognized canonical target. Preserve the original
exception rule, state progression, bytes produced, and all layout/
read validation.

Use actual Go ELF/PE plus the installed Go compiler, compare exact
whole code ranges and short code clips. Count attempted checks in a
separate untimed attribution lane, including covered actual raw
exceptions. Price paired time independently; no signed/protocol,
format or storage-size claim.
