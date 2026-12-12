"""Driver can only start a session on their own confirmed reservation."""

import e2e as t

t.TOKEN = t.login("driver")
st, n = next(
    (d["id"], u["evse"])
    for d in t.api("stations")
    for u in d["units"]
    if u["status"] == "Available"
)
rid = t.api("reservations", dict(station=st, evse=n, minutes=10))["id"]
t.wait(
    lambda: any(
        r["status"] == "Confirmed" and r["id"] == rid for r in t.api("reservations")
    )
)
print("Reservation", st, n, rid)
t.api(
    "stations/" + st + "/commands",
    dict(evse=n, action="RequestStartTransaction", reservation=rid),
)
tx = t.wait(
    lambda: next(
        (r for r in t.api("sessions?live=1") if r["station"] == st and r["evse"] == n),
        None,
    )
)
print(tx)
assert tx["driver"] == "driver@chargegrid.local"
t.api("stations/" + st + "/commands", dict(evse=n, action="RequestStopTransaction"))
t.wait(lambda: t.api("sessions/" + tx["id"])["status"] == "Ended")
print("PASS")
