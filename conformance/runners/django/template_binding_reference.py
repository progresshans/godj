"""Observe lexical bindings through the public Django template engine (BSD-3-Clause)."""
import hashlib
import inspect
import json
from pathlib import Path
import platform

import django
from django.template import Context, Engine, TemplateSyntaxError, base, defaulttags, loader_tags
from django.utils import text

from .scenarios import configure_django


def observe():
    configure_django()
    partials = {
        "pair": "{{ local }}:{{ outer }}:{{ forloop.counter }}",
        "nested": "[{% include 'pair' %}]",
        "base": "base[{% block body %}base{% endblock %}]",
        "child": "{% extends 'base' %}{% block body %}{{ local }}:{{ outer }}{% endblock %}",
        "token": "{% csrf_token %}",
    }
    inputs = {"outer": "North", "local": "Home", "name": "A&B", "words": ["alpha", "beta"],
              "csrf_token": "example-form-token"}
    samples = {
        "sibling_bindings": "{% with outer=name local=outer %}{{ outer }}:{{ local }}{% endwith %}|{{ outer }}:{{ local }}",
        "nested_restore": "{% with local=name %}{% with local=outer copy=local %}{{ local }}:{{ copy }}{% endwith %}/{{ local }}{% endwith %}/{{ local }}",
        "unicode_command_spacing": "{% with\u00a0local=name %}{% include\u2003'pair' with outer='work in progress' %}{% endwith %}",
        "legacy_multiple": "{% with words|length as count and name as local %}{{ count }}:{{ local }}{% endwith %}",
        "legacy_separator": "{% with name as local and %}{{ local }}{% endwith %}",
        "quoted_filter": """{% with label=missing|default:"two words=a|b:c" n=-17 %}{{ label }}:{{ n }}{% endwith %}""",
        "quoted_value": """{% with label='two words' second="A=B" long=words|length %}{{ label }}:{{ second }}:{{ long }}{% endwith %}""",
        "backslash_path": r"""{% with location="C:\new\templates" %}{{ location }}{% endwith %}""",
        "backslash_include_inputs": r"""{% include 'pair' with local="assets\icons" outer="기록\1" only %}""",
        "backslash_default": r"""{{ missing|default:"north\|west\:end" }}""",
        "backslash_trailing_pair": r"""{{ "docs\\release\\" }}""",
        "backslash_quote_kinds": r"""{% with same="A\"B" other='A\"B' %}{{ same|length }}/{{ other|length }}{% endwith %}""",
        "backslash_pairs": r"""{% with one='a\\b' two='a\\\\b' %}{{ one }}/{{ two }}{% endwith %}""",
        "backslash_before_quote": r"""{{ "left\\\"right"|length }}""",
        "backslash_unicode": r"""{{ "설정\폴더" }}""",
        "last_assignment": "{% with local=words|lower local=name %}{{ local }}{% endwith %}",
        "builtin_booleans": "{% with yes=True no=False %}{{ yes }}:{{ no }}{% endwith %}",
        "shadow_boolean_name": "{% with True=local %}{% with copy=True %}{{ copy }}{% endwith %}{% endwith %}",
        "shadow_loop_name": "{% for word in words %}{% with local=word forloop=outer %}{{ local }}:{{ forloop }}{% endwith %}/{{ forloop.counter }};{% endfor %}",
        "include_inherits": "{% for word in words %}[{% include 'pair' with local=word %}]{% endfor %}",
        "include_isolated": "{% for word in words %}[{% include 'pair' with local=word only %}]{% endfor %}",
        "only_before_with": "{% include 'pair' only with local=outer %}",
        "only_without_arguments": "{% include 'pair' only %}",
        "include_simultaneous": "{% include 'pair' with local=outer outer=local %}|{{ local }}:{{ outer }}",
        "inherited_isolation": "{% include 'child' with local=name only %}|{{ outer }}",
        "nested_include": "{% include 'nested' with local=name only %}|{{ local }}",
        "loop_alias": "{% for item in words %}{% with outer=forloop.counter %}{% include 'pair' with local=item %}{% endwith %};{% endfor %}",
        "missing_value": "{% with absent=unknown %}{{ absent|length }}:{{ absent }}{% endwith %}",
        "missing_assignment": "{% with %}x{% endwith %}",
        "bad_legacy_separator": "{% with name as x or outer as y %}x{% endwith %}",
        "empty_include_with": "{% include 'pair' with only %}",
        "unknown_include_option": "{% include 'pair' extra %}",
        "repeated_include_only": "{% include 'pair' only only %}",
        "repeated_include_with": "{% include 'pair' with a=name with b=outer %}",
        "include_legacy_syntax": "{% include 'pair' with name as local %}",
    }
    engine = Engine(loaders=[("django.template.loaders.locmem.Loader", partials)])

    def render(source):
        try:
            value = engine.from_string(source).render(Context(inputs, use_l10n=False))
            return {"output": value}
        except TemplateSyntaxError as error:
            return {"error": type(error).__name__}

    differences = {
        "html_literal": "{% with content='<b>example</b>' %}{{ content }}{% endwith %}",
        "explicit_null": "{% with content=None %}{{ content }}{% endwith %}",
        "endwith_arguments": "{% with x=name %}{{ x }}{% endwith extra %}",
    }
    csrf = {
        "inherited_csrf": "{% include 'token' %}",
        "isolated_csrf": "{% include 'token' only %}",
        "forwarded_csrf": "{% include 'token' with csrf_token=csrf_token only %}",
    }
    return {
        "django": django.get_version(), "python": platform.python_version(),
        "sources": {m.__name__: hashlib.sha256(Path(inspect.getfile(m)).read_bytes()).hexdigest()
                    for m in (defaulttags, loader_tags, base, text)},
        "inputs": inputs, "partials": partials,
        "cases": {name: {"source": source, **render(source)} for name, source in samples.items()},
        "differences": {name: {"source": source, **render(source)} for name, source in differences.items()},
        "csrf": {name: {"source": source, **render(source)} for name, source in csrf.items()},
    }


if __name__ == "__main__":
    print(json.dumps(observe(), ensure_ascii=False, indent=2))
