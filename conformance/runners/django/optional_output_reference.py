"""Observe response field presence with public DRF 3.18 APIs (BSD-3-Clause)."""
import hashlib
import inspect
import json
import platform
from pathlib import Path

import django
from django.conf import settings


def observe():
    settings.configure(SECRET_KEY="local-serializer-reference", INSTALLED_APPS=[], USE_TZ=True)
    django.setup()
    import rest_framework
    from rest_framework import serializers
    from rest_framework.renderers import JSONRenderer

    class Summary(serializers.Serializer):
        note = serializers.ReadOnlyField()
        id = serializers.IntegerField(read_only=True)
        open = serializers.ReadOnlyField()

    maximum = 2**63 - 1
    cases = {
        "absent": {"id": maximum},
        "null_and_false": {"id": maximum, "note": None, "open": False},
        "empty_and_false": {"id": maximum, "note": "", "open": False},
    }
    renderer = JSONRenderer()
    return {
        "django": django.get_version(),
        "drf": rest_framework.VERSION,
        "python": platform.python_version(),
        "source_sha256": {name: hashlib.sha256(Path(inspect.getfile(symbol)).read_bytes()).hexdigest()
                          for name, symbol in {"fields": serializers.ReadOnlyField,
                                               "serializers": serializers.Serializer, "renderers": JSONRenderer}.items()},
        "wire": {name: renderer.render(Summary(instance=value).data).decode("utf-8") for name, value in cases.items()},
    }


if __name__ == "__main__":
    print(json.dumps(observe(), indent=2, sort_keys=True))
