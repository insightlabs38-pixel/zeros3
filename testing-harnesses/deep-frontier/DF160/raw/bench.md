| job | zeros3 | zeros3-again | zeros3-api | qemu-raw | qemu-qcow2 |
|---|---|---|---|---|---|
| randread4k-1 | 15839/s, 54/148, cpu 57 | 15440/s, 55/163, cpu 59 | 2857/s, 322/643, cpu 495 | 12848/s, 59/220, cpu 59 | 12329/s, 58/257, cpu 58 |
| randread4k-16 | 79343/s, 169/676, cpu 30 | 85241/s, 155/635, cpu 28 | 15706/s, 856/3359, cpu 182 | 41918/s, 362/733, cpu 32 | 40978/s, 362/725, cpu 32 |
| randwrite4k-1 | 14668/s, 54/179, cpu 84 | 14421/s, 54/179, cpu 87 | 2530/s, 354/807, cpu 575 | 12437/s, 60/157, cpu 66 | 9087/s, 83/350, cpu 84 |
| randwrite4k-16 | 39966/s, 121/1036, cpu 49 | 43404/s, 123/1028, cpu 47 | 13798/s, 905/4620, cpu 208 | 41916/s, 354/684, cpu 36 | 35447/s, 371/1417, cpu 62 |
| syncwrite4k-1 | 2516/s, 66/383, sync 173/1368, cpu 230 | 2692/s, 68/375, sync 175/1237, cpu 238 | 852/s, 461/840, sync 602/2343, cpu 1496 | 2015/s, 88/408, sync 268/1188, cpu 208 | 1536/s, 132/473, sync 362/1303, cpu 253 |
| seqread1m-4 | 1307 MB/s, 2802/6849, cpu 2103 | 1311 MB/s, 2834/6914, cpu 2089 | 739 MB/s, 5145/12780, cpu 3867 | 1782 MB/s, 2179/4555, cpu 958 | 1722 MB/s, 2245/4817, cpu 974 |
| seqwrite1m-4 | 242 MB/s, 987/329253, cpu 6694 | 261 MB/s, 987/308281, cpu 6339 | 235 MB/s, 4080/250610, cpu 9829 | 1816 MB/s, 1892/3752, cpu 695 | 1875 MB/s, 1876/3490, cpu 677 |
| randread4k-4x4 | 76818/s, 144/1483, cpu 30 | 80661/s, 138/1253, cpu 29 | 14679/s, 872/3719, cpu 188 | 35802/s, 436/766, cpu 36 | 34398/s, 453/872, cpu 37 |
throughput, p50/p99 us, server CPU us per request; peak MB of the serving processes: {'zeros3': 443, 'zeros3-again': 443, 'zeros3-api': 483, 'qemu-raw': 12, 'qemu-qcow2': 12}
