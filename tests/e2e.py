"""Run against an isolated ChargeGrid demo only. Mutates devices and creates bookings."""

import concurrent.futures as cf, json, os, time, urllib.request as req, urllib.error as error, uuid, datetime

BASE = os.getenv("BASE_URL", "http://127.0.0.1:8080")
TOKEN = ""


def call(path, body=None, method=None, key=None, token=None):
    headers = {
        "Content-Type": "application/json",
        "Authorization": "Bearer " + (TOKEN if token is None else token),
        "Idempotency-Key": key or str(uuid.uuid4()),
    }
    r = req.Request(
        BASE + "/api/v1/" + path,
        data=json.dumps(body).encode() if body is not None else None,
        method=method,
        headers=headers,
    )
    try:
        with req.urlopen(r, timeout=45) as response:
            return response.status, json.load(response)
    except error.HTTPError as err:
        return err.code, err.read().decode()


def api(*a, **kw):
    status, result = call(*a, **kw)
    assert 200 <= status < 300, (a, status, result)
    return result


def wait(test, timeout=25):
    limit = time.monotonic() + timeout
    while time.monotonic() < limit:
        v = test()
        if v:
            return v
        time.sleep(0.4)
    raise AssertionError("Timeout waiting for " + repr(test))


def login(name):
    return api(
        "auth/login",
        {
            "email": name + "@chargegrid.local",
            "password": os.environ.get("DEMO_PASSWORD", "ChargeGrid-Demo!"),
        },
    )["token"]


def sim(a, station="", percent=0):
    return api("simulation", {"action": a, "station": station, "percent": percent})[
        "queued"
    ]


def metric(name):
    with req.urlopen(BASE + "/metrics") as res:
        return int(
            dict(x.split() for x in res.read().decode().splitlines())[
                "chargegrid_" + name
            ]
        )


def command(st, n, action):
    c = api("stations/" + st + "/commands", {"action": action, "evse": n})
    wait(lambda: api("commands/" + c["id"])["status"] == "Accepted")


def unit(st, n):
    return api("stations/" + st)["units"][n - 1]


def main():
    global TOKEN
    TOKEN = login("admin")
    count = int(os.environ.get("STATIONS", 100))
    wait(lambda: metric("connected_stations") >= count, 60)
    devices = api("stations")
    print("WS online", metric("connected_stations"))
    assert call("stations/CS-BDG-002", token=login("manager"))[0] == 404
    assert (
        call(
            "stations/CS-JKT-001/commands",
            {"action": "Reset", "evse": 1},
            token=login("finance"),
        )[0]
        == 403
    )
    assert call("stations", token="wrong")[0] == 401
    print("Role, site and authentication checks passed")
    st, n = next(
        (d["id"], u["evse"])
        for d in devices
        for u in d["units"]
        if u["status"] == "Available"
    )
    start = datetime.datetime.now(datetime.timezone.utc) + datetime.timedelta(days=2)
    body = {"station": st, "evse": n, "starts": start.isoformat(), "minutes": 5}
    requests = int(os.getenv("CONCURRENCY", "1000"))

    def reserve(i):
        key = str(uuid.uuid4())
        before = time.monotonic()
        res = call("reservations", body, key=key)
        return res[0], res[1], key, time.monotonic() - before

    before = time.monotonic()
    with cf.ThreadPoolExecutor(24) as pool:
        out = list(pool.map(reserve, range(requests)))
    duration = time.monotonic() - before
    wins = [x for x in out if x[0] == 202]
    print(
        "Reservation attempts",
        requests,
        "accepted",
        len(wins),
        "conflicts",
        sum(x[0] == 409 for x in out),
        "duration",
        round(duration, 2),
        "s, p95",
        round(sorted(x[3] for x in out)[int(requests * 0.95)] * 1000, 1),
        "ms",
    )
    assert len(wins) == 1 and all(x[0] in (202, 409) for x in out)
    rid = wins[0][1]["id"]
    assert api("reservations", body, key=wins[0][2])["id"] == rid
    assert api("reservations/" + str(rid), method="DELETE")["status"] == "Cancelled"
    r = api("reservations", {"station": st, "evse": n, "minutes": 10})
    wait(
        lambda: any(
            v["id"] == r["id"] and v["status"] == "Confirmed"
            for v in api("reservations")
        )
    )
    api("reservations/" + str(r["id"]), method="DELETE")
    wait(lambda: unit(st, n)["status"] == "Available")
    command(st, n, "RequestStartTransaction")
    tx = wait(lambda: unit(st, n)["session"])
    wait(lambda: api("sessions/" + tx)["energy_wh"] > 0)
    print("Started", tx, "on", st, n)
    prior = api("sessions/" + tx)["last_seq"]
    before = metric("duplicate_events_total")
    sim("duplicate", st)
    wait(lambda: metric("duplicate_events_total") > before)
    sim("delay", st)
    wait(lambda: api("sessions/" + tx)["status"] == "Charging")
    lost = sim("disconnect", percent=30)
    wait(lambda: metric("connected_stations") <= count - lost)
    assert not api("stations/" + st)["online"]
    time.sleep(float(os.getenv("OFFLINE_SECONDS", 7)))
    assert api("sessions/" + tx)["ended"] is None
    sim("reconnect", percent=30)
    wait(lambda: metric("connected_stations") >= count, 60)
    wait(lambda: api("sessions/" + tx)["last_seq"] > prior)
    wait(
        lambda: any(
            x["payload"].get("offline")
            and x["payload"]["transactionInfo"]["transactionId"] == tx
            and x["payload"]["eventType"] == "Updated"
            for x in api("stations/" + st + "/telemetry")
        )
    )
    print("Disconnected and reconnected", lost, "stations, offline telemetry replayed")
    command(st, n, "RequestStopTransaction")
    sess = wait(
        lambda: (s if (s := api("sessions/" + tx))["cost"] is not None else None)
    )
    assert sess["cost"] == (sess["energy_wh"] * sess["tariff"] + 500) // 1000
    sim("duplicate", st)
    time.sleep(1)
    assert len([b for b in api("billing") if b["id"] == tx]) == 1
    print("Final bills for test transaction: 1, cost:", sess["cost"], "IDR")
    site = api("stations/" + st)["site"]
    cap = api("sites/" + site + "/power")["capacity_w"]
    sim("reject-profile", st)
    time.sleep(0.3)
    plan = api("sites/" + site + "/charging-plan", {"capacityW": 100000})
    assert sum(plan["watts"]) <= 100000
    wait(
        lambda: any(
            c["id"] in plan["commands"] and c["status"] == "Rejected"
            for c in api("commands?station=" + st)
        )
    )
    api("sites/" + site + "/charging-plan", {"capacityW": cap})
    print("Profile cap and device rejection verified")
    print("PASS")


if __name__ == "__main__":
    main()
