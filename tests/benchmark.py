"""Closed-loop HTTP benchmark for an isolated VoltMesh deployment; no mutations after login."""
import argparse
import concurrent.futures
import datetime
import json
import math
import os
import statistics
import time
import urllib.request
import urllib.error
from pathlib import Path
import e2e

def percentile(values, quantile):
    if not values:
        return None
    return round(sorted(values)[max(0,math.ceil(len(values)*quantile)-1)],3)

def worker(token, deadline, routes, index):
    results=[]
    i=index
    while time.monotonic()<deadline:
        path=routes[i%len(routes)]
        i+=1
        started=time.perf_counter()
        status=0
        try:
            request=urllib.request.Request(e2e.BASE+"/api/v1/"+path,
                headers={"Authorization":"Bearer "+token,"Accept":"application/json"})
            with urllib.request.urlopen(request,timeout=10) as response:
                status=response.status
                response.read()
        except urllib.error.HTTPError as err:
            status=err.code
        except (OSError,TimeoutError):
            pass
        results.append((path,status,(time.perf_counter()-started)*1000))
    return results

def summarize(results,elapsed):
    successful=[r[2] for r in results if 200<=r[1]<300]
    errors=len(results)-len(successful)
    return {"requests":len(results),"successful":len(successful),"errors":errors,
            "errorRate":round(errors/max(len(results),1),6),
            "requestsPerSecond":round(len(results)/max(elapsed,0.001),3),
            "successfulPerSecond":round(len(successful)/max(elapsed,0.001),3),
            "latencyMs":{"p50":percentile(successful,.5),"p95":percentile(successful,.95),
                         "p99":percentile(successful,.99),"mean":round(statistics.mean(successful),3) if successful else None,
                         "max":round(max(successful),3) if successful else None}}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--seconds",type=int,default=20)
    p.add_argument("--concurrency",type=int,default=8)
    p.add_argument("--station-page-size",type=int,default=0)
    p.add_argument("--output",default="benchmark-results/api.json")
    p.add_argument("--max-error-rate",type=float,default=.01)
    p.add_argument("--max-p95-ms",type=float,default=None)
    args=p.parse_args()
    if not 1<=args.seconds<=300 or not 1<=args.concurrency<=64:
        p.error("seconds must be 1–300; concurrency must be 1–64")
    token=e2e.login("admin")
    if not 0<=args.station_page_size<=500:p.error("station page size must be 0–500")
    stations="stations"+("?limit="+str(args.station_page_size) if args.station_page_size else "")
    routes=["sites",stations,"sessions","analytics"]
    # Warm up once per route outside the measured window.
    for route in routes:
        e2e.api(route,token=token)
    started=time.monotonic()
    deadline=started+args.seconds
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.concurrency) as pool:
        futures=[pool.submit(worker,token,deadline,routes,i) for i in range(args.concurrency)]
        results=[r for future in futures for r in future.result()]
    elapsed=time.monotonic()-started
    report={"timestamp":datetime.datetime.now(datetime.timezone.utc).isoformat(),
            "commit":os.getenv("GITHUB_SHA","local"),"method":"closed-loop; latency of successful reads",
            "baseURL":e2e.BASE,"concurrency":args.concurrency,"durationSeconds":round(elapsed,3),
            "overall":summarize(results,elapsed),
            "endpoints":{route:summarize([r for r in results if r[0]==route],elapsed) for route in routes}}
    output=Path(args.output);output.parent.mkdir(parents=True,exist_ok=True)
    output.write_text(json.dumps(report,indent=2)+"\n")
    print(json.dumps(report,indent=2),flush=True)
    m=report["overall"]
    if not m["successful"] or m["errorRate"]>args.max_error_rate:
        raise SystemExit("benchmark error budget exceeded")
    if args.max_p95_ms is not None and m["latencyMs"]["p95"]>args.max_p95_ms:
        raise SystemExit("benchmark p95 threshold exceeded")

if __name__=="__main__":
    main()
