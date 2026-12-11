"""Observe one appointment with Django's active user language and time zone."""
from datetime import UTC, datetime
import json
from pathlib import Path
from zipfile import ZipFile
from zoneinfo import ZoneInfo

import django
from django import forms
from django.conf import settings
from django.core.exceptions import ValidationError
from django.utils import formats, timezone, translation

ROOT = Path(__file__).resolve().parents[3]
INSTANT = "2026-12-11T15:04:05.123456Z"


def observe():
    if django.get_version() != "6.1":
        raise ValueError("expected Django 6.1")
    settings.configure(USE_I18N=True, USE_TZ=True, TIME_ZONE="UTC", LANGUAGE_CODE="en", INSTALLED_APPS=[])
    django.setup()
    stamp = datetime.fromisoformat(INSTANT)
    result = {"django": django.get_version(), "utc": INSTANT, "read": {}, "inputs": {}}
    with ZipFile(ROOT / "internal/zonerules/zoneinfo.zip") as archive:
        for tag, name in (("en", "America/New_York"), ("ko", "Asia/Seoul"), ("fr", "UTC")):
            with archive.open(name) as stream:
                zone = ZoneInfo.from_file(stream, key=name)
            with translation.override(tag), timezone.override(zone):
                local = timezone.localtime(stamp)
                result["read"][tag] = {"zone": name, "offset": local.isoformat()[-6:],
                                        "text": formats.date_format(local, "DATETIME_FORMAT")}
                if tag == "en":
                    for raw in ("2026-03-08 02:30:00", "2026-11-01 01:30:00", "2026-12-11 10:04:05.123456"):
                        try:
                            clean = forms.DateTimeField().clean(raw)
                        except ValidationError as error:
                            result["inputs"][raw] = {"error": error.code}
                        else:
                            utc = clean.astimezone(UTC).isoformat(timespec="microseconds").replace("+00:00", "Z")
                            result["inputs"][raw] = {"utc": utc}
    return result


if __name__ == "__main__":
    print(json.dumps(observe(), ensure_ascii=False, indent=2))
