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
        ctx=browser.new_context(viewport={"width":1440,"height":1000},device_scale_factor=1)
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
        page.screenshot(path=str(OUT/"overview-desktop.png"),full_page=True)
        page.get_by_role("link",name="Station explorer").click()
        expect(page.get_by_role("heading",name="Station explorer")).to_be_visible()
        expect(page.locator("tbody tr").first).to_be_visible()
        page.screenshot(path=str(OUT/"stations-desktop.png"),full_page=True)
        page.get_by_role("button",name="Search stations",exact=True).click()
        expect(page.get_by_role("dialog",name="Find a station")).to_be_visible()
        page.keyboard.press("Escape")
        expect(page.get_by_role("dialog")).to_have_count(0)
        page.get_by_role("link",name="Overview",exact=True).click()
        page.set_viewport_size({"width":390,"height":844})
        expect(page.get_by_role("heading",name="Site capacity")).to_be_visible()
        assert page.evaluate("document.documentElement.scrollWidth <= window.innerWidth + 1"),"mobile horizontal document overflow"
        page.screenshot(path=str(OUT/"overview-mobile.png"),full_page=True)
        assert not errors,errors
        print("PASS: login, desktop overview, capacity panel, station navigation, search dialog, keyboard dismissal and mobile width",flush=True)
        ctx.close()
        browser.close()

if __name__=="__main__":main()
