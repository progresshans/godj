"""Render join expressions with the pinned Django engine (BSD-3-Clause)."""
import hashlib
import inspect
import json
from pathlib import Path
import platform

import django
from django.template import Context, Engine, TemplateSyntaxError, VariableDoesNotExist, base, defaultfilters
from django.utils import html, safestring


def observe():
    marks = "\u0301" * 80
    variables = {
        "first": "R&D", "second": "3 < 5", "badge": "<em>Staff</em>", "markup": "<b>/</b>",
        "sep": " & ", "letters": "한&😀", "word": "A<B>", "number": 7, "yes": True, "nil": None,
        "empty": [], "nested": [["A&B"], ["C"]], "record": {"z": "last", "a": "first"},
        "dotted": "İSTANBUL", "sigma_words": "Σ ΟΣ ΟΣΑ AΣ-Β AΣ·Β",
        "sharp_s": "STRAẞE", "unicode_markup": "<i>İ & ΟΣ</i>",
        "sigma_final_parts": ["<Ο", "Σ" + marks], "sigma_medial_parts": ["A" + marks, "Σ", marks + "Β"],
        "quoted": ["O'Reilly", '"A"'], "capital": ["A&B", "TOP"],
    }
    trusted = ["badge", "markup", "word", "unicode_markup"]
    lists = {"labels": ["first", "second", "badge"], "scalars": ["nil", "number", "yes"]}
    values = variables.copy()
    for name in trusted:
        values[name] = safestring.mark_safe(values[name])
    for name, members in lists.items():
        values[name] = [values[member] for member in members]
    samples = {
        "mixed": "{{ labels|join:sep }}",
        "trusted_separator": "{{ labels|join:markup }}",
        "literal_markup": '{{ labels|join:"<br>" }}',
        "quoted_text": "{{ quoted|join:', ' }}",
        "text_runes": "{{ letters|join:',' }}",
        "trusted_text_runes": "{{ word|join:',' }}",
        "scalar_elements": "{{ scalars|join:', ' }}",
        "integer_separator": "{{ labels|join:number }}",
        "null_separator": "{{ labels|join:nil }}",
        "integer_input": "{{ number|join:sep }}",
        "boolean_input": "{{ yes|join:sep }}",
        "null_input": "[{{ nil|join:sep }}]",
        "missing_input": "[{{ missing|join:sep }}]",
        "empty_list": "[{{ empty|join:markup }}]",
        "lookup_argument": "{{ labels|join:labels.0 }}",
        "with_binding": "{% with line=labels|join:sep %}{{ line }}{% endwith %}",
        "bound_missing_separator": "{% with s=missing %}{{ labels|join:s }}{% endwith %}",
        "joined_separator": "{% with s=capital|join:sep %}{{ labels|join:s }}{% endwith %}",
        "empty_default": "{{ empty|join:sep|default:first }}",
        "escaped_length": "{{ capital|join:sep|length }}",
        "condition": "{% if empty|join:sep %}full{% else %}empty{% endif %}",
        "missing_separator": "before{{ labels|join:unknown }}",
        "unused_missing_separator": "{{ empty|join:unknown }}",
        "missing_in_condition": "{% if not labels|join:unknown %}yes{% else %}no{% endif %}",
        "missing_argument": "{{ labels|join }}",
        "extra_argument": "{{ labels|join:sep:markup }}",
        "object_keys": "{{ record|join:',' }}",
        "nested_values": "{{ nested|join:',' }}",
        "object_separator": "{{ labels|join:record }}",
        "lower_after_join": "{{ capital|join:sep|lower }}",
        "lower_after_trusted_join": "{{ labels|join:sep|lower }}",
        "lower_trusted_input": "{{ badge|lower }}",
        "lower_dotted_i": "{{ dotted|lower }}",
        "lower_expanded_length": "{{ dotted|lower|length }}",
        "lower_sigma_words": "{{ sigma_words|lower }}",
        "lower_sharp_s": "{{ sharp_s|lower }}",
        "lower_join_final_sigma": "{{ sigma_final_parts|join:''|lower }}",
        "lower_join_medial_sigma": "{{ sigma_medial_parts|join:''|lower }}",
        "lower_trusted_unicode": "{{ unicode_markup|lower }}",
    }
    engine = Engine()
    cases = {}
    for name, source in samples.items():
        try:
            output = engine.from_string(source).render(Context(values, use_l10n=False))
            cases[name] = {"source": source, "output": output}
        except (TemplateSyntaxError, VariableDoesNotExist) as exc:
            cases[name] = {"source": source, "error": type(exc).__name__}
    modules = (base, defaultfilters, html, safestring)
    return {"django": django.get_version(), "python": platform.python_version(),
            "sources": {mod.__name__: hashlib.sha256(Path(inspect.getfile(mod)).read_bytes()).hexdigest() for mod in modules},
            "variables": variables, "trusted": trusted, "lists": lists, "cases": cases}


if __name__ == "__main__":
    print(json.dumps(observe(), ensure_ascii=False, indent=2))
