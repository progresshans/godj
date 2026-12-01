"""Check the Article product responses and the independent Go client's inventory."""
from collections import Counter
import json
import re
from pathlib import Path
import sys


def verify_sdk(raw, schema):
    collection = "/api/v2/articles/"
    bulk = collection + "bulk/"
    detail = collection + "{id}/"
    paths = json.loads(schema)["paths"]
    operations = {(method.upper(), path): op for path, item in paths.items()
                  for method, op in item.items() if isinstance(op, dict) and op.get("operationId")}
    if not operations or not isinstance(raw, dict) or set(raw) != {"requests", "retained"}:
        raise ValueError("missing generated Article v2 request or database evidence")
    rows = raw["retained"]
    if not isinstance(rows, list) or len(rows) != 2:
        raise ValueError("missing native rows from the versioned bulk create")
    first, last = rows
    def integer_id(value):
        return type(value) is int and 0 < value < 1 << 63

    if (not all(isinstance(row, dict) and integer_id(row.get("id")) for row in rows)
            or first["id"] >= last["id"]
            or first != {"id": first["id"], "title": "SDK v2 retained first", "published": True,
                         "summary": "kept from v2", "slug": None} or first["published"] is not True
            or last != {"id": last["id"], "title": "SDK v2 retained last", "published": False,
                        "summary": None, "slug": None} or last["published"] is not False):
        raise ValueError("versioned bulk values or native identities differ")
    calls = raw["requests"]
    if not isinstance(calls, list) or not calls:
        raise ValueError("missing Article v2 calls")
    covered, errors = Counter(), Counter()
    created, observed, pages = [], [], []
    for call in calls:
        if (not isinstance(call, dict) or not {"method", "path", "status"} <= call.keys()
                or not call.keys() <= {"method", "path", "status", "location", "retry_after", "pagination"}):
            raise ValueError("invalid versioned SDK observation fields")
        method, path, status = call["method"], call["path"], call["status"]
        if not isinstance(method, str) or not isinstance(path, str) or type(status) is not int:
            raise ValueError("invalid method, path or response status")
        match = re.fullmatch(r"/api/v2/articles/([1-9][0-9]{0,18})/", path)
        if path in (collection, bulk):
            route = path
        elif match and integer_id(int(match[1])):
            route = detail
        else:
            raise ValueError("expected a concrete v2 Article path")
        operation = operations.get((method, route))
        if not operation or str(status) not in operation["responses"]:
            raise ValueError("versioned SDK request or response was not published")
        if 200 <= status < 300:
            covered[method, route] += 1
        else:
            errors[method, route, status] += 1
        if (method, path, status) == ("GET", collection, 200):
            page = call.get("pagination")
            if (not isinstance(page, dict) or set(page) != {"page", "page_size"}
                    or type(page["page"]) is not int or type(page["page_size"]) is not int):
                raise ValueError("missing the actual versioned page number or page size")
            pages.append((page["page"], page["page_size"]))
        elif "pagination" in call:
            raise ValueError("unexpected pagination on a different versioned response")
        if method == "POST" and path == collection and status == 201:
            location = call.get("location")
            match = re.fullmatch(r"/api/v2/articles/([1-9][0-9]{0,18})/", location) if isinstance(location, str) else None
            if not match or not integer_id(int(match[1])) or int(match[1]) >= first["id"]:
                raise ValueError("versioned creation returned the wrong Location")
            created.append(location)
        elif "location" in call:
            raise ValueError("unexpected versioned Location")
        if status == 429:
            if method != "POST" or route not in (collection, bulk) or call.get("retry_after") != "60":
                raise ValueError("versioned creation did not report the shared retry window")
        elif "retry_after" in call:
            raise ValueError("unexpected retry window")
        observed.append((method, path, status))
    expected = Counter({key: 1 for key in operations})
    expected["GET", collection] = 2
    if covered != expected or pages != [(1, 2), (2, 2)]:
        raise ValueError("missing or repeated versioned operation or page response")
    if errors != Counter({("POST", collection, 403): 1, ("GET", detail, 404): 1,
                          ("POST", collection, 429): 1, ("POST", bulk, 429): 1}) or len(created) != 1:
        raise ValueError("missing versioned create, CSRF response or quota")
    lifecycle = [(method, status) for method, path, status in observed if path == created[0]]
    if lifecycle != [("GET", 200), ("PATCH", 200), ("PUT", 200), ("DELETE", 204), ("GET", 404)]:
        raise ValueError("versioned read, write and delete do not describe the same created Article")
    return len(covered)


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
    published = (directory / "article-site-v2-openapi.json").read_bytes()
    if published != schema.read_bytes():
        raise ValueError("the deployed Article v2 document differs from the generated client input")
    checks = json.loads((directory / "openapi-client.json").read_bytes())["checks"]
    if not isinstance(checks, list) or any(checks.count(name) != 1 for name in
                                           ("article_generated_versioned_pages", "article_generated_versioned_methods",
                                            "article_generated_versioned_writes", "article_generated_versioned_quota",
                                            "article_generated_shared_creation_throttle")):
        raise ValueError("the independent client did not execute the version and quota checks")
    verify_sdk(json.loads((directory / "article-v2-sdk.json").read_bytes()), published)


if __name__ == "__main__":
    root = Path(__file__).resolve().parents[2]
    verify(Path(sys.argv[1]), root / "api/openapi/consumertest/testdata/client/specs/articlev2session.json")
    print("Verified Article registration, shared writes, versioned schema and generated client evidence.")
