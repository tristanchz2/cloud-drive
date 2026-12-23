#!/usr/bin/env python3
"""
Batch direct-upload local gallery images to Cloudflare R2 via VPS presigned URLs.

Usage:
  python3 scripts/upload_gallery.py ./my-photos \
    --api https://api.tristanchz2.com \
    --password YOUR_LOGIN_PASSWORD
"""

import argparse
import json
import mimetypes
import os
from pathlib import Path
import sys
import urllib.error
import urllib.request

ALLOWED_EXTS = {
    ".jpg": "image/jpeg",
    ".jpeg": "image/jpeg",
    ".png": "image/png",
    ".gif": "image/gif",
    ".webp": "image/webp",
    ".avif": "image/avif",
    ".svg": "image/svg+xml",
    ".bmp": "image/bmp",
}


def api_json(url: str, payload: dict, token: str = "") -> dict:
    body = json.dumps(payload).encode("utf-8")
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = urllib.request.Request(url, data=body, headers=headers, method="POST")
    with urllib.request.urlopen(req, timeout=30) as resp:
        return json.loads(resp.read().decode("utf-8"))


def put_to_r2(upload_url: str, file_path: Path, content_type: str) -> None:
    size = file_path.stat().st_size
    with file_path.open("rb") as f:
        req = urllib.request.Request(
            upload_url,
            data=f,
            headers={
                "Content-Type": content_type,
                "Content-Length": str(size),
            },
            method="PUT",
        )
        with urllib.request.urlopen(req, timeout=300) as resp:
            if resp.status not in (200, 201, 204):
                raise RuntimeError(f"Unexpected R2 status: {resp.status}")


def main() -> int:
    parser = argparse.ArgumentParser(description="Batch upload gallery images directly to Cloudflare R2")
    parser.add_argument("directory", help="Local directory containing images")
    parser.add_argument("--api", default=os.environ.get("API_BASE", "http://localhost:8080"), help="VPS API base URL")
    parser.add_argument("--token", default=os.environ.get("API_TOKEN", ""), help="JWT token (optional if --password is set)")
    parser.add_argument("--password", default=os.environ.get("API_PASSWORD", ""), help="Login password to obtain JWT token")
    parser.add_argument("--parent-id", default="", help="Optional gallery folder ID")
    args = parser.parse_args()

    api_base = args.api.rstrip("/")
    folder = Path(args.directory).expanduser().resolve()
    if not folder.is_dir():
        print(f"Error: {folder} is not a directory", file=sys.stderr)
        return 1

    token = args.token
    if not token:
        if not args.password:
            print("Error: provide --password (or API_PASSWORD) or --token (or API_TOKEN)", file=sys.stderr)
            return 1
        login_res = api_json(f"{api_base}/api/login", {"password": args.password})
        token = login_res["token"]

    images = sorted(
        p for p in folder.rglob("*") if p.is_file() and p.suffix.lower() in ALLOWED_EXTS
    )
    if not images:
        print("No supported image files found.")
        return 0

    print(f"Found {len(images)} image(s). Starting direct R2 upload...")
    ok_count = 0
    for idx, img_path in enumerate(images, start=1):
        ext = img_path.suffix.lower()
        content_type = ALLOWED_EXTS.get(ext) or mimetypes.guess_type(img_path.name)[0] or "application/octet-stream"
        try:
            sig = api_json(
                f"{api_base}/api/upload/get-signature",
                {"filename": img_path.name, "file_type": content_type},
                token=token,
            )
            put_to_r2(sig["upload_url"], img_path, content_type)
            api_json(
                f"{api_base}/api/upload/complete",
                {
                    "file_path": sig["file_path"],
                    "title": img_path.name,
                    "size": img_path.stat().st_size,
                    "parent_id": args.parent_id or None,
                },
                token=token,
            )
            ok_count += 1
            print(f"[{idx}/{len(images)}] Uploaded {img_path.name} -> {sig['file_path']}")
        except urllib.error.HTTPError as e:
            detail = e.read().decode("utf-8", errors="replace")
            print(f"[{idx}/{len(images)}] FAILED {img_path.name}: HTTP {e.code} {detail}", file=sys.stderr)
        except Exception as e:
            print(f"[{idx}/{len(images)}] FAILED {img_path.name}: {e}", file=sys.stderr)

    print(f"Finished: {ok_count}/{len(images)} uploaded.")
    return 0 if ok_count == len(images) else 1


if __name__ == "__main__":
    raise SystemExit(main())
