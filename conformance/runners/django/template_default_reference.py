"""Observe Django's default filters and variable arguments (BSD-3-Clause)."""
import hashlib
import inspect
import json
from pathlib import Path
import platform

import django
from django.template import Context, Engine, TemplateSyntaxError, VariableDoesNotExist, base, defaultfilters, defaulttags, smartif


def observe():
    inputs = {"nil": None, "blank": "", "zero": 0, "flag": False, "text": "A&B", "fallback": "Not & set",
              "record": {"optional": None, "empty": "", "label": "row"}, "labels": ["List & label"], "empty": []}
    samples = {
        "explicit_null": "{{ nil|default_if_none:fallback }}",
        "builtin_none": "{{ None|default_if_none:fallback }}",
        "undefined": "{{ absent|default_if_none:fallback }}",
        "missing_member": "{{ record.absent|default_if_none:fallback }}",
        "null_member": "{{ record.optional|default_if_none:fallback }}",
        "through_null": "{{ record.optional.member|default_if_none:fallback }}",
        "missing_index": "{{ labels.2|default_if_none:fallback }}",
        "empty_text": "[{{ blank|default_if_none:fallback }}]",
        "zero_and_false": "{{ zero|default_if_none:fallback }}:{{ flag|default_if_none:fallback }}",
        "empty_collection": "{{ empty|default_if_none:fallback|length }}:{{ empty|default:fallback }}",
        "present": "{{ text|default_if_none:fallback }}:{{ text|default:record.label }}",
        "dynamic_list_argument": "{{ absent|default:labels.0 }}",
        "dynamic_null_argument": "{{ nil|default:record.optional|default_if_none:record.label }}",
        "quoted_argument": """{{ nil|default_if_none:"Not set | a:b" }}""",
        "nested_default": "{{ absent|default_if_none:fallback|default:record.label }}",
        "scoped_fallback": "{% with fallback=record.label %}{{ nil|default_if_none:fallback }}{% endwith %}|{{ fallback }}",
        "bound_undefined": "{% with alias=absent %}[{{ alias|default_if_none:fallback }}][{{ nil|default_if_none:alias }}]{% endwith %}",
        "missing_loop": "{% for entry in absent|default_if_none:labels %}x{% empty %}empty{% endfor %}",
        "null_loop": "{% for entry in nil|default_if_none:labels %}{{ entry }}{% endfor %}",
        "bound_missing_loop": "{% with v=absent %}{% for x in v|default_if_none:labels %}x{% empty %}empty{% endfor %}{% endwith %}",
        "missing_loop_argument": "before{% for x in labels|default_if_none:unknown %}x{% endfor %}",
        "missing_if": "{% if absent|default_if_none:fallback %}yes{% else %}no{% endif %}",
        "missing_if_argument": "{% if text|default_if_none:unknown %}yes{% else %}no{% endif %}",
        "negated_missing_if_argument": "{% if not text|default_if_none:unknown %}yes{% else %}no{% endif %}",
        "bound_boolean_argument": "{% with True=record.label %}{{ nil|default_if_none:True }}{% endwith %}",
        "explicit_null_argument": "{{ blank|default:None|default_if_none:record.label }}",
        "nested_list_argument": "{{ nil|default_if_none:labels.0 }}",
        "undefined_argument": "before{{ nil|default_if_none:unknown }}",
        "unused_undefined_argument": "before{{ text|default_if_none:unknown }}",
        "default_undefined_argument": "before{{ text|default:record.missing }}",
        "missing_required_argument": "{{ nil|default_if_none }}",
        "too_many_arguments": "{{ nil|default_if_none:'a':'b' }}",
    }
    engine = Engine()
    cases = {}
    for name, source in samples.items():
        try:
            value = engine.from_string(source).render(Context(inputs, use_l10n=False))
            cases[name] = {"source": source, "output": value}
        except (TemplateSyntaxError, VariableDoesNotExist) as error:
            cases[name] = {"source": source, "error": type(error).__name__}
    return {"django": django.get_version(), "python": platform.python_version(),
            "sources": {m.__name__: hashlib.sha256(Path(inspect.getfile(m)).read_bytes()).hexdigest()
                        for m in (base, defaultfilters, defaulttags, smartif)}, "inputs": inputs, "cases": cases}


if __name__ == "__main__":
    print(json.dumps(observe(), ensure_ascii=False, indent=2))
