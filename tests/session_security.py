"""Check rotating refresh credentials and server-side access revocation."""
import http.cookiejar
import json
import urllib.request
import urllib.error
import os
import e2e

def main():
    jar=http.cookiejar.CookieJar()
    opener=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))
    def request(path, body=None, token=None):
        headers={"Content-Type":"application/json"}
        if token:
            headers["Authorization"]="Bearer "+token
        req=urllib.request.Request(e2e.BASE+"/api/v1/"+path,
            data=json.dumps(body).encode() if body is not None else None,headers=headers)
        try:
            with opener.open(req,timeout=10) as res:
                return res.status,json.load(res)
        except urllib.error.HTTPError as e:
            return e.code,{}
    status,login=request("auth/login",{"email":"admin@chargegrid.local","password":os.getenv("DEMO_PASSWORD","ChargeGrid-Demo!")})
    assert status==200, status
    original=next(c.value for c in jar if c.name=="cg_refresh")
    status,renewed=request("auth/refresh",{})
    assert status==200, status
    rotated=next(c.value for c in jar if c.name=="cg_refresh")
    assert original!=rotated
    old=urllib.request.Request(e2e.BASE+"/api/v1/auth/refresh",data=b"{}",headers={"Content-Type":"application/json","Cookie":"cg_refresh="+original})
    try:
        urllib.request.urlopen(old,timeout=10)
        raise AssertionError("reused refresh token accepted")
    except urllib.error.HTTPError as e:
        assert e.code==401,e.code
    assert request("me",token=renewed["token"])[0]==200
    assert request("auth/logout",{},token=renewed["token"])[0]==200
    assert request("me",token=login["token"])[0]==401
    assert request("me",token=renewed["token"])[0]==401
    assert request("auth/refresh",{})[0]==401
    print("PASS: refresh rotation, replay rejection and session revocation")

if __name__=="__main__":
    main()
