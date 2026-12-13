"""Browser checks against the isolated local demo; captures real desktop/mobile screenshots."""
import os
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

BASE=os.getenv("BASE_URL","http://127.0.0.1:8080")
OUT=Path("browser-artifacts")
OUT.mkdir(exist_ok=True)

def main():
    with sync_playwright() as p:
        browser=p.chromium.launch(headless=True)
        ctx=browser.new_context(viewport={"width":1440,"height":1000},device_scale_factor=1,reduced_motion="reduce")
        page=ctx.new_page()
        errors=[]
        page.on("pageerror",lambda err:errors.append(str(err)))
        page.goto(BASE,wait_until="domcontentloaded")
        expect(page.get_by_role("heading",name="Sign in to VoltMesh")).to_be_visible(timeout=30000)
        page.screenshot(path=str(OUT/"login.png"),full_page=True)
        page.get_by_role("button",name="Open demo workspace").click()
        expect(page.get_by_role("heading",name="Network overview")).to_be_visible(timeout=30000)
        expect(page.get_by_role("heading",name="Site capacity")).to_be_visible(timeout=30000)
        expect(page.locator(".capacity-row").first).to_be_visible()
        expect(page.locator(".connection-strip")).to_be_visible()
        expect(page.get_by_role("button",name="Menu",exact=True)).to_be_hidden()
        page.screenshot(path=str(OUT/"overview-desktop.png"),full_page=True)
        page.get_by_role("link",name="Station explorer").click()
        expect(page.get_by_role("heading",name="Station explorer")).to_be_visible()
        expect(page.locator("tbody tr").first).to_be_visible()
        page.screenshot(path=str(OUT/"stations-desktop.png"),full_page=True)
        search=page.get_by_role("textbox",name="Search stations or sites")
        search.fill("no-such-station-zzzz")
        expect(page.get_by_text("No stations match these filters",exact=True)).to_be_visible()
        page.get_by_role("button",name="Clear filters").click()
        expect(page.locator("tbody tr").first).to_be_visible()
        page.get_by_role("button",name="Card view").click()
        expect(page.locator(".station-tile").first).to_be_visible()
        page.screenshot(path=str(OUT/"stations-cards.png"),full_page=True)
        page.get_by_role("button",name="Station details").first.click()
        expect(page.locator(".station-summary")).to_be_visible()
        page.screenshot(path=str(OUT/"station-details.png"),full_page=True)
        for link,heading,filename in [("Smart charging","Configure power allocation","smart-charging"),("Energy analytics","Site utilization","analytics"),("Billing","Billing reconciliation · adjustment ledger","billing"),("Simulation lab","Run a scenario","simulation-lab")]:
            page.get_by_role("link",name=link,exact=True).click()
            expect(page.get_by_role("heading",name=heading,exact=True)).to_be_visible(timeout=30000)
            page.screenshot(path=str(OUT/(filename+".png")),full_page=True)
        page.get_by_role("link",name="Overview",exact=True).click()
        page.get_by_role("button",name="Switch to dark theme").click()
        expect(page.locator("html")).to_have_attribute("data-theme","dark")
        page.screenshot(path=str(OUT/"overview-dark.png"),full_page=True)
        page.reload(wait_until="domcontentloaded")
        expect(page.locator("html")).to_have_attribute("data-theme","dark",timeout=30000)
        page.get_by_role("button",name="Switch to light theme").click()
        page.get_by_role("button",name="Search stations",exact=True).click()
        expect(page.get_by_role("dialog",name="Find a station")).to_be_visible()
        page.keyboard.press("Escape")
        expect(page.get_by_role("dialog")).to_have_count(0)
        page.get_by_role("link",name="Overview",exact=True).click()
        page.set_viewport_size({"width":390,"height":844})
        expect(page.get_by_role("heading",name="Site capacity")).to_be_visible()
        assert page.evaluate("document.documentElement.scrollWidth <= window.innerWidth + 1"),"mobile horizontal document overflow"
        expect(page.locator("aside")).to_be_hidden()
        assert page.evaluate("document.elementFromPoint(15,90)?.closest(\"aside\") === null"),"closed sidebar obscures mobile content"
        page.screenshot(path=str(OUT/"overview-mobile.png"),full_page=True)
        page.get_by_role("button",name="Menu",exact=True).click()
        expect(page.get_by_role("button",name="Menu",exact=True)).to_have_attribute("aria-expanded","true")
        page.keyboard.press("Escape")
        expect(page.get_by_role("button",name="Menu",exact=True)).to_have_attribute("aria-expanded","false")
        expect(page.locator("aside")).to_be_hidden()
        assert not errors,errors
        print("PASS: login, overview, inventory filters and cards, station details, smart charging, analytics, billing, simulation lab, theme persistence, search, mobile navigation and width",flush=True)
        ctx.close()
        browser.close()

if __name__=="__main__":main()
