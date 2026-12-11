"""Record Django's named reader formats and independent public output (BSD-3-Clause)."""
import argparse
from datetime import date, datetime, time, timedelta
from hashlib import sha256
import json
from pathlib import Path
import re
from zipfile import ZipFile
from zoneinfo import ZoneInfo

import django
from django.conf import settings
from django.utils import dateformat, formats, translation

from .locale_format_reference import locale_tags

ROOT = Path(__file__).resolve().parents[3]
DATE_STYLES = ("DATE_FORMAT", "SHORT_DATE_FORMAT", "YEAR_MONTH_FORMAT", "MONTH_DAY_FORMAT")
INSTANT_STYLES = ("DATETIME_FORMAT", "SHORT_DATETIME_FORMAT")
DUE = "2026-12-12T04:30:05.123456Z"


def quoted(s):
    return json.dumps(s, ensure_ascii=False).replace("\u00a0", r"\u00a0").replace("\u202f", r"\u202f")


def array(items):
    return "{" + ", ".join(map(quoted, items)) + "}"


def runtime_table():
    words = [()]
    definitions = []
    groups = {}
    for tag in ["und", *locale_tags()]:
        with translation.override(tag):
            dates = [formats.get_format(k, lang=tag) for k in DATE_STYLES]
            clock = formats.get_format("TIME_FORMAT", lang=tag)
            instants = [formats.get_format(k, lang=tag) for k in INSTANT_STYLES]
            directives = set(re.findall(r"[A-Za-z]", re.sub(r"\\.", "", "".join([*dates, clock, *instants]))))
            unknown = directives - set("AEFGHMNPTYadghijlmn")
            if unknown:
                raise ValueError(f"unhandled character in {tag} presets: {unknown}")
            month_samples = [date(2026, m, 1) for m in range(1, 13)]
            week = [date(2026, 12, 6) + timedelta(days=i) for i in range(7)]  # Sunday first
            names = [
                tuple(dateformat.format(v, k) for v in month_samples) if k in directives else ()
                for k in ("F", "E", "M", "N")
            ]
            names.append(tuple(dateformat.format(v, "l") for v in week) if "l" in directives else ())
            names.append(tuple(dateformat.time_format(time(h), k) for k in ("a", "A", "P")
                               for h in (0, 12)) if directives & {"a", "A", "P"} else ())
            indices = []
            for row in names:
                if row not in words:
                    words.append(row)
                indices.append(str(words.index(row)))
            definition = ("{[4]string" + array(dates) + ", " + quoted(clock) + ", [2]string" + array(instants)
                          + ", displayNames{" + ", ".join(indices) + "}},")
            if definition not in definitions:
                definitions.append(definition)
            groups.setdefault(definitions.index(definition), []).append(tag)
    lines = ["// Code generated from Django " + django.get_version()
             + " by conformance/runners/django/locale_display_reference.py. DO NOT EDIT.",
             "", "package i18n", "", "var readerWords = [...][]string{"]
    lines += ["\t" + array(row) + "," for row in words]
    lines += ["}", "", "var readerRules = [...]displayRules{"]
    lines += ["\t" + row for row in definitions]
    lines += ["}", "", "func displayForTag(tag string) *displayRules {", "\tswitch tag {"]
    for i, tags in groups.items():
        # Index zero is the Django global default, including unknown languages.
        if i:
            lines += ["\tcase " + ", ".join(map(quoted, tags)) + ":", f"\t\treturn &readerRules[{i}]"]
    return "\n".join([*lines, "\t}", "\treturn &readerRules[0]", "}", ""])


def observations():
    # The expected output comes from Django's public formatting functions.
    dates = [date(2024, m, 16) for m in range(1, 13)]
    dates.extend([date(1, 1, 1), date(9999, 12, 31), date(2024, 2, 29), date(2026, 12, 11)])
    clocks = [time(h, m, 5, 123456) for h in (0, 1, 11, 12, 13, 23) for m in (0, 4, 59)]
    clock_cases = [("UTC", DUE), ("America/New_York", DUE), ("Asia/Seoul", DUE),
                   ("America/New_York", "2026-11-01T05:30:00.000000Z"),
                   ("America/New_York", "2026-11-01T06:30:00.000000Z"),
                   ("America/New_York", "2026-11-01T07:30:00.000000Z"),
                   ("Australia/Lord_Howe", "2024-04-06T15:15:00.000000Z"),
                   ("Europe/Paris", "1890-01-20T12:34:56.123456Z"),
                   ("Africa/Accra", "1800-02-24T12:00:00.000000Z")]
    zonefile = ROOT / "internal/zonerules/zoneinfo.zip"
    local = {}
    with ZipFile(zonefile) as archive:
        for name, raw in clock_cases:
            with archive.open(name) as stream:
                zone = ZoneInfo.from_file(stream, key=name)
            local[(name, raw)] = datetime.fromisoformat(raw).astimezone(zone)
    digests = {}
    desk = []
    for tag in sorted(set(locale_tags()) | {"en-us", "fr-fr", "de-at", "fr-ma", "qaa"}):
        with translation.override(tag):
            strings = [formats.date_format(v, k) for v in dates for k in DATE_STYLES]
            strings.extend(formats.time_format(v, "TIME_FORMAT") for v in clocks)
            for (name, raw), instant in local.items():
                for k in INSTANT_STYLES:
                    strings.append(formats.date_format(instant, k))
                if raw == DUE and tag in ("en", "fr-ca", "pl", "es"):
                    desk.append(dict(locale=tag, zone=name, utc=raw,
                                     html_time=datetime.fromisoformat(raw).isoformat(timespec="milliseconds").replace("+00:00", "Z"),
                                     text=formats.date_format(instant, "DATETIME_FORMAT"),
                                     offset=instant.isoformat()[-6:]))
            digests[tag] = sha256("".join(s + "\n" for s in strings).encode()).hexdigest()
    return {"django": django.get_version(), "zoneinfo_sha256": sha256(zonefile.read_bytes()).hexdigest(),
            "dates": [d.isoformat() for d in dates], "clocks": [c.isoformat() for c in clocks],
            "instants": [dict(zone=z, utc=v, offset=d.isoformat()[len(d.replace(tzinfo=None).isoformat()):])
                         for (z, v), d in local.items()], "sha256_by_locale": digests, "desk": desk}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("kind", choices=("data", "reference"))
    parser.add_argument("path", type=Path)
    args = parser.parse_args()
    settings.configure(USE_I18N=True, USE_TZ=True, TIME_ZONE="UTC", LANGUAGE_CODE="en", INSTALLED_APPS=[])
    django.setup()
    if django.get_version() != "6.1":
        raise ValueError("expected the pinned Django 6.1 reference")
    value = runtime_table() if args.kind == "data" else json.dumps(observations(), ensure_ascii=False, indent=2) + "\n"
    args.path.write_text(value, encoding="utf-8")
