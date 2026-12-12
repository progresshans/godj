"""Reproduce GoDj's form-format data from the pinned public Django settings."""
import argparse
from collections import defaultdict
from datetime import date, datetime, time, timezone
from decimal import Decimal
from functools import partial
import json
import struct
from pathlib import Path

import django
from django import forms
from django.conf import global_settings, settings
from django.core.exceptions import ValidationError
from django.test import override_settings
from django.utils import formats, translation


def locale_tags():
    directory = Path(django.__file__).parent / "conf" / "locale"
    tags = {code for code, _ in global_settings.LANGUAGES}
    tags.update(p.parent.name.replace("_", "-").lower() for p in directory.glob("*/formats.py"))
    return sorted(tags)


def format_table():
    fields = ("DECIMAL_SEPARATOR", "THOUSAND_SEPARATOR", "NUMBER_GROUPING",
              "DATE_INPUT_FORMATS", "TIME_INPUT_FORMATS", "DATETIME_INPUT_FORMATS")
    layouts, profiles = [], []
    regions = defaultdict(list)
    for tag in ["und", *locale_tags()]:
        decimal, separator, group, *patterns = (formats.get_format(k, lang=tag) for k in fields)
        indices = []
        for entries in patterns:
            if entries not in layouts:
                layouts.append(entries)
            indices.append(layouts.index(entries))
        profile = (decimal, separator, group, *indices)
        if profile not in profiles:
            profiles.append(profile)
        if tag != "und":
            regions[profiles.index(profile)].append(tag)
    def q(value):
        return json.dumps(value, ensure_ascii=False).replace("\u00a0", r"\u00a0")
    lines = [
        "// Code generated from Django " + django.get_version() +
        " by conformance/runners/django/locale_format_reference.py. DO NOT EDIT.",
        "", "package i18n", "", "var inputFormats = [...][]string{",
    ]
    for row in layouts:
        lines.append("\t{" + ", ".join(map(q, row)) + "},")
    lines += ["}", "", "var regionalRules = [...]formatRules{"]
    for decimal, separator, group, date, clock, stamp in profiles:
        lines.append(f"\t{{{q(decimal)}, {q(separator)}, {group}, inputFormats[{date}], "
                     f"inputFormats[{clock}], inputFormats[{stamp}]}},")
    lines += ["}", "", "func rulesForTag(tag string) *formatRules {", "\tswitch tag {"]
    for idx, tags in sorted(regions.items()):
        lines += ["\tcase " + ", ".join(map(q, tags)) + ":", f"\t\treturn &regionalRules[{idx}]"]
    lines += ["\t}", "\treturn nil", "}", ""]
    return "\n".join(lines)


