"""Observe the old and new historical names around a project-authored SQL group."""
from django.db import IntegrityError, connection, migrations, models
from django.db.migrations.state import ProjectState


def observe_authored_model_rename():
    return {mode: rename_case(mode) for mode in ("derived_table", "fixed_table", "state_only")}


def rename_case(mode):
    app = "m1_authored"
    peer_app = "m1_shelf"
    fixed = mode != "derived_table"
    old = "m1_authored_book" if fixed else "m1_authored_entry"
    new = old if fixed else "m1_authored_record"
    peer_read_name = "Record" if mode == "fixed_table" else "Entry"
    reads = []
    peer_reads = []

    def migration(name, ops):
        item = migrations.Migration(name, app)
        item.operations = ops
        return item

    def run(item, before, backwards=False):
        reads.clear()
        peer_reads.clear()
        with connection.schema_editor() as editor:
            action = item.unapply if backwards else item.apply
            return action(before.clone(), editor)

    def read(name):
        def inspect(apps, editor):
            model = apps.get_model(app, name)
            title = model.objects.using(editor.connection.alias).values_list("title", flat=True).get(pk=1)
            reads.append([model._meta.model_name, title])
            if name == peer_read_name:
                box = apps.get_model(peer_app, "Box")
                alias = editor.connection.alias
                reference = box.objects.using(alias).values_list("entry_id", flat=True).get(pk=1)
                peer_reads.append([model._meta.model_name, reference])
        return migrations.RunPython(inspect, reverse_code=inspect)

    def snapshot(state, name):
        connection.close()
        model = state.apps.get_model(app, name)
        box = state.apps.get_model(peer_app, "Box")
        table = model._meta.db_table
        with connection.cursor() as cursor:
            tables = sorted(t for t in connection.introspection.table_names(cursor) if t.startswith(app + "_"))
            constraints = connection.introspection.get_constraints(cursor, table).values()
            peers = connection.introspection.get_constraints(cursor, box._meta.db_table).values()
        return {
            "model": model._meta.model_name, "tables": tables,
            "rows": list(model.objects.order_by("pk").values_list("id", "title")), "reads": list(reads),
            "primary": any(c["primary_key"] and c["columns"] == ["id"] for c in constraints),
            "unique": any(c["unique"] and c["columns"] == ["title"] for c in constraints),
            "peer_target": box._meta.get_field("entry").remote_field.model._meta.model_name,
            "peer_rows": list(box.objects.order_by("pk").values_list("id", "entry_id", "entry__title")),
            "peer_reads": list(peer_reads),
            "peer_fk": any(c["foreign_key"] == (table, "id") and c["columns"] == ["entry_id"] for c in peers),
        }

    empty = ProjectState()
    base = migration("base", [migrations.CreateModel("Entry", [
        ("id", models.AutoField(primary_key=True)), ("title", models.CharField(max_length=32, unique=True)),
    ], options={"db_table": old} if fixed else {})])
    peer = migrations.Migration("boxes", peer_app)
    peer.operations = [migrations.CreateModel("Box", [
        ("id", models.AutoField(primary_key=True)),
        ("entry", models.ForeignKey(f"{app}.Entry", related_name="boxes", on_delete=models.PROTECT)),
    ])]
    root = run(base, empty)
    before = run(peer, root)
    before.apps.get_model(app, "Entry").objects.create(pk=1, title="kept")
    before.apps.get_model(peer_app, "Box").objects.create(pk=1, entry_id=1)
    observations = {"before": snapshot(before, "Entry")}
    forward = [] if fixed else [f'ALTER TABLE "{old}" RENAME TO "{new}"']
    reverse = [] if fixed else [f'ALTER TABLE "{new}" RENAME TO "{old}"']
    forward.append(f"""UPDATE "{new}" SET title='renamed' WHERE id=1""")
    reverse.insert(0, f"""UPDATE "{new}" SET title='kept' WHERE id=1""")
    split = migrations.SeparateDatabaseAndState(
        database_operations=[] if mode == "state_only" else [migrations.RunSQL(forward, reverse_sql=reverse)],
        state_operations=[migrations.RenameModel("Entry", "Record")],
    )
    operations = [read("Entry"), split, read("Record")]
    mixed = migration("rename", operations)

    def duplicate(table):
        return f"""INSERT INTO "{table}" (id,title) VALUES (1,'duplicate')"""

    try:
        run(migration("broken", [*operations, migrations.RunSQL(duplicate(new), migrations.RunSQL.noop)]), before)
    except IntegrityError:
        observations["forward_rollback"] = snapshot(before, "Entry")
    else:
        raise AssertionError("the final forward operation accepted a duplicate key")
    after = run(mixed, before)
    observations["applied"] = snapshot(after, "Record")
    try:
        run(migration("broken", [migrations.RunSQL(migrations.RunSQL.noop, duplicate(old)), *operations]), before, True)
    except IntegrityError:
        observations["reverse_rollback"] = snapshot(after, "Record")
    else:
        raise AssertionError("the final reverse operation accepted a duplicate key")
    run(mixed, before, True)
    observations["reversed"] = snapshot(before, "Entry")
    observations["reapplied"] = snapshot(run(mixed, before), "Record")
    run(mixed, before, True)
    run(peer, root, True)
    run(base, empty, True)
    return observations
