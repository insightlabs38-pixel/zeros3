# MA5042 stack-only narrowing after 797/801
Independent DF167 candidate. 797 native actual lifecycle found ready1/8/64/128 at unlink; 801 broader cap sizing removed small allocations and helped dense, but 128/9 sparse allocation 992→4864B and dense128 timing mixed. This successor removes all adaptive preallocation logic; use caller-local fixed eight slots, ordinary append for every larger ready set, unchanged sort/lease/unlink/failure semantics. Test exact stock-equivalent collector geometry (test-only copy), actual native lifecycle, real local error-prefix retry, normal/race/producer/zero-fuzz replay. Accept only if real stack traffic gain and no material sparse or wide regression; no claimed disk throughput improvement.


Exact original historical artifact sha256: 0d1058904e29f3ddb54341a647e78ef9dcd56bf78334e42d4cf7d6d66b9bcec2. Independent study or checkpoint; not a cumulative patch.
