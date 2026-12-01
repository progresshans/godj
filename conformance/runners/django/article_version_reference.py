"""Observe version selection, reversed URLs and paginated Article representations in DRF."""
import hashlib
import inspect
import json
import platform
from pathlib import Path
from types import ModuleType
from urllib.parse import parse_qsl, urlsplit


def link(raw):
    if raw is None:
        return None
    address = urlsplit(raw)
    return {"path": address.path, "query": dict(parse_qsl(address.query))}


def observe():
    import django
    from django.conf import settings

    urls = ModuleType("godj_versioned_articles")
    settings.configure(SECRET_KEY="local-version-reference", ROOT_URLCONF=urls, ALLOWED_HOSTS=["testserver"],
                       INSTALLED_APPS=["django.contrib.auth", "django.contrib.contenttypes",
                                       "conformance.runners.django.article_api_fixture"],
                       DATABASES={"default": {"ENGINE": "django.db.backends.sqlite3", "NAME": ":memory:"}},
                       USE_TZ=True, REST_FRAMEWORK={"UNAUTHENTICATED_USER": None})
    django.setup()
    from django.db import connection
    from django.urls import path
    from rest_framework import VERSION, permissions
    from rest_framework.reverse import reverse
    from rest_framework.test import APIClient
    from rest_framework.versioning import URLPathVersioning
    from .article_api_fixture.api import ArticleViewSet, FixedArticlePagination
    from .article_api_fixture.models import Article

    class Versions(URLPathVersioning):
        default_version = "v1"
        allowed_versions = ("v1", "v2")

    class Pages(FixedArticlePagination):
        def get_paginated_response(self, data):
            response = super().get_paginated_response(data)
            if self.request.version == "v2":
                response.data.update(page=self.page.number, page_size=self.page_size)
            return response

    class Articles(ArticleViewSet):
        permission_classes = (permissions.AllowAny,)
        pagination_class = Pages
        versioning_class = Versions

        def get_success_headers(self, data):
            route = "detail" if self.request.version else "legacy-detail"
            return {"Location": reverse(route, request=self.request, kwargs={"pk": data["id"]})}

    class Legacy(Articles):
        versioning_class = None

    collection = {"get": "list", "post": "create"}
    detail = {"get": "retrieve"}
    urls.urlpatterns = [
        path("api/articles/", Legacy.as_view(collection)), path("api/articles/<int:pk>/", Legacy.as_view(detail), name="legacy-detail"),
        path("api/<str:version>/articles/", Articles.as_view(collection)),
        path("api/<str:version>/articles/<int:pk>/", Articles.as_view(detail), name="detail"),
        path("select-default/", Articles.as_view(collection)),
    ]
    with connection.schema_editor() as editor:
        editor.create_model(Article)
    try:
        titles = ["version-sample-alpha", "version-sample-beta", "version-sample-gamma"]
        for title in titles:
            Article.objects.create(title=title)
        client = APIClient()
        cases = []
        for name, url in [("legacy", "/api/articles/"), ("v1", "/api/v1/articles/"), ("v2", "/api/v2/articles/")]:
            response = client.get(url, {"search": "version-sample"})
            first = response.data
            follow = client.get(first["next"]).data
            cases.append({"name": name, "url": url, "status": response.status_code,
                          "selection": response.renderer_context["request"].version,
                          "fields": sorted(first), "count": first["count"], "titles": [row["title"] for row in first["results"]],
                          "next": link(first["next"]), "previous_on_second": link(follow["previous"]),
                          "second_titles": [row["title"] for row in follow["results"]],
                          "first_page": first.get("page"), "second_page": follow.get("page"), "size": first.get("page_size")})
        default = client.get("/select-default/").renderer_context["request"]
        location = link(reverse("detail", request=default, kwargs={"pk": 1}))["path"]
        unknown = []
        for value in ("v3", "V1"):
            response = client.get(f"/api/{value}/articles/")
            unknown.append({"version": value, "status": response.status_code, "code": response.data["detail"].code})
        writes = []
        for version in ("v1", "v2"):
            response = client.post(f"/api/{version}/articles/", {"title": "created-" + version}, format="json")
            address = link(response["Location"])["path"]
            other = "v1" if version == "v2" else "v2"
            retrieved = client.get(f"/api/{other}/articles/{response.data['id']}/")
            writes.append({"version": version, "status": response.status_code, "location": address,
                           "id": response.data["id"], "other_status": retrieved.status_code, "title": retrieved.data["title"]})
        return {"python": platform.python_version(), "django": django.get_version(), "drf": VERSION,
                "source_sha256": {name: hashlib.sha256(Path(inspect.getfile(cls)).read_bytes()).hexdigest()
                                  for name, cls in {"versioning": URLPathVersioning, "reverse": reverse, "article": ArticleViewSet}.items()},
                "titles": titles, "default": {"version": default.version, "detail": location},
                "pages": cases, "unknown": unknown, "writes": writes}
    finally:
        connection.close()


if __name__ == "__main__":
    print(json.dumps(observe(), sort_keys=True, indent=2))
