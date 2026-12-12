import urllib.request
import e2e

def successes():
    with urllib.request.urlopen(e2e.BASE+"/metrics",timeout=5) as r:
        return int(dict(line.split() for line in r.read().decode().splitlines())["voltmesh_dispatch_rpc_success_total"])

def main():
    e2e.TOKEN=e2e.login("admin")
    e2e.wait(lambda:e2e.metric("connected_stations")>=20,120)
    station=e2e.api("stations")[0]["id"]
    before=successes()
    def command():
        if successes()>before:
            return True
        e2e.command(station,1,"ClearChargingProfile")
        return successes()>before
    e2e.wait(command,30)
    print("PASS: command acknowledged and mTLS RPC successful")

if __name__=="__main__":
    main()
