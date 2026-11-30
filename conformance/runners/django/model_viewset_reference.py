"""Observe Django REST Framework's public model router, actions and live SQLite rows."""
import hashlib
import inspect
import json
import platform
from pathlib import Path
from types import ModuleType


def observe():
    import django
    from django.conf import settings

    urlconf = ModuleType("godj_model_viewset_urls")
    settings.configure(SECRET_KEY="isolated-viewset-reference", ALLOWED_HOSTS=["testserver"],
                       INSTALLED_APPS=["django.contrib.contenttypes", "django.contrib.auth",
                                       "conformance.runners.django.article_api_fixture"],
                       DATABASES={"default": {"ENGINE": "django.db.backends.sqlite3", "NAME": ":memory:"}},
                       ROOT_URLCONF=urlconf, USE_TZ=True,
                       REST_FRAMEWORK={"UNAUTHENTICATED_USER": None})
    django.setup()
    import rest_framework
    from django.core.exceptions import ImproperlyConfigured
    from django.db import connection
    from django.urls import include, path, register_converter, resolve, reverse
    from rest_framework import permissions, serializers, viewsets
    from rest_framework.decorators import action
    from rest_framework.response import Response
    from rest_framework.routers import SimpleRouter
    from rest_framework.test import APIClient

    from .article_api_fixture.api import ArticleViewSet, NonNegativeInt64Converter
    from .article_api_fixture.models import Article

    class Articles(ArticleViewSet):
        # This reference isolates router behavior. The existing authenticated
        # Article scenarios exercise the model permission and CSRF contracts.
        permission_classes = (permissions.AllowAny,)

        @action(detail=False, methods=["get"])
        def published(self, request):
            return Response(list(self.get_queryset().filter(published=True).values_list("id", flat=True)))

        @action(detail=True, methods=["post"])
        def publish(self, request, pk=None):
            row = self.get_object()
            row.published = True
            row.save(update_fields=["published"])
            return Response(self.get_serializer(row).data)

        @action(detail=False, methods=["get"], permission_classes=[permissions.IsAdminUser])
        def staff(self, request):
            return Response([])

    register_converter(NonNegativeInt64Converter, "int64")
    router = SimpleRouter(use_regex_path=False)
    router.register("articles", Articles, basename="article")
    try:
        router.register("other", Articles, basename="article")
    except ImproperlyConfigured as error:
        duplicate = type(error).__name__
    else:
        raise AssertionError("SimpleRouter accepted a duplicate basename")
    urlconf.urlpatterns = [path("api/", include(router.urls))]
    with connection.schema_editor() as editor:
        editor.create_model(Article)
    routes = {}
    for name, detail in [("list", False), ("detail", True), ("published", False), ("publish", True), ("staff", False)]:
        url = reverse("article-" + name, kwargs={"pk": 1} if detail else {})
        match = resolve(url)
        routes[name] = {"url": url, "actions": dict(sorted(match.func.actions.items()))}

    client = APIClient()
    collection, detail = routes["list"]["url"], routes["detail"]["url"]
    observations = []

    def record(name, response):
        rows = list(Article.objects.order_by("id").values_list("id", "title", "published", "summary"))
        observations.append({"case": name, "status": response.status_code, "rows": rows})
        return response

    created = record("create", client.post(collection, {"title": "  draft  "}, format="json"))
    assert created.data["id"] == 1 and created.data["title"] == "draft"
    page = record("list", client.get(collection))
    assert page.data["count"] == 1 and page.data["results"][0]["id"] == 1
    record("retrieve", client.get(detail))
    record("patch", client.patch(detail, {"summary": "partial"}, format="json"))
    record("update", client.put(detail, {"title": "replaced"}, format="json"))
    record("detail_action", client.post(routes["publish"]["url"], {}, format="json"))
    published = record("collection_action", client.get(routes["published"]["url"]))
    assert published.data == [1]
    record("action_permission", client.get(routes["staff"]["url"]))
    record("invalid_filter", client.get(collection, {"published": "invalid"}))
    record("wrong_collection_method", client.delete(collection))
    record("wrong_detail_method", client.post(detail, {}, format="json"))
    head = record("head", client.head(detail))
    assert head.content == b""
    allowed = {slot: sorted(v.strip() for v in client.options(routes[slot]["url"])["Allow"].split(","))
               for slot in ("list", "detail", "published", "publish")}
    record("delete", client.delete(detail))
    record("deleted_detail", client.get(detail))
    connection.close()
    return {"python": platform.python_version(), "django": django.get_version(), "drf": rest_framework.VERSION,
            "source_sha256": {name: hashlib.sha256(Path(inspect.getfile(cls)).read_bytes()).hexdigest()
                              for name, cls in {"routers": SimpleRouter, "viewsets": viewsets.ModelViewSet,
                                                "serializers": serializers.ModelSerializer}.items()},
            "duplicate_basename": duplicate, "routes": routes, "allow": allowed, "observations": observations}


if __name__ == "__main__":
    print(json.dumps(observe(), indent=2, sort_keys=True))
