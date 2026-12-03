"""Observe firstof's lazy evaluation, escaping and assignment in Django 6.1 (BSD-3-Clause)."""
import hashlib
import inspect
import json
from pathlib import Path
import platform

import django
from django.template import Context, Engine, TemplateSyntaxError, VariableDoesNotExist, base, defaulttags
from django.utils import html, safestring


def observe(*, reverse=False):
    inputs = {"text": "A&B", "trusted": "<i>Staff</i>", "nil": None, "blank": "", "zero": 0,
              "flag": False, "yes": True, "number": -12, "empty": [], "record": {}, "rows": ["", "R&D"]}
    sources = {
        "priority": "{% firstof text trusted %}",
        "all_false": "[{% firstof unknown nil blank flag zero empty record %}]",
        "nested_and_literal": '{% firstof rows.9 record.name rows.0 "New ticket" %}',
        "present_number": "{% firstof nil number text %}",
        "present_boolean": "{% firstof zero yes %}",
        "trusted": "{% firstof blank trusted %}",
        "literal_markup": '{% firstof absent "<b>new</b>" %}',
        "filtered_missing": "{% firstof missing|default_if_none:text 'fallback' %}",
        "selected_filter_argument_missing": "{% firstof text|default:absent 'fallback' %}",
        "unreached_filter_argument_missing": "{% firstof text number|default:absent %}",
        "fallback_filter": "{% firstof nil rows.1|lower %}",
        "assigned_html": "{% firstof text as label %}{{ label }}|{{ label|length }}|{{ label|lower }}",
        "assigned_trusted": "{% firstof trusted as label %}{{ label }}|{{ label|length }}",
        "assigned_integer_is_text": "{% firstof number as label %}{{ label|length }}:{{ label }}",
        "assigned_all_false": "{% firstof zero empty as text %}[{{ text }}][{{ text|default_if_none:'absent' }}]",
        "assignment_without_candidates": "{% firstof as text %}[{{ text }}]",
        "if_scope": "{% if yes %}{% firstof rows.1 as text %}{% endif %}{{ text }}",
        "with_scope": "{% with key=text %}{% firstof rows.1 as text %}{{ text }}{% endwith %}|{{ text }}",
        "loop_scope": "{% for row in rows %}[{{ saved }}{% firstof row text as saved %}{{ saved }}]{% endfor %}|{{ saved }}",
        "empty_loop_scope": "{% for row in empty %}x{% empty %}{% firstof text as saved %}{{ saved }}{% endfor %}|{{ saved }}",
        "include_scope": "{% firstof text as saved %}{% include 'part' %}|{{ saved }}",
        "block_scope": "{% block area %}{% firstof rows.1 as text %}{{ text }}{% endblock %}|{{ text }}",
        "container_display": "{% firstof rows text %}",
        "invalid_target": "{% firstof text as record.label %}",
        "no_arguments": "{% firstof %}",
        "bad_expression": "{% firstof text|not_a_filter %}",
    }
    values = dict(inputs, trusted=safestring.mark_safe(inputs["trusted"]))
    files = {"part": "{% firstof rows.1 as saved %}{{ saved }}"}
    cases = {}
    for name in reversed(sources) if reverse else sources:
        engine = Engine(loaders=[("django.template.loaders.locmem.Loader", files)])
        try:
            result = engine.from_string(sources[name]).render(Context(dict(values), use_l10n=False, use_tz=False))
            cases[name] = {"source": sources[name], "output": result}
        except (TemplateSyntaxError, VariableDoesNotExist) as error:
            cases[name] = {"source": sources[name], "error": type(error).__name__}
    return {"django": django.get_version(), "python": platform.python_version(), "inputs": inputs,
            "files": files, "cases": cases,
            "sources": {m.__name__: hashlib.sha256(Path(inspect.getfile(m)).read_bytes()).hexdigest()
                        for m in (base, defaulttags, html, safestring)}}


if __name__ == "__main__":
    print(json.dumps(observe(), ensure_ascii=False, indent=2))
