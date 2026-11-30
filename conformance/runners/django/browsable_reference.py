"""Observe DRF's browsable list/create forms and write admission (BSD-3-Clause)."""
import argparse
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


def observe(*, object_scope=False):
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
    if object_scope:
        # Membership supplies the queryset boundary. Both rows exist in the
        # same SQLite database and the signed-in account has model permissions.
        class Membership:
            serializer_class = GroupSerializer
            renderer_classes = [JSONRenderer, BrowsableAPIRenderer]
            authentication_classes = [SessionAuthentication]
            permission_classes = [permissions.DjangoModelPermissions]

            def get_queryset(self):
                return self.request.user.groups.order_by("pk")

        class VisibleGroups(Membership, generics.ListAPIView):
            pass

        class VisibleGroup(Membership, generics.RetrieveUpdateAPIView):
            pass

        urlpatterns = [path("groups/", VisibleGroups.as_view()), path("groups/<int:pk>/", VisibleGroup.as_view()),
                       path("csrf/", lambda request: JsonResponse({"token": get_token(request)}))]
        own, outside = Group.objects.create(name="Selected"), Group.objects.create(name="Outside")
        user = User.objects.create_user(username="operator", password="fixture-password")
        user.groups.add(own)
        user.user_permissions.add(*Permission.objects.filter(content_type__app_label="auth", codename__in=["view_group", "change_group"]))
        client = APIClient(enforce_csrf_checks=True)
        if not client.login(username="operator", password="fixture-password"):
            raise ValueError("scoped reference login failed")
        selected_path, outside_path = (f"/groups/{group.pk}/" for group in (own, outside))
        token = client.get("/csrf/").json()["token"]
        listed = client.get(resource)
        selected = client.get(selected_path)
        missing_token = client.patch(selected_path, {"name": "Missing token"}, format="json")
        rejected = client.patch(outside_path, {"name": "Candidate name"}, format="json", HTTP_X_CSRFTOKEN=token)
        changed = client.patch(selected_path, {"name": "Renamed"}, format="json", HTTP_X_CSRFTOKEN=token)
        return {"python": platform.python_version(), "django": django.get_version(), "drf": rest_framework.VERSION,
                "source_sha256": {name: hashlib.sha256(Path(inspect.getfile(owner)).read_bytes()).hexdigest()
                                  for name, owner in {"generic_views": generics.GenericAPIView, "model_permissions": permissions.DjangoModelPermissions,
                                                      "authentication": SessionAuthentication, "renderers": BrowsableAPIRenderer}.items()},
                "list": listed.status_code, "visible": [row["name"] for row in listed.json()],
                "selected_get": selected.status_code, "selected_name": selected.json()["name"],
                "outside_get": client.get(outside_path).status_code, "outside_patch": rejected.status_code,
                "selected_html": client.get(selected_path, HTTP_ACCEPT="text/html").status_code,
                "outside_html": client.get(outside_path, HTTP_ACCEPT="text/html").status_code,
                "missing_csrf": missing_token.status_code, "selected_patch": changed.status_code,
                "stored": list(Group.objects.order_by("pk").values_list("name", flat=True))}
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
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--object-scope", action="store_true")
    print(json.dumps(observe(object_scope=parser.parse_args().object_scope), indent=2, sort_keys=True))
