#!/usr/bin/env python3
"""Archive Bachs documentation linked from its index and documentation pages."""

import hashlib
import json
import re
import sys
import time
from collections import deque
from html.parser import HTMLParser
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.parse import urljoin, urlsplit, urlunsplit
from urllib.request import HTTPRedirectHandler, Request, build_opener

ORIGIN = "https://docs.bachs.io"
OUTPUT = Path("bachs-docs-snapshot")
MAX_RESOURCES = 1500
MAX_RESOURCE_BYTES = 16 * 1024 * 1024
MAX_TOTAL_BYTES = 512 * 1024 * 1024
SEEDS = (
    f"{ORIGIN}/llms.txt",
    f"{ORIGIN}/",
    f"{ORIGIN}/guides/virtual-accounts/overview",
    f"{ORIGIN}/guides/billing/overview",
    f"{ORIGIN}/docs/openapi/openapi.json",
)


def documentation_url(base, value):
    parts = urlsplit(urljoin(base, value.strip()))
    if parts.scheme != "https" or parts.netloc.lower() != "docs.bachs.io":
        return None
    return urlunsplit(("https", "docs.bachs.io", parts.path or "/", "", ""))


class SameOriginRedirects(HTTPRedirectHandler):
    def __init__(self):
        super().__init__()
        self.chain = []

    def redirect_request(self, request, fp, code, message, headers, new_url):
        target = documentation_url(request.full_url, new_url)
        if target is None:
            raise HTTPError(new_url, code, "redirect outside documentation origin", headers, fp)
        self.chain.append({"from": request.full_url, "to": target, "status": code})
        return super().redirect_request(request, fp, code, message, headers, target)


class DocumentationLinks(HTMLParser):
    def __init__(self):
        super().__init__()
        self.links = []

    def handle_starttag(self, tag, attrs):
        values = dict(attrs)
        if tag == "a" and values.get("href"):
            self.links.append(values["href"])
        if tag in ("img", "source") and values.get("src"):
            self.links.append(values["src"])


def main():
    OUTPUT.mkdir(exist_ok=True)
    bodies = OUTPUT / "bodies"
    bodies.mkdir(exist_ok=True)
    redirects = SameOriginRedirects()
    opener = build_opener(redirects)
    queue = deque(SEEDS)
    scheduled = set(SEEDS)
    seen = set()
    resources = []
    failures = []
    total_bytes = 0
    index_links = 0

    while queue and len(seen) < MAX_RESOURCES:
        url = queue.popleft()
        if url in seen:
            continue
        seen.add(url)
        try:
            redirects.chain.clear()
            request = Request(url, headers={
                "User-Agent": "NanttyDocumentationSnapshot/1.0",
                "Accept": "text/markdown, text/plain;q=0.9, text/html;q=0.8, */*;q=0.5",
            })
            with opener.open(request, timeout=30) as response:
                body = response.read(MAX_RESOURCE_BYTES + 1)
                content_type = response.headers.get_content_type()
                final_url = response.geturl()
            if len(body) > MAX_RESOURCE_BYTES or total_bytes + len(body) > MAX_TOTAL_BYTES:
                raise ValueError("documentation snapshot size limit exceeded")
            total_bytes += len(body)
            filename = hashlib.sha256(url.encode("utf-8")).hexdigest()
            (bodies / filename).write_bytes(body)
            resources.append({
                "url": url, "finalUrl": final_url, "canonicalUrl": final_url,
                "redirects": list(redirects.chain), "contentType": content_type,
                "bytes": len(body), "file": f"bodies/{filename}",
            })
            if content_type in ("text/html", "text/plain", "text/markdown"):
                text = body.decode("utf-8", errors="replace")
                links = re.findall(r"\]\(([^)\s]+)", text)
                if content_type == "text/html":
                    parser = DocumentationLinks()
                    parser.feed(text)
                    links.extend(parser.links)
                for link in links:
                    target = documentation_url(final_url, link)
                    if url == SEEDS[0] and target:
                        index_links += 1
                    if target and target not in scheduled:
                        queue.append(target)
                        scheduled.add(target)
        except (HTTPError, URLError, TimeoutError, OSError, ValueError) as error:
            failures.append({"url": url, "error": str(error)})
            print(f"Failed to retrieve {url}: {error}", file=sys.stderr)
        time.sleep(0.1)

    if index_links == 0:
        failures.append({"url": SEEDS[0], "error": "documentation index contained no documentation links"})
    manifest = {"resources": resources, "failures": failures, "remaining": len(queue), "totalBytes": total_bytes}
    (OUTPUT / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
    print(f"Archived {len(resources)} resources; {len(failures)} failures; {len(queue)} queued.")
    if failures or queue:
        sys.exit(1)


if __name__ == "__main__":
    main()
