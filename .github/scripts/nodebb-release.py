#!/usr/bin/env python3
"""Ask the Mini Panel NodeBB plugin to synchronize a published release."""

import json
import os
import re
import sys
import time
from urllib.error import HTTPError, URLError
from urllib.request import HTTPRedirectHandler, Request, build_opener

FORUM = "https://forum.mpanel.biz"
ENDPOINT = FORUM + "/api/v3/plugins/mini-panel-releases/sync"
RETRYABLE = {429, 500, 502, 503, 504}


class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def synchronize(tag, token):
    opener = build_opener(NoRedirect)
    request = Request(
        ENDPOINT,
        data=json.dumps({"tag": tag}).encode("utf-8"),
        headers={"Authorization": "Bearer " + token, "Content-Type": "application/json"},
    )
    for attempt in range(3):
        try:
            with opener.open(request, timeout=55) as response:
                result = json.load(response)
            if result.get("tag") != tag or type(result.get("tid")) is not int or result["tid"] <= 0:
                sys.exit("nodebb: invalid synchronization response")
            return result["tid"]
        except HTTPError as error:
            if error.code not in RETRYABLE or attempt == 2:
                sys.exit(f"nodebb: plugin returned HTTP {error.code}")
        except (URLError, TimeoutError, OSError):
            if attempt == 2:
                sys.exit("nodebb: synchronization timed out; the plugin will retry on its next poll")
        except (ValueError, TypeError, AttributeError):
            sys.exit("nodebb: invalid synchronization response")
        time.sleep(3 * (attempt + 1))


def main():
    if len(sys.argv) != 2 or not re.fullmatch(r"v\d+\.\d+\.\d+", sys.argv[1]):
        sys.exit("usage: nodebb-release.py vMAJOR.MINOR.PATCH")
    tag = sys.argv[1]
    if os.environ.get("DRY_RUN") == "1":
        print(json.dumps({"tag": tag}))
        return
    token = os.environ.get("NODEBB_RELEASE_TOKEN", "").strip().lstrip("\ufeff").strip()
    if not token:
        sys.exit("nodebb: NODEBB_RELEASE_TOKEN is missing")
    tid = synchronize(tag, token)
    print(f"Release synchronized: {FORUM}/topic/{tid}")


if __name__ == "__main__":
    main()
