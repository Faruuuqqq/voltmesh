"""Verify exported spans appear in Jaeger, not merely in memory."""
import json
import urllib.request
import urllib.error
import e2e
BASE="http://127.0.0.1:16686"
def services():
    try:
        with urllib.request.urlopen(BASE+"/api/services",timeout=5) as r:
            return set(json.load(r)["data"])
    except (OSError,urllib.error.URLError,KeyError,ValueError):
        return set()
def main():
    expected={"voltmesh-api","voltmesh-gateway","voltmesh-relay","voltmesh-projector"}
    e2e.wait(lambda:expected.issubset(services()),120)
    print("PASS: Jaeger received spans from API, gateway, Kafka relay and projector")
if __name__=="__main__":
    main()
