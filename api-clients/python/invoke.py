import os
import sys
import urllib.error
import urllib.request


def main() -> None:
    base_url = os.environ.get("ZHIWEAVE_BASE_URL", "").rstrip("/")
    service_key = os.environ.get("ZHIWEAVE_SERVICE_KEY", "")
    operation = os.environ.get("ZHIWEAVE_OPERATION", "")
    api_key = os.environ.get("ZHIWEAVE_API_KEY", "")
    if not all([base_url, service_key, operation, api_key]):
        print(
            "请设置 ZHIWEAVE_BASE_URL、ZHIWEAVE_SERVICE_KEY、ZHIWEAVE_OPERATION 和 ZHIWEAVE_API_KEY",
            file=sys.stderr,
        )
        sys.exit(1)

    url = f"{base_url}/api/v1/gateway/services/{service_key}/{operation}"
    req = urllib.request.Request(
        url,
        headers={
            "Accept": "application/json",
            "Authorization": f"ApiKey {api_key}",
        },
        method="GET",
    )
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            print(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as err:
        detail = err.read().decode("utf-8", errors="replace")
        print(f"HTTP {err.code}: {detail}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
