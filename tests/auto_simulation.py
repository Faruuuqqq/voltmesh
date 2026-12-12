"""Exercise actual simulator acknowledgement of automatic profile reductions."""
import e2e

def main():
    e2e.TOKEN=e2e.login("admin")
    e2e.wait(lambda:e2e.metric("connected_stations")>=20,120)
    site=e2e.api("sites")[0]["id"]
    path="sites/"+site+"/charging-policy"
    base={"strategy":"fair","peakW":8000,"preferences":[]}
    e2e.api(path,{**base,"enabled":True,"autoDispatch":True})
    def stable():
        p=e2e.api(path)
        assert p["dispatchState"] not in ("BlockedByFailure","OverBudget"),p
        return p["dispatchState"]=="Stable" and p
    try:
        e2e.wait(stable,120)
        devices=e2e.api("stations?site="+site)
        assert devices
        assert all(u["applied_w"] is not None or u["max_w"]<=8000 for d in devices for u in d["units"])
        total=sum(u["applied_w"] if u["applied_w"] is not None else u["max_w"] for d in devices for u in d["units"])
        assert total<=8000,total
        print("PASS: automatic profile limits acknowledged and within budget")
    finally:
        e2e.wait(lambda:e2e.call(path,{**base,"enabled":False,"autoDispatch":False})[0]==200,45)

if __name__=="__main__":
    main()
