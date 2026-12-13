# MA2547: screen exact-size concatenation of DF87 block members

The proof collects whole-object members into fixed-size worker blocks
then appends them in block order. Compare stock growth with one exact
reservation, and with borrowing the only nonempty block in that edge
case. The roster type is extracted from the official engine. Check exact
member/reference order, empty and sparse cases as well as many
multi-chunk roots. No proof ordering or corruption behavior change is
suggested without a native check.

Result: all 60 arms preserved exact member and reference order.
At 8,192 members, one reservation reduced joining allocation from
1.95 MB to 590 KB. At 122,880 it was 45.5 MB to 8.85 MB. Borrowing
the lone nonempty block allocated nothing; sparse multi-block cases
also improved. These are join-only controls. Verify's actual
whole-object phase and corruption behavior are tested separately.
