"""Run with a port-forward to the Helm API on an isolated kind cluster."""
import os
import subprocess
import time
import e2e

NS=os.getenv("NAMESPACE","voltmesh-demo")
RELEASE=os.getenv("RELEASE","voltmesh")

def k(*args):
    return subprocess.check_output(["kubectl","-n",NS,*args],text=True).strip()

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
    k("delete",pods[0],"--wait=false")
    k("rollout","status","deployment/"+RELEASE+"-gateway","--timeout=180s")
    e2e.wait(ready,180)
    e2e.command(station,1,"ClearChargingProfile")
    print("PASS: Helm bootstrap, fleet connectivity and gateway pod replacement")
    # Verify API horizontal scaling does not rerun migration/seed.
    k("scale","deployment/"+RELEASE+"-api","--replicas=2")
    k("rollout","status","deployment/"+RELEASE+"-api","--timeout=180s")
    e2e.wait(ready,60)
    print("PASS: API scaled to two replicas")

if __name__=="__main__":
    main()
