#!/usr/bin/env python3
"""DF54 per-object whole-GET latency probe on an existing store (served by BINARY). usage: readprobe.py BINARY STORE REPS"""
import sys, time, subprocess, socket, signal, statistics, json
import boto3
from botocore.config import Config
P, K, S = 19828, "DF28ACCESSKEY0000000", "df28secretkey0000000000000000000000000000"
b, store, reps = sys.argv[1], sys.argv[2], int(sys.argv[3])
p = subprocess.Popen([b, "serve", "-addr", f"127.0.0.1:{P}", "-store", store, "-access-key", K, "-secret-key", S], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
for _ in range(300):
    try: socket.create_connection(("127.0.0.1", P), .1).close(); break
    except OSError: time.sleep(.1)
s3 = boto3.client("s3", endpoint_url=f"http://127.0.0.1:{P}", aws_access_key_id=K, aws_secret_access_key=S, region_name="us-east-1", config=Config(s3={"addressing_style": "path"}))
keys = [o["Key"] for pg in s3.get_paginator("list_objects_v2").paginate(Bucket="df28") for o in pg.get("Contents", [])]
lat = {k: [] for k in keys}; size = {}
for r in range(reps):
    for k in keys:
        a = time.perf_counter(); d = s3.get_object(Bucket="df28", Key=k)["Body"].read(); lat[k].append(time.perf_counter() - a); size[k] = len(d)
p.send_signal(signal.SIGTERM); p.wait()
for k in sorted(keys, key=lambda k: -statistics.median(lat[k]))[:int(sys.argv[4]) if len(sys.argv) > 4 else 25]:
    print(json.dumps({"key": k, "size": size[k], "first_ms": round(lat[k][0]*1e3, 2), "med_ms": round(statistics.median(lat[k])*1e3, 2), "mbps": round(size[k]/statistics.median(lat[k])/1e6, 1)}))
