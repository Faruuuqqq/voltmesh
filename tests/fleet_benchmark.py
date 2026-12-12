"""Observe a disposable distributed Compose fleet with Kafka enabled.

Samples actual process resource use, broker group lag and PostgreSQL counters.
No synthetic benchmark numbers and no changes to device state.
"""
import argparse
import json
import os
import platform
import subprocess
import time
import urllib.request
from pathlib import Path
import e2e

COMPOSE=["docker","compose","-f","compose.yaml","-f","compose.distributed.yaml"]

def run(args,timeout=30):
    return subprocess.check_output(args,text=True,timeout=timeout,stderr=subprocess.DEVNULL).strip()

def sql(query):
    return run(COMPOSE+["exec","-T","db","psql","-U","cg","-d","chargegrid","-At","-c",query])

def metrics():
    with urllib.request.urlopen(e2e.BASE+"/metrics",timeout=15) as res:
        return {k:float(v) for k,v in (line.split() for line in res.read().decode().splitlines() if line and not line.startswith("#"))}

def kafka_lag():
    try:
        raw=run(COMPOSE+["exec","-T","kafka","/opt/kafka/bin/kafka-consumer-groups.sh","--bootstrap-server","localhost:9092","--describe","--group","cg-projection-v1"],20)
        rows=[l.split() for l in raw.splitlines() if l.startswith("cg-projection-v1 ")]
        if not rows or any(len(row)<6 or not row[5].isdigit() for row in rows):
            return None
        return sum(int(row[5]) for row in rows)
    except (subprocess.SubprocessError,ValueError):
        return None

def sample():
    m=metrics()
    counters=json.loads(sql("""SELECT json_build_object(
      'online', (SELECT count(*) FROM stations WHERE online AND lease_until>now()),
      'outboxPending', (SELECT count(*) FROM outbox WHERE published IS NULL),
      'projected', (SELECT coalesce(sum(total),0) FROM topic_counts),
      'transactionEvents', (SELECT count(*) FROM transaction_events),
      'databaseBytes', pg_database_size(current_database()),
      'commits', xact_commit, 'rollbacks', xact_rollback,
      'blocksRead', blks_read, 'blocksHit', blks_hit,
      'activeConnections', numbackends)
      FROM pg_stat_database WHERE datname=current_database()"""))
    ids=run(COMPOSE+["ps","-q"]).splitlines()
    stats=run(["docker","stats","--no-stream","--format","{{json .}}",*ids],30)
    counters.update({"time":time.time(),"apiMetrics":m,"resources":[json.loads(line) for line in stats.splitlines()],"consumerGroupLag":kafka_lag()})
    return counters

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--stations",type=int,required=True)
    parser.add_argument("--seconds",type=int,default=60)
    parser.add_argument("--output",required=True)
    parser.add_argument("--sample-interval",type=int,default=5)
    args=parser.parse_args()
    if args.seconds<1 or args.sample_interval<1: parser.error("positive duration and interval required")
    e2e.wait(lambda:e2e.metric("connected_stations")>=args.stations,240)
    e2e.wait(lambda:e2e.metric("projected_events_total")>0,120)
    start=time.monotonic()
    samples=[]
    while not samples or time.monotonic()-start<args.seconds:
        samples.append(sample())
        time.sleep(min(args.sample_interval,max(0,args.seconds-(time.monotonic()-start))))
    first,last=samples[0],samples[-1]
    duration=max(last["time"]-first["time"],.001)
    report={"commit":os.getenv("GITHUB_SHA","local"),"stationCount":args.stations,
            "meterSeconds":int(os.getenv("METER_SECONDS","5")),"cpuCount":os.cpu_count(),
            "platform":platform.platform(),"measurementSeconds":round(duration,3),
            "minimumOnline":min(s["online"] for s in samples),
            "transactionEventsPerSecond":round((last["transactionEvents"]-first["transactionEvents"])/duration,3),
            "projectedEventsPerSecond":round((last["projected"]-first["projected"])/duration,3),
            "peakOutboxPending":max(s["outboxPending"] for s in samples),
            "samples":samples}
    path=Path(args.output);path.parent.mkdir(parents=True,exist_ok=True)
    path.write_text(json.dumps(report,indent=2)+"\n")
    print(json.dumps({k:v for k,v in report.items() if k!="samples"}),flush=True)
    assert len(samples)>=2,"Need two samples"
    assert report["minimumOnline"]==args.stations,"Fleet lost connectivity"
    assert report["projectedEventsPerSecond"]>0,"No projection progress"

if __name__=="__main__":
    main()
