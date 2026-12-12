"""Observe public Django field and formset errors under each selected language."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil
import tempfile

import django
from django import forms
from django.conf import settings
from django.core.exceptions import ValidationError
from django.utils import translation

from .locale_format_reference import locale_tags


def cases():
    rows = [
        {"kind": k, "input": v} for k, v in (
            ("required", ""), ("integer", "book"), ("float", "many"), ("decimal", "amount"),
            ("date", "February 30"), ("time", "32:12"), ("datetime", "tomorrow afternoon"),
            ("duration", "forever"), ("duration", "1000000000 00:00:00"),
            ("uuid", "ticket"), ("json", "not json"), ("email", "missing-at"),
            ("url", "http://"), ("slug", "has spaces"), ("unicode_slug", "한국어 공백"),
            ("char", "a\x00b"), ("minimum", "-1"), ("maximum", "11"),
        )
    ]
    for n in (1, 2, 5, 11, 21, 22):
        rows.extend([
            {"kind": "length", "limit": n, "input": "도" * (n + 1)},
            {"kind": "digits", "digits": n, "places": 0, "input": "9" * (n + 1)},
            {"kind": "places", "digits": n + 3, "places": n, "input": "0." + "9" * (n + 1)},
            {"kind": "whole", "digits": n + 2, "places": 2, "input": "9" * (n + 1)},
            {"kind": "too_many", "limit": n}, {"kind": "too_few", "limit": n},
        ])
    return rows


def diagnostic(row):
    kind = row["kind"]
    if kind in ("too_many", "too_few"):
        maximum = kind == "too_many"
        number = row["limit"]
        cls = forms.formset_factory(forms.Form, extra=0, max_num=number if maximum else 100,
                                    min_num=0 if maximum else number, validate_min=True, validate_max=True)
        formset = cls({"form-TOTAL_FORMS": str(number + 1 if maximum else 0), "form-INITIAL_FORMS": "0"})
        error, = formset.non_form_errors().as_data()
        return error
    simple = {"required": forms.CharField, "integer": forms.IntegerField, "float": forms.FloatField,
              "decimal": forms.DecimalField, "date": forms.DateField, "time": forms.TimeField,
              "datetime": forms.DateTimeField, "duration": forms.DurationField, "uuid": forms.UUIDField,
              "json": forms.JSONField, "email": forms.EmailField, "url": forms.URLField,
              "slug": forms.SlugField, "char": forms.CharField}
    if kind in ("digits", "places", "whole"):
        field = forms.DecimalField(max_digits=row["digits"], decimal_places=row["places"])
    elif kind == "length":
        field = forms.CharField(max_length=row["limit"])
    elif kind == "unicode_slug":
        field = forms.SlugField(allow_unicode=True)
    elif kind in ("minimum", "maximum"):
        field = forms.IntegerField(min_value=0, max_value=10)
    else:
        field = simple[kind]()
    try:
        field.clean(row["input"])
    except ValidationError as e:
        first, = e.error_list
        return first
    raise ValueError(f"expected field rejection for {row}")


def observe():
    if django.get_version() != "6.1":
        raise ValueError("expected Django 6.1")
    settings.configure(USE_I18N=True, USE_TZ=True, TIME_ZONE="UTC", LANGUAGE_CODE="en", INSTALLED_APPS=[])
    django.setup()
    rows = cases()
    digests, samples = {}, {}
    for tag in sorted(set(locale_tags()) | {"en-us", "de-at", "fr-fr", "fr-ma", "qaa"}):
        strings = []
        with translation.override(tag):
            for row in rows:
                error = diagnostic(row)
                text, = error.messages
                strings.extend([error.code, text])
                if row.setdefault("code", error.code) != error.code:
                    raise ValueError("language changed a diagnostic code")
                if tag in ("en", "fr", "ko", "pl", "es") and row["kind"] in ("integer", "decimal", "date", "minimum", "required"):
                    samples.setdefault(tag, {})[row["kind"]] = text
        digests[tag] = hashlib.sha256("".join(v + "\n" for v in strings).encode()).hexdigest()
    return {"django": django.get_version(), "cases": rows, "sha256_by_language": digests, "samples": samples}


def observe_project():
    root = Path(__file__).resolve().parents[3] / "examples/localized/locale"
    tags = ("en", "fr-ca", "pl", "es")
    with tempfile.TemporaryDirectory() as work:
        files = {}
        for src in sorted(root.glob("*/LC_MESSAGES/validation.mo")):
            rel = src.relative_to(root)
            dest = Path(work) / rel.with_name("django.mo")
            dest.parent.mkdir(parents=True)
            shutil.copyfile(src, dest)
            files[str(rel)] = hashlib.sha256(src.read_bytes()).hexdigest()
        settings.configure(USE_I18N=True, LANGUAGE_CODE="en", INSTALLED_APPS=[],
                           LANGUAGES=[(tag, tag) for tag in tags], LOCALE_PATHS=[work])
        django.setup()
        field = forms.IntegerField(min_value=0, error_messages={"required": translation.gettext_lazy("Enter the number of books.")})
        rows = []
        for tag in tags:
            with translation.override(tag):
                for raw in ("", "book", "-1", "22"):
                    row = dict(locale=tag, input=raw)
                    try:
                        row["count"] = str(field.clean(raw))
                    except ValidationError as exc:
                        error, = exc.error_list
                        row["code"] = error.code
                        row["message"], = error.messages
                    rows.append(row)
        return {"django": django.get_version(), "catalog_sha256": files, "cases": rows}


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--project", action="store_true")
    args = parser.parse_args()
    print(json.dumps(observe_project() if args.project else observe(), ensure_ascii=False, indent=2))
