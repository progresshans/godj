"""Django 6.1 DateTimeField cleaning with the product's pinned IANA inputs.

The oracle runs Django's model form field and Python's ZoneInfo independently
of the Go form parser and transition resolver. Upstream license: BSD-3-Clause.
"""
import datetime
import hashlib
import json
from pathlib import Path
from zipfile import ZipFile
from zoneinfo import ZoneInfo

import django
from django.conf import settings
from django.core.exceptions import ValidationError
from django.db import models
from django.test.utils import override_settings
from django.utils import timezone

ROOT = Path(__file__).resolve().parents[3]
EXPECTED = ROOT / "forms/testdata/zoned-datetime-django61.json"
CASES = {
    "UTC": ["2026-12-11 09:12:34.123456", "not a date"],
    "Asia/Seoul": ["2026-12-11 09:12:34.123456", "2026-12-11", "2026-12-11T09:12:34Z"],
    "America/New_York": [
        "2024-03-10 01:59:59.999999", "2024-03-10 02:00", "2024-03-10 02:30",
        "2024-03-10 02:59:59.999999", "2024-03-10 03:00",
        "2024-11-03 00:59:59.999999", "2024-11-03 01:00", "2024-11-03 01:30",
        "2024-11-03 01:59:59.999999", "2024-11-03 02:00",
        "2024-11-03T01:30:00.123456-04:00", "2024-11-03T01:30:00.123456-05:00",
        "3224-03-10 02:30", "3224-11-03 01:30", "3224-07-01 10:00",
    ],
    "Australia/Lord_Howe": ["2024-10-06 02:15", "2024-10-06 02:30", "2024-04-07 01:45"],
    "Pacific/Apia": ["2011-12-30", "2011-12-30 12:00", "2011-12-31"],
    "Europe/Dublin": ["2024-10-27 01:30"],
    "Europe/Paris": ["1890-01-20 12:34:56.123456", "1890-01-20T12:34:56.123456+00:09:21"],
    "Africa/Accra": ["1800-02-24 12:00", "1800-02-24T12:00:00-00:00:52"],
    "Asia/Kathmandu": ["2024-01-01 00:30:00.000001"],
}


def observe():
    if django.get_version() != "6.1":
        raise RuntimeError("expected Django 6.1")
    if not settings.configured:
        settings.configure(USE_I18N=False, SECRET_KEY="zoned-form-reference")
    archive = ROOT / "internal/zonerules/zoneinfo.zip"
    cases = []
    with ZipFile(archive) as zones, override_settings(USE_TZ=True, TIME_ZONE="UTC"):
        field = models.DateTimeField().formfield()
        for name, inputs in CASES.items():
            with zones.open(name) as stream:
                zone = ZoneInfo.from_file(stream, key=name)
            with timezone.override(zone):
                for raw in inputs:
                    case = {"zone": name, "input": raw}
                    try:
                        value = field.clean(raw)
                    except ValidationError as error:
                        case["code"] = error.code
                    else:
                        local = value.astimezone(zone)
                        case["utc"] = value.astimezone(datetime.UTC).isoformat(
                            timespec="microseconds").removesuffix("+00:00") + "Z"
                        case["wall"] = field.prepare_value(value).isoformat(timespec="microseconds")
                        case["offset_seconds"] = int(local.utcoffset().total_seconds())
                    cases.append(case)
    return {"django": django.get_version(), "zoneinfo_sha256": hashlib.sha256(archive.read_bytes()).hexdigest(),
            "cases": cases}


if __name__ == "__main__":
    print(json.dumps(observe(), indent=2))
