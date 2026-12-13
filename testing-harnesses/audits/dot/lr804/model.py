#!/usr/bin/env python3
"""Renewal model for one unpublished unit. Not a replacement for native tests."""
from __future__ import annotations

import csv
import math
import random
import sys
from statistics import mean


def expected(parts, rate, cost):
    """Each successful interval is durable, each interruption loses that interval."""
    return sum(math.expm1(rate * (t + cost)) / rate if rate else t + cost
               for t in parts)


def simulate(parts, rate, cost, count=30000):
    rng = random.Random(804)
    def trial():
        elapsed = 0.0
        for t in parts:
            end = t + cost
            while (spent := rng.expovariate(rate)) < end:
                elapsed += spent
            elapsed += end
        return elapsed
    return mean(trial() for _ in range(count))


def main():
    # Internal consistency controls: no failures; exact homogeneous split;
    # overhead can reverse the preference; independent Monte Carlo.
    assert expected([6, 4], 0, 0) == 10
    assert expected([10], 0, 0) < expected([5, 5], 0, 0.02)
    for p in ([1.0], [0.25] * 4, [0.18, 0.61, 0.21]):
        analytical = expected(p, 0.5, 0.02)
        empirical = simulate(p, 0.5, 0.02)
        assert abs(empirical / analytical - 1) < 0.015, (p, empirical, analytical)
    w = csv.writer(sys.stdout, lineterminator="\n")
    w.writerow(("failures_per_uninterrupted_unit", "overhead_per_boundary",
                "intervals", "expected_time_ratio_vs_unit_restart"))
    for rate in (0, 0.01, 0.05, 0.25, 1.0):
        baseline = expected([1], rate, 0)
        for overhead in (0.001, 0.005, 0.02):
            for n in (2, 4, 8):
                w.writerow((rate, overhead, n,
                            f"{expected([1/n]*n, rate, overhead)/baseline:.6f}"))


if __name__ == "__main__":
    main()
