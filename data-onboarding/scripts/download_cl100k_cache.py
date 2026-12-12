import argparse
import hashlib
import os
from pathlib import Path
import urllib.request

import tiktoken

CL100K_BASE_URL = (
    "https://openaipublic.blob.core.windows.net/encodings/cl100k_base.tiktoken"
)


def download_encoding_cache(
    cache_dir: Path,
    url: str = CL100K_BASE_URL,
    timeout: int = 30,
) -> Path:
    """Download the encoding BPE file and save it under its URL SHA-1 cache key."""
    cache_dir.mkdir(parents=True, exist_ok=True)
    cache_key = hashlib.sha1(url.encode("utf-8")).hexdigest()
    target_path = cache_dir / cache_key

    req = urllib.request.Request(
        url,
        headers={"User-Agent": "tiktoken-cache-downloader/1.0"},
    )
    with urllib.request.urlopen(req, timeout=timeout) as response:
        data = response.read()

    if not data:
        raise RuntimeError(f"Downloaded empty response from {url}")

    tmp_path = cache_dir / f".{cache_key}.tmp"
    tmp_path.write_bytes(data)
    tmp_path.replace(target_path)
    return target_path


def verify_offline_load(cache_dir: Path, encoding_name: str = "cl100k_base") -> None:
    """Verify tiktoken can load the encoding using TIKTOKEN_CACHE_DIR."""
    os.environ["TIKTOKEN_CACHE_DIR"] = str(cache_dir.resolve())
    enc = tiktoken.get_encoding(encoding_name)
    sample_tokens = enc.encode("hello world")
    assert enc.decode(sample_tokens) == "hello world"


def main() -> None:
    parser = argparse.ArgumentParser(
        description="Download cl100k_base into a local TIKTOKEN_CACHE_DIR."
    )
    parser.add_argument(
        "--cache-dir",
        type=Path,
        default=Path(".tiktoken_cache"),
        help="Target directory for cached tiktoken files (default: ./.tiktoken_cache)",
    )
    parser.add_argument(
        "--url",
        type=str,
        default=CL100K_BASE_URL,
        help="Source URL for cl100k_base.tiktoken",
    )
    args = parser.parse_args()

    saved_path = download_encoding_cache(cache_dir=args.cache_dir, url=args.url)
    verify_offline_load(cache_dir=args.cache_dir, encoding_name="cl100k_base")
    print(f"Saved cl100k_base cache file to: {saved_path}")
    print(f"Set TIKTOKEN_CACHE_DIR={args.cache_dir.resolve()}")


if __name__ == "__main__":
    main()