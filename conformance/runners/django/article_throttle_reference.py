"""Observe account-scoped Article writes through DRF's public request pipeline."""
import hashlib
import inspect
import json
import platform
from pathlib import Path
from types import ModuleType


def observe():
    import django
    from django.conf import settings

    urls = ModuleType("godj_article_throttle_urls")
    settings.configure(SECRET_KEY="local-throttle-observation", ROOT_URLCONF=urls,
                       ALLOWED_HOSTS=["testserver"], USE_TZ=True,
                       INSTALLED_APPS=["django.contrib.auth", "django.contrib.contenttypes",
                                       "conformance.runners.django.article_api_fixture"],
                       DATABASES={"default": {"ENGINE": "django.db.backends.sqlite3", "NAME": ":memory:"}},
                       REST_FRAMEWORK={"UNAUTHENTICATED_USER": None})
    django.setup()
    from django.contrib.auth import get_user_model
    from django.db import connection
    from django.urls import path
    from rest_framework import VERSION, serializers
    from rest_framework.exceptions import Throttled
    from rest_framework.permissions import IsAdminUser
    from rest_framework.response import Response
    from rest_framework.test import APIClient
    from rest_framework.throttling import UserRateThrottle
    from rest_framework.views import APIView

    from .article_api_fixture.models import Article

    now_ms = 0

    class ArticleWrites(UserRateThrottle):
        scope = "article-creation"
        rate = "2/min"
        timer = staticmethod(lambda: now_ms / 1000)

    class ArticleInput(serializers.ModelSerializer):
        class Meta:
            model = Article
            fields = ("title",)

    class Create(APIView):
        throttle_classes = (ArticleWrites,)
        permission_classes = (IsAdminUser,)
        bulk = False

        def post(self, request):
            data = ArticleInput(data=request.data, many=self.bulk)
            data.is_valid(raise_exception=True)
            data.save()
            return Response(data.data, status=201)

    urls.urlpatterns = [path("api/articles/", Create.as_view()),
                        path("api/articles/bulk/", Create.as_view(bulk=True))]
    client = APIClient()
    user = get_user_model()
    actors = {"editor": user(pk=1, is_staff=True), "other": user(pk=2, is_staff=True),
              "denied": user(pk=1, is_staff=False)}
    with connection.schema_editor() as editor:
        editor.create_model(Article)
    cases = []
    try:
        for name, now_ms, actor, bulk, title in [
            ("permission_first", 10_000, "denied", False, "denied"),
            ("first", 10_000, "editor", False, "one"),
            ("bulk_second", 10_250, "editor", True, "two"),
            ("shared_limit", 11_100, "editor", False, "excess"),
            ("independent_account", 11_100, "other", True, "other"),
            ("fractional_retry", 69_999, "editor", True, "early"),
            ("first_expiry", 70_000, "editor", False, "three"),
            ("second_still_active", 70_000, "editor", True, "early"),
            ("invalid_input_charged", 70_250, "editor", True, ""),
            ("invalid_input_spent_slot", 70_250, "editor", False, "late"),
        ]:
            client.force_authenticate(user=actors[actor])
            value = {"title": title}
            route = "/api/articles/bulk/" if bulk else "/api/articles/"
            response = client.post(route, [value] if bulk else value, format="json")
            cases.append({"case": name, "at_ms": now_ms, "actor": actor, "path": route, "title": title,
                          "status": response.status_code, "retry_after": response.get("Retry-After"),
                          "code": response.data["detail"].code if response.status_code == 429 else None,
                          "rows": list(Article.objects.order_by("id").values_list("title", flat=True))})
    finally:
        connection.close()
    return {"python": platform.python_version(), "django": django.get_version(), "drf": VERSION,
            "source_sha256": {key: hashlib.sha256(Path(inspect.getfile(cls)).read_bytes()).hexdigest()
                              for key, cls in {"throttle": UserRateThrottle, "view": APIView,
                                               "exception": Throttled}.items()},
            "requests": 2, "period_seconds": 60, "cases": cases}


if __name__ == "__main__":
    print(json.dumps(observe(), sort_keys=True, indent=2))
