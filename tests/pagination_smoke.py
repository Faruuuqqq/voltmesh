import e2e
from urllib.parse import quote
def main():
    e2e.TOKEN=e2e.login("admin")
    whole=e2e.api("stations")
    assert len(whole)>1
    collected=[]
    cursor=""
    while True:
        page=e2e.api("stations?limit=7&after="+quote(cursor))
        if not page: break
        assert len(page)<=7
        ids=[s["id"] for s in page]
        assert ids==sorted(ids) and ids[0]>cursor
        collected.extend(ids)
        cursor=ids[-1]
    assert collected==[s["id"] for s in whole]
    assert e2e.call("stations?limit=501")[0]==400
    assert e2e.call("stations?after=x")[0]==400
    print("PASS: bounded station keyset pagination matches full inventory")
if __name__=="__main__":main()
