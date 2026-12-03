"""Observe ordered locmem template loaders in Django 6.1 (BSD-3-Clause)."""
import hashlib
import inspect
import json
from pathlib import Path
import platform

import django
from django.template import Context, Engine, TemplateDoesNotExist, TemplateSyntaxError, engine, loader_tags
from django.template.loaders import base, locmem


def observe(*, reverse=False):
    base_page = "[{% block content %}base{% endblock %}]"
    child = '{% extends "base" %}{% block content %}{{ label }}{% endblock %}'
    include = 'start:{% include "part" %}'
    inputs = [
        ("first_wins", "part", [{"part": "project"}, {"part": "application"}, {"part": "default"}]),
        ("reverse_priority", "part", [{"part": "default"}, {"part": "project"}]),
        ("empty_file_shadows", "part", [{"part": ""}, {"part": "default"}]),
        ("later_name", "third", [{}, {"unrelated": "first"}, {"third": "last"}]),
        ("include_from_first", "page", [{"part": "{{ label }}"}, {"page": include, "part": "default"}]),
        ("include_from_later", "page", [{"page": include}, {"part": "{{ label }}"}]),
        ("distinct_parent", "page", [{"page": child}, {"base": base_page}]),
        ("invalid_shadowed", "part", [{"part": "project"}, {"part": "{% unknown_tag %}"}]),
        ("invalid_first", "part", [{"part": "line one\n{% unknown_tag %}"}, {"part": "valid"}]),
        ("missing_include", "page", [{}, {"page": include}]),
        ("missing_name", "none", [{"page": "exists"}, {}]),
        ("same_name_parent", "base", [{"base": child}, {"base": base_page}]),
    ]
    rows = {}
    for name, target, layers in reversed(inputs) if reverse else inputs:
        environment = Engine(loaders=[("django.template.loaders.locmem.Loader", source) for source in layers])
        case = {"target": target, "sources": layers}
        try:
            template = environment.get_template(target)
            case["origin"] = environment.template_loaders.index(template.origin.loader) + 1
            case["output"] = template.render(Context({"label": "R&D"}, use_l10n=False, use_tz=False))
        except (TemplateDoesNotExist, TemplateSyntaxError) as error:
            case["error"] = type(error).__name__
        rows[name] = case
    return {"django": django.get_version(), "python": platform.python_version(), "cases": rows,
            "sources": {m.__name__: hashlib.sha256(Path(inspect.getfile(m)).read_bytes()).hexdigest()
                        for m in (base, locmem, engine, loader_tags)}}


if __name__ == "__main__":
    print(json.dumps(observe(), ensure_ascii=False, indent=2))
