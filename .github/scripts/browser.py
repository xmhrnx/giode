#!/usr/bin/env python3
"""Run the compiled app against the Go test's temporary loopback server."""
import os
import sys
from playwright.sync_api import sync_playwright

with sync_playwright() as playwright:
    browser = getattr(playwright, os.environ["GIODE_BROWSER"]).launch(headless=True)
    try:
        page = browser.new_page()
        page.on("pageerror", lambda error: print(error, file=sys.stderr))
        page.goto(sys.argv[-1])
        page.wait_for_timeout(30000)
    except KeyboardInterrupt:
        pass
    finally:
        browser.close()
