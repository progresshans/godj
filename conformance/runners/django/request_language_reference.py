"""Observe Django 6.1 LocaleMiddleware in an isolated Django process."""
import gettext
import hashlib
import json
from pathlib import Path

import django
from django.conf import settings
from django.http import JsonResponse
from django.middleware import locale
from django.test import Client
from django.urls import path
from django.utils import translation
from django.utils.translation import trans_real

ROOT = Path(__file__).resolve().parents[3]
SUPPORTED = ["en", "ko", "fr", "pt-br", "zh-hans", "zh-hant", "zh"]
CASES = [
    ("default", [], ""),
    ("regional", ["ko-KR, en;q=0.5"], ""),
    ("weighted", ["ko;q=0.2, fr;q=0.9"], ""),
    ("equal_priority", ["fr;q=0.9", "ko;q=0.9"], ""),
    ("generic", ["fr-CA"], ""),
    ("specific_variant", ["pt-AO"], ""),
    ("traditional", ["zh-TW"], ""),
    ("simplified", ["zh-SG"], ""),
    ("unsupported", ["ja, xx"], ""),
    ("unknown_then_supported", ["zz,fr"], ""),
    ("cookie_first", ["fr"], "ko"),
    ("cookie_variant", ["fr"], "ko-KR"),
    ("unknown_cookie", ["ko"], "ja"),
    ("invalid_cookie", ["fr"], "../ko"),
    ("long_cookie_variant", ["fr"], "ko-" + "x" * 501),
    ("oversized_cookie", ["fr"], "x" * 501),
    ("wildcard", ["*;q=1,ko;q=0.9"], ""),
    ("wildcard_lower", ["*;q=0.2,ko;q=0.9"], ""),
    ("zero_last", ["ko;q=0"], ""),
    ("invalid_weight", ["ko;q=1.001,fr"], ""),
    ("invalid_precision", ["fr,ko;q=0.1234"], ""),
    ("bounded_last_range", ["ko," + "x" * 501], ""),
    ("oversized_first_range", ["x" * 501 + ",ko"], ""),
    ("explicit_response", ["ko"], ""),
]


def view(request):
    lang = request.LANGUAGE_CODE
    messages = gettext.translation("account", ROOT / "identity/account/locale", languages=[lang], fallback=True)
    response = JsonResponse({"language": lang, "sign_in": messages.gettext("Sign in"),
                             "required": messages.gettext("This field is required."),
                             "missing": messages.gettext("Project label 100%")})
    response["Vary"] = "Origin"
    if request.path == "/fixed/":
        response["Content-Language"] = "de"
    return response


urlpatterns = [path("account/", view), path("fixed/", view)]


def observe():
    if django.get_version() != "6.1":
        raise RuntimeError("expected Django 6.1")
    settings.configure(SECRET_KEY="locale-compatibility-test", ROOT_URLCONF=__name__,
                       LANGUAGES=[(s, s) for s in SUPPORTED], LANGUAGE_CODE="en",
                       INSTALLED_APPS=[], MIDDLEWARE=["django.middleware.locale.LocaleMiddleware"],
                       USE_I18N=True, ALLOWED_HOSTS=["testserver"])
    django.setup()
    cases = []
    for name, header, cookie in CASES:
        client = Client()
        if cookie:
            client.cookies[settings.LANGUAGE_COOKIE_NAME] = cookie
        url = "/fixed/" if name == "explicit_response" else "/account/"
        with translation.override(None):
            response = client.get(url, headers={"Accept-Language": ",".join(header)})
        if response.status_code != 200:
            raise ValueError((name, response.status_code))
        cases.append({"name": name, "header": header, "cookie": cookie, **response.json(),
                      "content_language": response["Content-Language"],
                      "vary": [v.strip() for v in response["Vary"].split(",")]})
    return {"django": django.get_version(), "supported": SUPPORTED,
            "sources": {m.__name__: hashlib.sha256(Path(m.__file__).read_bytes()).hexdigest()
                        for m in (locale, trans_real)}, "cases": cases}


if __name__ == "__main__":
    print(json.dumps(observe(), ensure_ascii=False, indent=2))
