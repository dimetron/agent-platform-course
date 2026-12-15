# L3.4: can this sandbox reach PyPI? Used by the lab as: kagent sandbox exec <id> -- python -c "$(cat probe.py)"
import sys
import urllib.request

try:
    print("pypi status", urllib.request.urlopen("https://pypi.org/simple/", timeout=15).status)
except Exception as e:
    print("blocked or failed:", type(e).__name__)
    sys.exit(1)
