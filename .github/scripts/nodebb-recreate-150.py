#!/usr/bin/env python3
"""Recover exactly the withdrawn 1.5.0 topic after the replacement is live."""
import json
import os
from urllib.request import Request, build_opener, HTTPRedirectHandler

FORUM = "https://forum.mpanel.biz"
TAG = "v1.5.0"
OLD = 37
token = os.environ["NODEBB_RELEASE_TOKEN"].strip().lstrip("\ufeff").strip()
if not token:
    raise SystemExit("Missing NodeBB token")

class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None

opener = build_opener(NoRedirect)
def api(path, method="GET", data=None):
    req = Request(FORUM + path, method=method,
        headers={"Authorization": "Bearer " + token, "Content-Type": "application/json"},
        data=None if data is None else json.dumps(data).encode())
    with opener.open(req, timeout=55) as response:
        return json.load(response)

def sync():
    result = api("/api/v3/plugins/mini-panel-releases/sync", "POST", {"tag": TAG})
    if result.get("tag") != TAG or type(result.get("tid")) is not int or result["tid"] <= 0:
        raise ValueError("Invalid release synchronization response")
    return result["tid"]

def verify(tid):
    result = api("/api/v3/topics/" + str(tid))
    topic = result.get("response", result)
    if int(topic.get("tid", 0)) != tid or topic.get("title") != "Mini Panel " + TAG or int(topic.get("cid", 0)) != 1:
        raise ValueError("Unexpected forum topic identity")
    if int(topic.get("deleted", 0)):
        raise ValueError("Topic is deleted")
    return topic

tid = sync()
if tid != OLD:
    verify(tid)
    print("Already synchronized to new topic:", FORUM + "/topic/" + str(tid))
    raise SystemExit(0)

old = verify(OLD)
if int(old.get("postcount", 0)) != 1 or int(old.get("mainPid", 0)) != 46:
    raise SystemExit("Old release topic changed or has replies; not deleting")
state = "/api/v3/topics/37/state"
# Soft deletion preserves recoverability. Never purge.
api(state, "DELETE")
try:
    tid = sync()
    if tid == OLD:
        raise ValueError("Plugin still points to deleted topic")
    verify(tid)
except Exception:
    # The first request could have succeeded before a network failure.
    try:
        tid = sync()
        if tid == OLD:
            raise ValueError("Topic was not recreated")
        verify(tid)
    except Exception:
        api(state, "PUT")
        raise SystemExit("Recreation could not be verified; old topic restored")
print("Recreated old release topic:", FORUM + "/topic/" + str(tid))