def observe_forms():
    tags = sorted(set(locale_tags()) | {"en-us", "fr-fr", "de-at", "fr-ma", "qaa"})
    stamp = datetime(2026, 12, 11, 15, 4, 5, 123456)
    numbers = ("", ".", ",", " ", "0", "-0.0", "1234,50", "1 234,50", "1\u00a0234,50",
               "1\u202f234,50", "1.234", "1.25", "1.234,50", "1,234.50", "1,2,3",
               "5.1234", "+12,50e2", "1_234", "١٢", "nan", "inf", "9007199254740993",
               "-9223372036854775808", "9223372036854775808", "12.1234567")
    cases = {
        "date": {"", " ", "11/12/2026", "02/29/2025", "29/02/2024", "01/02/68", "01/02/69",
                 "2026-12-11", "1.2.0001", "Friday, 11 December 2026", "2026年12月11日",
                 "Dec 11, 2026", "11 décembre 2026", "２０２６-12-1", "2026-13-12"},
        "time": {"", " ", "18:04", "8:3:2.000001", "24:00", "15:04:60", "12:34:56,123",
                 "15:04:05.1234567", "15:04Z", "07.08"},
        "datetime": {"", " ", "11/12/2026 15:04", "2026-12-11T15:04:05.123456+01:00",
                     "2026-12-11", "20261211T150405", "2026-W50-5T15:04:05",
                     "2026-13-12", "11/12/26 15:04", "2026-12-11T24:00"},
    }
    for kind in ("date", "time", "datetime"):
        layouts = {layout for tag in tags for layout in formats.get_format(kind.upper()+"_INPUT_FORMATS", lang=tag)}
        cases[kind].update(stamp.strftime(layout) for layout in layouts if "%n" not in layout)
    for name in ("integer", "float", "decimal"):
        cases[name] = set(numbers)
    constructors = {
        "date": forms.DateField, "time": forms.TimeField, "datetime": forms.DateTimeField,
        "integer": partial(forms.IntegerField, min_value=-(2**63), max_value=2**63-1),
        "float": forms.FloatField, "decimal": partial(forms.DecimalField, max_digits=24, decimal_places=6),
    }
    categories = {}
    for kind, raw_inputs in cases.items():
        inputs = sorted(raw_inputs)
        vectors = defaultdict(list)
        for grouped in (False, True) if kind in ("integer", "float", "decimal") else (False,):
            by_result = defaultdict(list)
            for tag in tags:
                with translation.override(tag), override_settings(USE_THOUSAND_SEPARATOR=grouped):
                    field = constructors[kind](localize=True)
                    result = []
                    for raw in inputs:
                        try:
                            value = field.clean(raw)
                            if kind == "datetime":
                                output = value.astimezone(timezone.utc).isoformat(timespec="microseconds").replace("+00:00", "Z")
                            elif kind == "time":
                                output = value.isoformat(timespec="microseconds")
                            elif kind == "float":
                                output = struct.pack(">d", value).hex()
                            elif kind == "decimal":
                                output = format(value, "f")
                                if "." in output:
                                    output = output.rstrip("0").rstrip(".")
                            else:
                                output = str(value)
                        except ValidationError as exc:
                            output = "!" + exc.error_list[0].code
                        result.append(output)
                    by_result[tuple(result)].append(tag)
            for result, languages in by_result.items():
                vectors[result].append({"grouped": grouped, "tags": languages})
        categories[kind] = {"inputs": inputs, "results": [{"scopes": scopes, "values": values}
                                              for values, scopes in vectors.items()]}
    display = defaultdict(list)
    for tag in tags:
        for use in (False, True):
            with translation.override(tag), override_settings(USE_THOUSAND_SEPARATOR=use):
                numbers = [Decimal("9007199254740993.10"), 9223372036854775807, 1234.5,
                           1000000.0, 1e16, 1e200, 1e-201, -0.0]
                outputs = tuple(formats.localize_input(v) for v in
                                [date(2026, 12, 11), time(15, 4), datetime(2026, 12, 11, 15, 4), *numbers])
                display[(use, outputs)].append(tag)
    return {"django": django.get_version(), "locales": tags, "fields": categories,
            "display": [{"grouped": group, "tags": tags, "values": values}
                        for (group, values), tags in display.items()]}


def form_document(observations):
    """Keep each language group and its ordered outcomes together for review."""
    def encode(value):
        return json.dumps(value, ensure_ascii=False)

    lines = ['{', '  "django": ' + encode(observations["django"]) + ',',
             '  "locales": ' + encode(observations["locales"]) + ',', '  "fields": {']
    kinds = []
    for name, suite in observations["fields"].items():
        results = ",\n".join("        " + encode(row) for row in suite["results"])
        kinds.append("    " + encode(name) + ": {\n      " + '"inputs": ' + encode(suite["inputs"]) +
                     ',\n      "results": [\n' + results + "\n      ]\n    }")
    lines.extend([",\n".join(kinds), '  },', '  "display": [',
                  ",\n".join("    " + encode(row) for row in observations["display"]), "  ]", "}", ""])
    return "\n".join(lines)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("kind", choices=("data", "forms"))
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    settings.configure(USE_I18N=True, USE_TZ=True, TIME_ZONE="UTC", LANGUAGE_CODE="en", INSTALLED_APPS=[])
    django.setup()
    output = format_table() if args.kind == "data" else form_document(observe_forms())
    args.output.write_text(output, encoding="utf-8")
