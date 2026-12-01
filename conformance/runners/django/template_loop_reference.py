"""Render list loops through Django's public template engine (BSD-3-Clause)."""
import hashlib
import inspect
import json
import platform
from pathlib import Path

import django
from django.template import Context, Engine, TemplateSyntaxError, defaulttags


def observe():
    values = {"words": ["A&B", "B", "C"], "groups": [["north", "south"], [], ["last"]], "root": "outer"}
    partial = "{{ forloop.parentloop.counter }}.{{ forloop.counter }}/{{ forloop.length }}={{ entry }};"
    engine = Engine(loaders=[("django.template.loaders.locmem.Loader", {"partial": partial})])
    samples = [
        ("forward", "{% for word in words %}{{ forloop.counter0 }}/{{ forloop.counter }}/{{ forloop.revcounter }}/{{ forloop.revcounter0 }}/{{ forloop.first }}/{{ forloop.last }}/{{ forloop.length }}:{{ word }};{% endfor %}", False),
        ("reversed", "{% for word in words reversed %}{{ forloop.counter }}:{{ word }}:{{ forloop.revcounter }};{% endfor %}|{% for word in words %}{{ word }};{% endfor %}", False),
        ("nested_include_and_empty", "{% for group in groups reversed %}[{% for entry in group reversed %}{% include \"partial\" %}{% empty %}empty@{{ forloop.counter }}{% endfor %}]{% endfor %}", False),
        ("parent_chain", "{% for group in groups %}{% for entry in group %}{{ forloop.parentloop.counter }}+{{ forloop.parentloop.parentloop }};{% endfor %}{% endfor %}|{{ forloop }}", True),
        ("top_parent", "{% for word in words %}{{ forloop.parentloop|length }}/{{ forloop|length }};{% endfor %}|{{ forloop }}", False),
        ("shadowed_name", "{% for forloop in words %}{{ forloop }}[{% for entry in words %}{{ forloop.parentloop }};{% endfor %}]{% endfor %}|{{ forloop }}", True),
        ("missing_list", "{% for word in missing reversed %}unused{% empty %}empty/{{ forloop }}{% endfor %}", True),
        ("reversed_variable", "{% for word in reversed reversed %}{{ word }};{% endfor %}", False),
        ("missing_sequence", "{% for word in reversed %}x{% endfor %}", False),
        ("extra_modifier", "{% for word in words reversed extra %}x{% endfor %}", False),
    ]
    loop_body = "{{ forloop.counter }}={{ word }};{% empty %}empty{% endfor %}"
    quoted_inputs = [
        ("quoted_filter_words", '{% for word in words|default:"no matching items" %}'),
        ("quoted_filter_modifier", "{% for word in words|default:'words reversed' reversed %}"),
        ("quoted_filter_separators", '{% for word in words|default:"west | day: 1" %}'),
        ("quoted_filter_escaped", r'{% for word in words|default:"open \"work order\" list" %}'),
        ("quoted_filter_unicode_space", '{% for word in words|default:"두\u2003단어" %}'),
        ("quoted_filter_syntax_space", "{%\tfor\tword\u2003in\twords|default:'two words'\u2003reversed %}"),
        ("quoted_filter_command_space", "{% for\u00a0word in words|default:'two words' %}"),
        ("quoted_filter_extra_modifier", '{% for word in words|default:"two words" reversed extra %}'),
        ("quoted_filter_unclosed", '{% for word in words|default:"two words %}'),
    ]
    samples.extend((name, opening + loop_body, False) for name, opening in quoted_inputs)
    results = []
    for name, source, has_root in samples:
        context = {"words": values["words"], "groups": values["groups"], "reversed": values["words"]}
        if has_root:
            context["forloop"] = values["root"]
        row = {"name": name, "source": source, "has_root": has_root}
        try:
            row["output"] = engine.from_string(source).render(Context(context, use_l10n=False))
        except TemplateSyntaxError as error:
            row["error"] = type(error).__name__
        results.append(row)
    return {"django": django.get_version(), "python": platform.python_version(),
            "defaulttags_sha256": hashlib.sha256(Path(inspect.getfile(defaulttags)).read_bytes()).hexdigest(),
            "values": values, "partial": partial, "cases": results}


if __name__ == "__main__":
    print(json.dumps(observe(), ensure_ascii=False, indent=2))
