"""Sample Prometheus endpoint with the Python standard library."""

import argparse, csv, time, urllib.request, sys, datetime

arg = argparse.ArgumentParser()
arg.add_argument("--duration", type=int, default=1800)
arg.add_argument("--step", type=int, default=5)
arg.add_argument("--url", default="http://127.0.0.1:8080/metrics")
opt = arg.parse_args()
start = time.monotonic()
out = csv.writer(sys.stdout)
out.writerow(
    [
        "utc",
        "online",
        "events",
        "events_per_second",
        "pending",
        "projected",
        "duplicate",
        "reconnects",
    ]
)
old = None
while time.monotonic() - start < opt.duration:
    with urllib.request.urlopen(opt.url, timeout=10) as res:
        values = {
            k: float(v)
            for k, v in (
                line.split()
                for line in res.read().decode().splitlines()
                if line.startswith("chargegrid_")
            )
        }
    t = time.monotonic()
    events = values["chargegrid_events_received_total"]
    out.writerow(
        [
            datetime.datetime.now(datetime.timezone.utc).isoformat(),
            values["chargegrid_connected_stations"],
            events,
            (
                round((events - old[1]) / (t - old[0]), 3)
                if old and events >= old[1]
                else ""
            ),
            values["chargegrid_outbox_pending"],
            values["chargegrid_projected_events_total"],
            values["chargegrid_duplicate_events_total"],
            values["chargegrid_reconnects_total"],
        ]
    )
    old = t, events
    sys.stdout.flush()
    time.sleep(opt.step)
