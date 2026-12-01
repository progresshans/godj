"""Read the built-in libraries registered by Django's template engine (BSD-3-Clause)."""
import hashlib
import importlib
import inspect
import json
from pathlib import Path
import platform

import django
from django.template import Engine


def observe():
    engine = Engine()
    libraries = {}
    for name, library in zip(engine.builtins, engine.template_builtins, strict=True):
        source = Path(inspect.getfile(importlib.import_module(name)))
        libraries[name] = {
            "tags": sorted(library.tags),
            "filters": sorted(library.filters),
            "source_sha256": hashlib.sha256(source.read_bytes()).hexdigest(),
        }
    return {"django": django.get_version(), "python": platform.python_version(), "libraries": libraries}


if __name__ == "__main__":
    print(json.dumps(observe(), indent=2, ensure_ascii=False))
