"""Observe Django 6.1 Library.simple_tag argument binding, output and variable scope (BSD-3-Clause)."""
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
alternate = template.Library()


@register.simple_tag
def echo_value(value):
    return value


@register.simple_tag
def label(value, suffix="!", *, prefix=""):
    return f"{prefix}{value}{suffix}"


@register.simple_tag
def required_keyword(value, *, suffix):
    return f"{value}{suffix}"


@register.simple_tag
def argument_kind(value=...):
    if value is ...:
        return "omitted"
    if value is None:
        return "null"
    if value == "":
        return "empty"
    return "present"


@register.simple_tag
def badge(value):
    return format_html("<b>{}</b>", value)


@register.simple_tag
def entries():
    return ["one", "two"]


@register.simple_tag
def nothing():
    return None


@register.simple_tag
def failure():
    raise ValueError("private application detail")


@register.filter(name="shared")
def shared_filter(value):
    return f"filter {value}"


@register.simple_tag(name="shared")
def shared_tag(value):
    return f"tag {value}"


@alternate.simple_tag(name="shared")
def other_tag(value):
    return f"other {value}"


def observe(*, reverse=False):
    values = {"text": "A&B", "trusted": "<i>Staff</i>", "marker": "outer", "nil": None,
              "rows": ["a", "b"], "empty": [], "params": {"prefix": "+"}, "number": 7}
    rendered = values | {"trusted": mark_safe(values["trusted"])}
    load = "{% load display.tags %}"
    bodies = {
        "no_arguments": "{% argument_kind %}",
        "positional": "{% label text '?' %}",
        "keyword_reordered": "{% label prefix=params.prefix suffix='?' value=text %}",
        "positional_and_keyword": "{% label text prefix='field = ' %}",
        "required_keyword": "{% required_keyword text suffix='!' %}",
        "quoted_equals": "{% label 'a=b' ' x y' %}",
        "filter_argument": "{% label absent|default:'a=b' suffix=text|lower %}",
        "unknown_variable": "{% argument_kind missing %}",
        "explicit_null": "{% argument_kind nil %}",
        "missing_filter_argument": "prefix{% label text|default:absent %}",
        "ordinary_text": "{% echo_value text %}",
        "literal_markup": "{% echo_value '<b>literal</b>' %}",
        "trusted_input": "{% echo_value trusted %}",
        "trusted_result": "{% badge text %}",
        "assigned_trust": "{% badge text as saved %}{{ saved }}",
        "direct_null": "{% nothing %}",
        "assigned_null": "{% nothing as result %}{% if result %}yes{% else %}no{% endif %}",
        "assigned_list": "{% entries as things %}{% for item in things %}{{ item }};{% endfor %}",
        "direct_integer": "{% echo_value number %}",
        "assigned_value": "{% echo_value text as marker %}{{ marker }}",
        "scope_if": "{% if rows %}{% echo_value text as marker %}{% endif %}{{ marker }}",
        "scope_if_untaken": "{% if nil %}{% echo_value text as marker %}{% endif %}{{ marker }}",
        "scope_with": "{% with marker='inside' %}{% echo_value text as marker %}{{ marker }}{% endwith %}:{{ marker }}",
        "scope_loop": "{% for x in rows %}{{ marker }}:{% echo_value x as marker %}{{ marker }};{% endfor %}{{ marker }}",
        "scope_loop_item": "{% for x in rows %}{% label x as x %}{{ x }};{% endfor %}{{ x }}",
        "scope_empty": "{% for x in empty %}bad{% empty %}{% echo_value text as marker %}{{ marker }}{% endfor %}:{{ marker }}",
        "select_both_names": "{% load shared from display.tags %}{% shared text %}:{{ text|shared }}",
        "lexical_override": "{% shared 'a' %}{% load alternatives %}{% shared 'b' %}:{{ text|shared }}",
        "required_missing": "{% label suffix='?' %}",
        "keyword_only_positional": "{% required_keyword text '!' %}",
        "missing_keyword_only": "{% required_keyword text %}",
        "positional_after_keyword": "{% label suffix='?' text %}",
        "duplicate_keyword": "{% label text suffix='?' suffix='.' %}",
        "duplicate_position": "{% label text value='other' %}",
        "unknown_keyword": "{% label text unknown=number %}",
        "too_many": "{% label text 'a' 'b' %}",
        "unloaded": "{% load shared from display.tags %}{% label text %}",
        "failure": "before{% failure %}after",
        "assigned_failure": "before{% failure as value %}after",
    }
    samples = {key: {"page": ("" if key in ("select_both_names", "unloaded") else load) + body} for key, body in bodies.items()}
    samples.update({
        "before_load": {"page": "{% label text %}" + load},
        "own_include": {"page": load + "{% echo_value text as marker %}{% include 'part' %}:{{ marker }}",
                        "part": load + "{% echo_value 'part' as marker %}{{ marker }}"},
        "include_only": {"page": "{% include 'part' with marker=text only %}:{{ marker }}",
                         "part": load + "{{ marker }}{% label marker as marker %}:{{ marker }}"},
        "unloaded_include": {"page": load + "{% include 'part' %}", "part": "{% label text %}"},
        "block_scope": {"page": load + "{% block body %}{% label text as marker %}{{ marker }}{% endblock %}:{{ marker }}"},
        "inherited_block": {"page": "{% extends 'base' %}" + load + "{% block body %}{% label marker as marker %}{{ marker }}{% endblock %}",
                            "base": load + "{% echo_value 'base' as marker %}{% block body %}none{% endblock %}:{{ marker }}"},
    })
    cases = {}
    for name in (reversed(samples) if reverse else samples):
        files = samples[name]
        engine = template.Engine(libraries={"display.tags": "conformance.runners.django.template_tags_reference"}, loaders=[("django.template.loaders.locmem.Loader", files)])
        engine.template_libraries["alternatives"] = alternate
        phase = "parse"
        try:
            compiled = engine.get_template("page")
            phase = "render"
            body = compiled.render(template.Context(dict(rendered), use_l10n=False))
            cases[name] = {"files": files, "output": body}
        except (TemplateSyntaxError, VariableDoesNotExist, ValueError, TypeError) as err:
            cases[name] = {"files": files, "phase": phase, "error": type(err).__name__}
    return {"django": django.get_version(), "python": platform.python_version(), "inputs": values,
            "sources": {module.__name__: hashlib.sha256(Path(inspect.getfile(module)).read_bytes()).hexdigest()
                        for module in (base, defaulttags, library, loader_tags)}, "cases": cases}


if __name__ == "__main__":
    print(json.dumps(observe(), ensure_ascii=False, indent=2))
