"""Observe stock captions in a mounted Django 6.1 Admin using genuine HTTP views."""
import json
from html.parser import HTMLParser

import django
from django.conf import settings


CAPTIONS = (
    "Add", "Administration", "Change", "Clear selection", "Delete", "Email",
    "Email address", "History", "Log out", "Order", "Password", "Save", "Search", "View", "Yes", "No", "Unknown",
)
LOCALES = ("en", "ko", "fr", "pl")
urlpatterns = []


class Controls(HTMLParser):
    """Read accessible button/link text and native submit values from HTML."""

    def __init__(self):
        super().__init__()
        self.language = ""
        self.labels = []
        self.tag = None
        self.parts = []

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "html":
            self.language = attrs["lang"]
        elif tag in ("a", "button"):
            self.tag = tag
            self.parts = []
        elif tag == "input" and attrs.get("type") == "submit":
            self.labels.append(attrs["value"])

    def handle_data(self, text):
        if self.tag:
            self.parts.append(text)

    def handle_endtag(self, tag):
        if tag == self.tag:
            self.labels.append(" ".join("".join(self.parts).split()))
            self.tag = None


def observe():
    if django.get_version() != "6.1":
        raise ValueError("expected Django 6.1")
    settings.configure(
        USE_I18N=True, USE_TZ=True, TIME_ZONE="UTC", LANGUAGE_CODE="en",
        LANGUAGES=[(tag, tag) for tag in LOCALES], ROOT_URLCONF=__name__, ALLOWED_HOSTS=["testserver"],
        SECRET_KEY="local-admin-observer", DATABASES={"default": {"ENGINE": "django.db.backends.sqlite3", "NAME": ":memory:"}},
        INSTALLED_APPS=["django.contrib.auth", "django.contrib.contenttypes", "django.contrib.sessions", "django.contrib.messages", "django.contrib.admin"],
        MIDDLEWARE=["django.contrib.sessions.middleware.SessionMiddleware", "django.middleware.locale.LocaleMiddleware",
                    "django.contrib.auth.middleware.AuthenticationMiddleware", "django.contrib.messages.middleware.MessageMiddleware"],
        TEMPLATES=[{"BACKEND": "django.template.backends.django.DjangoTemplates", "APP_DIRS": True,
                    "OPTIONS": {"context_processors": ["django.template.context_processors.request",
                                                       "django.contrib.auth.context_processors.auth",
                                                       "django.contrib.messages.context_processors.messages"]}}],
    )
    django.setup()
    from django import forms
    from django.contrib import admin
    from django.contrib.auth.models import Group, User
    from django.core.management import call_command
    from django.test import Client
    from django.urls import path, reverse
    from django.utils import translation

    urlpatterns.append(path("desk/", admin.site.urls))
    call_command("migrate", verbosity=0)
    user = User.objects.create_superuser("observer", password=None)
    record = Group.objects.create(name="Reader group")
    client = Client()
    client.force_login(user)
    urls = {
        "list": (reverse("admin:auth_group_changelist"), ["Log out", "Search"]),
        "change": (reverse("admin:auth_group_change", args=(record.pk,)), ["Log out", "Save", "History", "Delete"]),
    }
    rows = {}
    for tag in LOCALES:
        with translation.override(tag):
            stock = {key: translation.gettext(key) for key in CAPTIONS}
            boolean_options = [[value, str(label)] for value, label in forms.NullBooleanField().widget.choices]
        pages = {}
        for screen, (url, required) in urls.items():
            response = client.get(url, headers={"accept-language": tag})
            page = Controls()
            page.feed(response.content.decode(response.charset))
            if response.status_code != 200 or page.language != tag or response.headers["Content-Language"] != tag:
                raise ValueError(f"unexpected Django Admin response for {tag}/{screen}")
            if not all(stock[label] in page.labels for label in required):
                raise ValueError(f"missing visible Django controls for {tag}/{screen}: {page.labels}")
            pages[screen] = {label: stock[label] for label in required}
        rows[tag] = {"stock": stock, "controls": pages, "boolean_options": boolean_options}
    return {"django": django.get_version(), "languages": rows}


if __name__ == "__main__":
    print(json.dumps(observe(), ensure_ascii=False, indent=2))
