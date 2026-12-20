#!/usr/bin/env python3
"""Publish release notes to News & Releases on the Mini Panel forum."""

import json
import os
from pathlib import Path
import re
import sys
from urllib.error import HTTPError, URLError
from urllib.request import HTTPRedirectHandler, Request, build_opener

FORUM = "https://forum.mpanel.biz"
CATEGORY = 1


class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def api(opener, token, path, payload=None):
    request = Request(
        FORUM + path,
        data=None if payload is None else json.dumps(payload).encode(),
        headers={"Authorization": "Bearer " + token, "Content-Type": "application/json"},
    )
    with opener.open(request, timeout=30) as response:
        return json.load(response)


def existing_topic(opener, token, title):
    page = 1
    while True:
        data = api(opener, token, f"/api/category/{CATEGORY}?page={page}")
        for topic in data["topics"]:
            if topic.get("title") == title:
                return topic["tid"]
        next_page = data["pagination"]["next"]
        if not next_page["active"]:
            return None
        if next_page["page"] <= page:
            raise ValueError("invalid category pagination")
        page = next_page["page"]


def main():
    if len(sys.argv) != 4:
        sys.exit("usage: nodebb-release.py VERSION NOTES_FILE RELEASE_URL")
    version, notes_file, url = sys.argv[1:]
    if not re.fullmatch(r"\d+\.\d+\.\d+", version):
        sys.exit("nodebb: expected a stable release version")
    if url != f"https://github.com/marixdev/mini-panel/releases/tag/v{version}":
        sys.exit("nodebb: unexpected release URL")
    notes = Path(notes_file).read_text(encoding="utf-8").strip()
    if not notes:
        sys.exit("nodebb: release notes are empty")
    title = f"Mini Panel v{version}"
    payload = {
        "cid": CATEGORY,
        "title": title,
        "content": f"{notes}\n\n[Release on GitHub]({url}) · `mpn update -apply`",
    }
    if os.environ.get("DRY_RUN") == "1":
        print(json.dumps(payload, ensure_ascii=False, indent=2))
        return
    token = os.environ.get("NODEBB_RELEASE_TOKEN", "").strip().lstrip("\ufeff").strip()
    if not token:
        sys.exit("nodebb: NODEBB_RELEASE_TOKEN is missing")

    opener = build_opener(NoRedirect)
    try:
        tid = existing_topic(opener, token, title)
        if tid is not None:
            print(f"Release topic already exists: {FORUM}/topic/{tid}")
            return
        response = api(opener, token, "/api/v3/topics", payload)
        tid = int(response["response"]["tid"])
    except HTTPError as error:
        try:
            message = json.load(error).get("status", {}).get("message", "")
        except (ValueError, AttributeError):
            message = ""
        sys.exit(f"nodebb: HTTP {error.code}: {str(message)[:240]!r}")
    except (URLError, OSError, ValueError, TypeError, KeyError):
        sys.exit("nodebb: could not verify the post; check the forum before rerunning")
    print(f"Posted {FORUM}/topic/{tid}")


if __name__ == "__main__":
    main()
