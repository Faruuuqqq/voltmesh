"""Exercise the gRPC fast path and durable queue fallback on an isolated demo."""
import json
import os
import urllib.request
import e2e

TOXI = os.getenv("TOXIPROXY_URL", "http://127.0.0.1:8474")

def tox(path, body=None):
    req = urllib.request.Request(TOXI + path,
        data=json.dumps(body).encode() if body is not None else None,
        headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=5) as res:
        return json.load(res)

def configure():
    for name, port, upstream in [("gateway-a",19091,"gateway-a:9091"),
                                  ("gateway-b",19092,"gateway-b:9091")]:
        current = tox("/proxies")
        if name not in current:
            tox("/proxies", {"name":name,"listen":"0.0.0.0:"+str(port),
                "upstream":upstream,"enabled":True})

def metric(name='failures'):
    with urllib.request.urlopen(e2e.BASE+"/metrics",timeout=5) as res:
        return int(dict(line.split() for line in res.read().decode().splitlines())
                   ["voltmesh_dispatch_rpc_"+name+"_total"])

def main():
    configure()
    e2e.TOKEN = e2e.login("admin")
    n = int(os.getenv("STATIONS","20"))
    e2e.wait(lambda:e2e.metric("connected_stations") == n, 120)
    station=e2e.api("stations")[0]["id"]
    success=metric('success')
    e2e.command(station,1,"ClearChargingProfile")
    e2e.wait(lambda:metric('success')>success, 15)
    # Disable both RPC network paths without stopping either OCPP gateway.
    for name in ("gateway-a","gateway-b"):
        tox("/proxies/"+name,{"enabled":False})
    baseline=metric()
    try:
        e2e.command(station,1,"ClearChargingProfile")
        e2e.wait(lambda:metric()>baseline, 15)
        assert e2e.metric("connected_stations")==n
        print("PASS: command acknowledged while both RPC paths were unavailable")
    finally:
        for name in ("gateway-a","gateway-b"):
            tox("/proxies/"+name,{"enabled":True})
    success=metric("success")
    # gRPC reconnect backoff can delay the first post-restoration notification.
    def recovered():
        if metric("success")>success:
            return True
        e2e.command(station,1,"ClearChargingProfile")
        return metric("success")>success
    e2e.wait(recovered, 30)
    print("PASS: authenticated RPC restored and command acknowledged")

if __name__=="__main__":
    main()
