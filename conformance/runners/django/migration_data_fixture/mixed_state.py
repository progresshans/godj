"""Observe a manual column and its typed consumers inside one atomic migration."""
from django.db import IntegrityError, connection, migrations, models
from django.db.migrations.state import ProjectState


def observe_mixed_state():
    app = "m1_mixed"
    table = "m1_mixed_notes"

    def change(name, operations):
        migration = migrations.Migration(name, app)
        migration.operations = operations
        return migration

    def run(migration, before, reverse=False):
        with connection.schema_editor() as editor:
            action = migration.unapply if reverse else migration.apply
            return action(before.clone(), editor)

    def view(state):
        connection.close()
        note = state.apps.get_model(app, "Note")
        with connection.cursor() as cursor:
            cursor.execute(f"SELECT * FROM {table} ORDER BY id")
            return {
                "state_fields": {field.name: field.column for field in note._meta.local_fields},
                "columns": [column[0] for column in cursor.description],
                "rows": [list(row) for row in cursor.fetchall()],
            }

    def add(name, column=None):
        return migrations.AddField("note", name, models.CharField(max_length=24, null=True, db_column=column))

    def write(apps, editor):
        notes = apps.get_model(app, "Note").objects.using(editor.connection.alias)
        if notes.filter(id=1, code=None).update(code="same transaction") != 1:
            raise AssertionError("the historical data operation did not reach the new column")

    empty = ProjectState()
    base = change("base", [migrations.CreateModel(
        "Note", [("id", models.IntegerField(primary_key=True)), ("title", models.CharField(max_length=32))],
        options={"db_table": table},
    )])
    before = run(base, empty)
    before.apps.get_model(app, "Note").objects.create(id=1, title="keep")
    observations = {"before": view(before)}
    separate = migrations.SeparateDatabaseAndState(
        database_operations=[migrations.RunSQL(
            f'ALTER TABLE "{table}" ADD COLUMN "external_code" VARCHAR(24) NULL',
            reverse_sql=f'ALTER TABLE "{table}" DROP COLUMN "external_code"',
        )],
        state_operations=[add("code", "external_code")],
    )
    operations = [
        add("first"), separate, migrations.RunPython(write, reverse_code=migrations.RunPython.noop), add("last"),
    ]
    duplicate = f"INSERT INTO {table} (id,title) VALUES (1,'duplicate')"
    broken = change("failed", [*operations, migrations.RunSQL(duplicate, reverse_sql=migrations.RunSQL.noop)])
    try:
        run(broken, before)
    except IntegrityError:
        observations["forward_rollback"] = view(before)
    else:
        raise AssertionError("the failing SQL after all column and data changes succeeded")
    mixed = change("mixed", operations)
    after = run(mixed, before)
    observations["applied"] = view(after)
    # This operation runs last on reverse, after every prior schema change has been undone.
    broken = change("failed_reverse", [migrations.RunSQL(migrations.RunSQL.noop, reverse_sql=duplicate), *operations])
    try:
        run(broken, before, reverse=True)
    except IntegrityError:
        observations["reverse_rollback"] = view(after)
    else:
        raise AssertionError("the failing SQL after every reverse operation succeeded")
    run(mixed, before, reverse=True)
    observations["reversed"] = view(before)
    observations["reapplied"] = view(run(mixed, before))
    run(mixed, before, reverse=True)
    nested = change("nested", [migrations.SeparateDatabaseAndState(
        database_operations=[separate, migrations.RunPython(write, reverse_code=migrations.RunPython.noop)],
        state_operations=[add("code", "external_code")],
    )])
    observations["nested_applied"] = view(run(nested, before))
    run(nested, before, reverse=True)
    observations["nested_reversed"] = view(before)
    run(base, empty, reverse=True)
    return observations
