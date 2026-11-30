"""Check the Article product responses and the independent Go client's inventory."""
import json
from pathlib import Path
import sys


def verify(directory, schema):
    actual = json.loads((directory / "article-site-versions.json").read_bytes())
    row = actual["created"]
    if (actual["anonymous_status"], actual["create_status"], actual["read_status"],
            actual["limited_status"], actual["document_status"]) != (403, 201, 200, 429, 200):
        raise ValueError("missing Article site HTTP outcome")
    if (type(row["id"]) is not int or row["id"] <= 0 or row["title"] != "Versioned site Article" or
            actual["retrieved"] != row or actual["location"] != f'/api/v1/articles/{row["id"]}/'):
        raise ValueError("the v2 site did not return the created v1 Article")
    if actual["retry_after"] != "60" or actual["limited"] != {"code": "throttled", "errors": []}:
        raise ValueError("the second site did not observe the shared quota")
    if (directory / "article-site-v2-openapi.json").read_bytes() != schema.read_bytes():
        raise ValueError("the deployed Article v2 document differs from the generated client input")
    checks = json.loads((directory / "openapi-client.json").read_bytes())["checks"]
    if not isinstance(checks, list) or any(checks.count(name) != 1 for name in
                                           ("article_generated_versioned_pages", "article_generated_shared_creation_throttle")):
        raise ValueError("the independent client did not execute the version and quota checks")


if __name__ == "__main__":
    root = Path(__file__).resolve().parents[2]
    verify(Path(sys.argv[1]), root / "api/openapi/consumertest/testdata/client/specs/articlev2session.json")
    print("Verified Article registration, shared writes, versioned schema and generated client evidence.")
