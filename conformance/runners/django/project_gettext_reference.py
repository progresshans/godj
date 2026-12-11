"""Observe public Django gettext calls on the compiled library-desk catalogs."""

import argparse
import gettext
import hashlib
import json
from pathlib import Path
import shutil
import tempfile

import django
from django.conf import settings
from django.utils import translation

ROOT = Path(__file__).resolve().parents[3]
LOCALES = ROOT / "examples/localized/locale"
TAGS = ("en", "es", "fr-ca", "pl")
COUNTS = (0, 1, 2, 5, 12, 22, 25, 9007199254740993, 9223372036854775807)


def observe():
    with tempfile.TemporaryDirectory() as temporary:
        localedir = Path(temporary)
        hashes = {}
        # Django's public translation functions open the django domain. Present
        # the exact project MO bytes under that name without rewriting them.
        for src in sorted(LOCALES.glob("*/LC_MESSAGES/library.mo")):
            name = src.relative_to(LOCALES)
            dest = localedir / name.with_name("django.mo")
            dest.parent.mkdir(parents=True)
            shutil.copyfile(src, dest)
            hashes[str(name)] = hashlib.sha256(src.read_bytes()).hexdigest()
        settings.configure(
            USE_I18N=True,
            LANGUAGE_CODE="en",
            INSTALLED_APPS=[],
            LANGUAGES=[(tag, tag) for tag in TAGS],
            LOCALE_PATHS=[str(localedir)],
        )
        django.setup()
        cases = []
        for tag in TAGS:
            with translation.override(tag):
                for count in COUNTS:
                    cases.append(
                        {
                            "locale": tag,
                            "count": str(count),
                            "title": translation.gettext("Library desk"),
                            "due_label": translation.gettext("Return by"),
                            "action": translation.pgettext("catalog action", "Open"),
                            "state": translation.pgettext("catalog state", "Open"),
                            "books": translation.ngettext("book", "books", count),
                            "reserved": translation.npgettext("reserved", "book", "books", count),
                            "missing_context": translation.pgettext("absent context", "Open"),
                            "missing_plural_context": translation.npgettext(
                                "absent context", "book", "books", count
                            ),
                            "missing_plural": translation.ngettext("spare copy", "spare copies", count),
                        }
                    )
        return {"django": django.get_version(), "domain": "library", "mo_sha256": hashes, "cases": cases}


def observe_rules():
    counts = (
        -9223372036854775808,
        -21,
        -8,
        -1,
        0,
        1,
        2,
        3,
        4,
        5,
        11,
        12,
        19,
        20,
        21,
        22,
        99,
        100,
        101,
        102,
        1000000,
        9007199254740993,
        9223372036854775807,
    )
    core = Path(django.__file__).parent / "conf/locale"
    rules = {}
    for path in sorted(core.glob("*/LC_MESSAGES/django.mo")):
        with path.open("rb") as f:
            catalog = gettext.GNUTranslations(f)
        rule = catalog.info().get("plural-forms", "nplurals=2; plural=(n != 1);")
        expected = [catalog.plural(n) for n in counts]
        row = rules.setdefault(rule, {"rule": rule, "locales": [], "expected": expected})
        if row["expected"] != expected:
            raise ValueError("different observations for one plural formula")
        row["locales"].append(path.parents[1].name)
    # Additional valid formulas exercise arithmetic and short-circuiting at
    # both int64 boundaries. CPython compiles these with its gettext parser.
    custom = []
    for size, expr in (
        (3, "(n * n + 2 * n + 1) % 3"),
        (2, "n == 0 || 100 / n - 1 > 3"),
        (2, "!(n % 3) ? 0 : 1"),
        (3, "n == 0 ? 0 : (0 - n) / 3 % 3"),
    ):
        decide = gettext.c2py(expr)
        custom.append({"rule": f"nplurals={size}; plural={expr};", "expected": [decide(n) for n in counts]})
    return {
        "django": django.get_version(),
        "counts": [str(n) for n in counts],
        "installed": list(rules.values()),
        "additional": custom,
    }


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--plural-rules", action="store_true")
    args = parser.parse_args()
    print(json.dumps(observe_rules() if args.plural_rules else observe(), ensure_ascii=False, indent=2))
