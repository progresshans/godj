import json
from pathlib import Path
import tempfile
import unittest

from article_version_evidence import verify, verify_sdk


SCHEMA = Path(__file__).resolve().parents[2] / "api/openapi/consumertest/testdata/client/specs/articlev2session.json"


def sdk_observations():
    collection = "/api/v2/articles/"
    detail, bulk = collection + "4/", collection + "bulk/"
    def call(method, path, status, **headers):
        return {"method": method, "path": path, "status": status, **headers}
    return {
        "requests": [call("GET", collection, 200, pagination={"page": 1, "page_size": 2}),
                     call("GET", collection, 200, pagination={"page": 2, "page_size": 2}),
                     call("HEAD", collection, 200), call("HEAD", collection + "1/", 200),
                     call("OPTIONS", collection, 200), call("OPTIONS", collection + "1/", 200),
                     call("POST", collection, 403), call("POST", collection, 201, location=detail),
                     call("GET", detail, 200), call("PATCH", detail, 200), call("PUT", detail, 200),
                     call("POST", bulk, 201), call("DELETE", detail, 204), call("GET", detail, 404),
                     call("POST", collection, 429, retry_after="60"), call("POST", bulk, 429, retry_after="60")],
        "retained": [{"id": 5, "title": "SDK v2 retained first", "published": True, "summary": "kept from v2", "slug": None},
                     {"id": 6, "title": "SDK v2 retained last", "published": False, "summary": None, "slug": None}],
    }


class ArticleVersionEvidenceTests(unittest.TestCase):
    def test_requires_matching_http_responses_document_and_client(self):
        row = {"id": 12, "title": "Versioned site Article"}
        site = {"anonymous_status": 403, "create_status": 201, "read_status": 200,
                "limited_status": 429, "document_status": 200, "created": row, "retrieved": row,
                "location": "/api/v1/articles/12/", "retry_after": "60",
                "limited": {"code": "throttled", "errors": []}}
        checks = ["article_generated_versioned_pages", "article_generated_versioned_methods",
                  "article_generated_versioned_writes", "article_generated_versioned_quota",
                  "article_generated_shared_creation_throttle"]
        with tempfile.TemporaryDirectory() as name:
            directory = Path(name)
            schema = directory / "expected.json"
            schema.write_bytes(SCHEMA.read_bytes())
            (directory / "article-v2-sdk.json").write_text(json.dumps(sdk_observations()))
            published = directory / "article-site-v2-openapi.json"
            client = directory / "openapi-client.json"
            receipt = directory / "article-site-versions.json"
            published.write_bytes(schema.read_bytes())
            client.write_text(json.dumps({"checks": checks}))
            receipt.write_text(json.dumps(site))
            verify(directory, schema)
            for changed in ({"anonymous_status": 200}, {"retrieved": row | {"id": 13}},
                            {"location": "/api/articles/12/"}, {"retry_after": ""}):
                with self.subTest(changed=changed), self.assertRaises(ValueError):
                    receipt.write_text(json.dumps(site | changed))
                    verify(directory, schema)
            receipt.write_text(json.dumps(site))
            for incomplete in (checks[:1], checks + checks[:1]):
                with self.subTest(incomplete=incomplete), self.assertRaises(ValueError):
                    client.write_text(json.dumps({"checks": incomplete}))
                    verify(directory, schema)
            client.write_text(json.dumps({"checks": checks}))
            published.write_bytes(b'{}')
            with self.assertRaises(ValueError):
                verify(directory, schema)
            published.unlink()
            with self.assertRaises(FileNotFoundError):
                verify(directory, schema)

    def test_rejects_partial_routes_different_rows_and_incomplete_native_evidence(self):
        schema = SCHEMA.read_bytes()
        self.assertEqual(verify_sdk(sdk_observations(), schema), 11)
        for change in ("missing method", "missing page", "same page", "boolean page size", "repeated read",
                       "legacy route", "unexpanded path", "different resource", "missing retry",
                       "repeated write", "extra header", "wrong location", "storage", "boolean identity"):
            with self.subTest(change=change), self.assertRaises(ValueError):
                raw = sdk_observations()
                calls = raw["requests"]
                if change == "missing method":
                    calls.remove(next(c for c in calls if c["method"] == "HEAD"))
                elif change == "missing page":
                    calls.pop(1)
                elif change == "same page":
                    calls[1]["pagination"]["page"] = 1
                elif change == "boolean page size":
                    calls[1]["pagination"]["page_size"] = True
                elif change == "repeated read":
                    calls.append(calls[0])
                elif change == "legacy route":
                    calls[0]["path"] = "/api/articles/"
                elif change == "unexpanded path":
                    next(c for c in calls if c["method"] == "HEAD" and c["path"].endswith("/1/"))["path"] = "/api/v2/articles/{id}/"
                elif change == "different resource":
                    next(c for c in calls if c["method"] == "PATCH")["path"] = "/api/v2/articles/9/"
                elif change == "missing retry":
                    del calls[-1]["retry_after"]
                elif change == "repeated write":
                    calls.append(calls[-1])
                elif change == "extra header":
                    calls[0]["headers"] = {}
                elif change == "wrong location":
                    next(c for c in calls if "location" in c)["location"] = "/api/v1/articles/4/"
                elif change == "storage":
                    raw["retained"].pop()
                else:
                    raw["retained"][0]["id"] = True
                verify_sdk(raw, schema)
