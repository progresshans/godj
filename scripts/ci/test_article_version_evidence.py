import json
from pathlib import Path
import tempfile
import unittest

from article_version_evidence import verify


class ArticleVersionEvidenceTests(unittest.TestCase):
    def test_requires_matching_http_responses_document_and_client(self):
        row = {"id": 12, "title": "Versioned site Article"}
        site = {"anonymous_status": 403, "create_status": 201, "read_status": 200,
                "limited_status": 429, "document_status": 200, "created": row, "retrieved": row,
                "location": "/api/v1/articles/12/", "retry_after": "60",
                "limited": {"code": "throttled", "errors": []}}
        checks = ["article_generated_versioned_pages", "article_generated_shared_creation_throttle"]
        with tempfile.TemporaryDirectory() as name:
            directory = Path(name)
            schema = directory / "expected.json"
            schema.write_bytes(b'{"openapi":"3.1.0"}')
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
