"""Authenticated broker projection smoke; fixture is isolated."""
import subprocess
import e2e
C=["docker","compose","-f","compose.yaml","-f","compose.distributed.yaml","-f","compose.kafka-security.yaml"]
def run(*args):
    return subprocess.check_output(C+list(args),text=True,timeout=45).strip()
def scalar(sql):
    return int(run("exec","-T","db","psql","-U","cg","-d","chargegrid","-At","-c",sql))
def main():
    e2e.TOKEN=e2e.login("admin")
    e2e.wait(lambda:e2e.metric("connected_stations")>=20,120)
    station=e2e.api("stations")[0]["id"]
    command=e2e.api("stations/"+station+"/commands",{"evse":1,"action":"ClearChargingProfile"})
    e2e.wait(lambda:e2e.api("commands/"+command["id"])["status"]=="Accepted",60)
    cid=command["id"].replace("'","''")
    def projected():
        return scalar("SELECT count(*) FROM outbox o JOIN processed_events p USING(id) WHERE o.topic='charging.command.events' AND o.payload->>'commandId'='"+cid+"'")>0
    e2e.wait(projected,120)
    print("PASS: committed OCPP command event produced and consumed over TLS/SCRAM")
if __name__=="__main__":
    main()
