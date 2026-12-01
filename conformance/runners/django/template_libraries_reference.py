"""Observe named libraries and compiled filter scope in Django 6.1 (BSD-3-Clause)."""
import hashlib
import inspect
import json
from pathlib import Path
import platform

import django
from django import template
from django.template import TemplateSyntaxError, VariableDoesNotExist, base, defaulttags, library, loader_tags
from django.utils.html import format_html
from django.utils.safestring import mark_safe


register = template.Library()


@register.filter
def echo(value):
    return value


@register.filter
def pair(value, arg):
    return f"{value}/{arg}"


@register.filter
def suffix(value, suffix="!"):
    return f"{value}{suffix}"


@register.filter
def argument(value, arg):
    return arg


@register.filter
def argument_kind(value, arg=...):
    if arg is ...:
        return "omitted"
    return kind(arg)


@register.filter(name="lower")
def local_lower(value):
    return "local"


@register.filter
def kind(value):
    if value is None:
        return "none"
    if value == "":
        return "empty"
    if isinstance(value, list):
        return "list"
    return "value"


@register.filter
def badge(value):
    return format_html("<em>{}</em>", value)


@register.filter
def plain(value):
    return f"text {value}"


@register.filter
def failure(value):
    raise ValueError("private filter detail")


def observe():
    values = {"text": "A&B", "punctuation": "?", "words": ["One", "Two"], "trusted": "<b>Staff</b>", "nil": None}
    rendered = values | {"trusted": mark_safe(values["trusted"])}
    single = {
        "whole": "{% load sample.display %}{{ text|suffix }}",
        "selective": "{% load pair suffix from sample.display %}{{ text|pair:punctuation|suffix:'+' }}",
        "optional_present": "{% load suffix from sample.display %}{{ text|suffix:punctuation }}",
        "optional_missing_and_null": "{% load sample.display %}{{ text|argument_kind }}:{{ text|argument_kind:nil }}",
        "bound_missing_argument": "{% load sample.display %}{% with missing=absent %}{{ text|argument_kind:missing }}{% endwith %}",
        "explicit_null": "{% load kind from sample.display %}{{ nil|kind }}",
        "missing_output": "{% load kind from sample.display %}{{ absent|kind }}",
        "missing_condition": "{% load kind from sample.display %}{% if absent|kind %}yes{% else %}no{% endif %}",
        "closed_list": "{% load echo kind from sample.display %}{{ words|kind }}:{% for item in words|echo %}{{ item }}{% endfor %}",
        "lexical_override": "{{ text|lower }}:{% load sample.display %}{{ text|lower }}:{% load lower from standard %}{{ text|lower }}",
        "whole_last": "{% load standard sample.display %}{{ text|lower }}",
        "duplicate_load": "{% load sample.display sample.display %}{{ text|lower }}",
        "load_in_false_branch": "{% if nil %}{% load suffix from sample.display %}{% endif %}{{ text|suffix }}",
        "empty_load": "{% load %}ok",
        "only_selected": "{% load echo from sample.display %}{{ text|suffix }}",
        "used_before_load": "{{ text|suffix }}{% load sample.display %}",
        "unknown_library": "{% load missing.library %}",
        "unknown_member": "{% load suffix unknown from sample.display %}",
        "quoted_library": "{% load 'sample.display' %}",
        "required_missing": "{% load sample.display %}{{ text|pair }}",
        "zero_extra": "{% load sample.display %}{{ text|echo:punctuation }}",
        "extra_argument": "{% load sample.display %}{{ text|pair:'a':'b' }}",
        "missing_argument": "{% load sample.display %}before{{ text|pair:unknown }}",
        "missing_if_argument": "{% load sample.display %}{% if not text|pair:unknown %}yes{% else %}no{% endif %}",
        "binding": "{% load sample.display %}{% with label=text|pair:punctuation %}{{ label }}{% endwith %}",
        "trusted_input": "{% load sample.display %}{{ trusted|echo }}",
        "ordinary_output": "{% load sample.display %}{{ trusted|plain }}",
        "explicit_safe_output": "{% load sample.display %}{{ text|badge }}",
        "literal_argument": "{% load sample.display %}{{ text|argument:'<b>' }}",
        "callback_failure": "{% load sample.display %}prefix{{ text|failure }}",
        "callback_in_condition": "{% load sample.display %}{% if text|failure %}yes{% else %}no{% endif %}",
    }
    samples = {key: {"page": source} for key, source in single.items()}
    samples.update({
        "include_own": {"page": "{% include 'part' %}:{{ text|lower }}", "part": "{% load sample.display %}{{ text|lower }}"},
        "include_isolated": {"page": "{% load sample.display %}{% include 'part' %}", "part": "{{ text|suffix }}"},
        "include_bound": {"page": "{% load sample.display %}{% include 'part' with x=text|suffix only %}", "part": "{{ x }}"},
        "child_own": {"base": "{{ text|lower }}:{% block b %}base{% endblock %}", "page": "{% extends 'base' %}{% load sample.display %}{% block b %}{{ text|lower }}{% endblock %}"},
        "parent_isolated": {"base": "{% load sample.display %}{% block b %}base{% endblock %}", "page": "{% extends 'base' %}{% block b %}{{ text|suffix }}{% endblock %}"},
        "extends_first": {"base": "{% block b %}base{% endblock %}", "page": "{% load sample.display %}{% extends 'base' %}{% block b %}ok{% endblock %}"},
    })
    cases = {}
    for name, files in samples.items():
        eng = template.Engine(libraries={"sample.display": "conformance.runners.django.template_libraries_reference",
                                         "standard": "django.template.defaultfilters"},
                              loaders=[("django.template.loaders.locmem.Loader", files)])
        try:
            output = eng.get_template("page").render(template.Context(rendered, use_l10n=False))
            cases[name] = {"files": files, "output": output}
        except (TemplateSyntaxError, VariableDoesNotExist, ValueError) as exc:
            cases[name] = {"files": files, "error": type(exc).__name__}
    return {"django": django.get_version(), "python": platform.python_version(), "inputs": values,
            "sources": {m.__name__: hashlib.sha256(Path(inspect.getfile(m)).read_bytes()).hexdigest()
                        for m in (base, defaulttags, library, loader_tags)}, "cases": cases}


if __name__ == "__main__":
    print(json.dumps(observe(), ensure_ascii=False, indent=2))
