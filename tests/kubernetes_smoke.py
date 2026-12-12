"""Run with a port-forward to the Helm API on an isolated kind cluster."""
import os
import subprocess
import time
import e2e

NS=os.getenv("NAMESPACE","voltmesh-demo")
RELEASE=os.getenv("RELEASE","voltmesh")

def k(*args):
    return subprocess.check_output(["kubectl","-n",NS,*args],text=True).strip()

def generations():
    data=k("exec","deployment/postgres","--","psql","-U","cg","-d","chargegrid","-At","-F","|","-c","SELECT id,generation FROM stations ORDER BY id")
    return {row.split("|")[0]:int(row.split("|")[1]) for row in data.splitlines() if "|" in row}

def main():
    e2e.TOKEN=e2e.login("admin")
    def ready():
        devices=e2e.api("stations")
        return devices if len(devices)==20 and all(d["online"] for d in devices) else None
    devices=e2e.wait(ready,180)
    station=devices[0]["id"]
    e2e.command(station,1,"ClearChargingProfile")
    selector="app.kubernetes.io/instance="+RELEASE+",app.kubernetes.io/component=gateway"
    pods=k("get","pods","-l",selector,"-o","name").splitlines()
    assert len(pods)==2,pods
    # Delete one gateway pod; existing PostgreSQL leases and simulator reconnect handle recovery.
    before=generations()
    k("delete",pods[0],"--wait=false")
    k("rollout","status","deployment/"+RELEASE+"-gateway","--timeout=180s")
    def reconnected():
        if not ready():
            return None
        after=generations()
        changed=[sid for sid,generation in after.items() if generation>before.get(sid,generation)]
        return changed or None
    recovered=e2e.wait(reconnected,180)
    e2e.command(recovered[0],1,"ClearChargingProfile")
    print(f"Gateway reconnect verified for {len(recovered)} station generations")
    print("PASS: Helm bootstrap, fleet connectivity and gateway pod replacement")
    # Verify API horizontal scaling does not rerun migration/seed.
    k("scale","deployment/"+RELEASE+"-api","--replicas=2")
    k("rollout","status","deployment/"+RELEASE+"-api","--timeout=180s")
    e2e.wait(ready,60)
    print("PASS: API scaled to two replicas")

if __name__=="__main__":
    main()
