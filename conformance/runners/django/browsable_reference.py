"""Observe DRF's browsable list/create forms and write admission (BSD-3-Clause)."""
from html.parser import HTMLParser
import hashlib
import inspect
import json
from pathlib import Path
import platform

import django
from django.conf import settings


class ResourceForms(HTMLParser):
    def __init__(self, path):
        super().__init__()
        self.path = path
        self.methods = set()

    def handle_starttag(self, tag, attrs):
        fields = dict(attrs)
        if tag == "form" and fields.get("action") == self.path:
            self.methods.add(fields.get("method", "get").upper())


def observe():
    settings.configure(
        SECRET_KEY="disposable-browsable-reference", ROOT_URLCONF=__name__, ALLOWED_HOSTS=["testserver"],
        INSTALLED_APPS=["django.contrib.contenttypes", "django.contrib.auth", "django.contrib.sessions", "rest_framework"],
        DATABASES={"default": {"ENGINE": "django.db.backends.sqlite3", "NAME": ":memory:"}},
        MIDDLEWARE=["django.contrib.sessions.middleware.SessionMiddleware", "django.contrib.auth.middleware.AuthenticationMiddleware",
                    "django.middleware.csrf.CsrfViewMiddleware"],
        TEMPLATES=[{"BACKEND": "django.template.backends.django.DjangoTemplates", "APP_DIRS": True}],
        PASSWORD_HASHERS=["django.contrib.auth.hashers.MD5PasswordHasher"], STATIC_URL="/static/", USE_TZ=True,
    )
    django.setup()
    import rest_framework
    from django.contrib.auth.models import Group, Permission, User
    from django.core.management import call_command
    from django.http import JsonResponse
    from django.middleware.csrf import get_token
    from django.urls import path
    from rest_framework import generics, permissions, serializers
    from rest_framework.authentication import SessionAuthentication
    from rest_framework.renderers import BrowsableAPIRenderer, JSONRenderer
    from rest_framework.test import APIClient

    class GroupSerializer(serializers.ModelSerializer):
        class Meta:
            model = Group
            fields = ["id", "name"]

    class Access(permissions.BasePermission):
        def has_permission(self, request, view):
            grant = "auth.view_group" if request.method in permissions.SAFE_METHODS else "auth.add_group"
            return request.user.is_authenticated and request.user.has_perm(grant)

    class Groups(generics.ListCreateAPIView):
        queryset = Group.objects.order_by("pk")
        serializer_class = GroupSerializer
        authentication_classes = [SessionAuthentication]
        permission_classes = [Access]
        renderer_classes = [JSONRenderer, BrowsableAPIRenderer]

    global urlpatterns
    resource = "/groups/"
    urlpatterns = [path("groups/", Groups.as_view()), path("csrf/", lambda request: JsonResponse({"token": get_token(request)}))]
    call_command("migrate", verbosity=0, interactive=False)
    result = {}
    for role in ("reader", "editor"):
        user = User.objects.create_user(username=role, password="fixture-password")
        grants = ["view_group"] + (["add_group"] if role == "editor" else [])
        user.user_permissions.add(*Permission.objects.filter(content_type__app_label="auth", codename__in=grants))
        client = APIClient(enforce_csrf_checks=True)
        if not client.login(username=role, password="fixture-password"):
            raise ValueError("reference login failed")
        html = client.get(resource, HTTP_ACCEPT="text/html")
        forms = ResourceForms(resource)
        forms.feed(html.content.decode("utf-8"))
        token = client.get("/csrf/").json()["token"]
        missing = client.post(resource, {"name": "missing"}, format="json")
        write = client.post(resource, {"name": role + " group"}, format="json", HTTP_X_CSRFTOKEN=token)
        result[role] = {"html": html.status_code, "can_submit_post": "POST" in forms.methods,
                        "without_csrf": missing.status_code, "with_csrf": write.status_code}
    guest = APIClient().get(resource, HTTP_ACCEPT="application/json")
    return {"python": platform.python_version(), "django": django.get_version(), "drf": rest_framework.VERSION,
            "source_sha256": {name: hashlib.sha256(Path(inspect.getfile(owner)).read_bytes()).hexdigest()
                              for name, owner in {"renderers": BrowsableAPIRenderer, "authentication": SessionAuthentication,
                                                  "permissions": permissions.BasePermission}.items()},
            "anonymous_status": guest.status_code, "roles": result, "stored": list(Group.objects.values_list("name", flat=True))}


if __name__ == "__main__":
    print(json.dumps(observe(), indent=2, sort_keys=True))
