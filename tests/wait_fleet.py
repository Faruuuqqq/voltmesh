"""Bounded readiness check with useful progress output for large isolated fleets."""
import argparse
import time
import e2e

p=argparse.ArgumentParser()
p.add_argument("--stations",type=int,required=True)
p.add_argument("--timeout",type=int,default=600)
args=p.parse_args()
deadline=time.monotonic()+args.timeout
last=None
while time.monotonic()<deadline:
    try:
        online=e2e.metric("connected_stations")
        if online!=last:
            print(f"Fleet readiness: {online}/{args.stations}",flush=True)
            last=online
        if online>=args.stations:
            print("Fleet ready",flush=True)
            break
    except (OSError, ValueError, KeyError) as exc:
        print(f"Metrics unavailable: {type(exc).__name__}",flush=True)
    time.sleep(3)
else:
    raise SystemExit(f"Fleet readiness timeout: last observed {last}/{args.stations}")
