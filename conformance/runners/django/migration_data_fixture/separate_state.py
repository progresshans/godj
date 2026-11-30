"""Observe distinct physical and historical operations on populated project data."""
from django.db import IntegrityError, connection, migrations, models
from django.db.migrations.state import ProjectState


def observe_separate_state():
    app = "m1_split"
    table = "m1_split_notes"

    def change(name, *operations):
        migration = migrations.Migration(name, app)
        migration.operations = list(operations)
        return migration

    def run(migration, before, reverse=False):
        with connection.schema_editor() as editor:
            action = migration.unapply if reverse else migration.apply
            return action(before.clone(), editor)

    def view(state):
        note = state.apps.get_model(app, "Note")
        with connection.cursor() as cursor:
            cursor.execute(f"SELECT * FROM {table} ORDER BY id")
            return {
                "state_fields": {field.name: field.column for field in note._meta.local_fields},
                "columns": [column[0] for column in cursor.description],
                "rows": [list(row) for row in cursor.fetchall()],
            }

    base = change("base", migrations.CreateModel(
        "Note", [("id", models.IntegerField(primary_key=True)), ("title", models.CharField(max_length=32))],
        options={"db_table": table},
    ))
    empty = ProjectState()
    before = run(base, empty)
    before.apps.get_model(app, "Note").objects.create(id=1, title="keep")
    observations = {"before": view(before)}

    def separate(extra=()):
        add_column = migrations.RunSQL(
            f'ALTER TABLE "{table}" ADD COLUMN "external_code" VARCHAR(24) NULL',
            reverse_sql=f'ALTER TABLE "{table}" DROP COLUMN "external_code"',
        )
        return change("split", migrations.SeparateDatabaseAndState(
            database_operations=[add_column, *extra],
            state_operations=[migrations.AddField(
                "note", "code", models.CharField(max_length=24, null=True, db_column="external_code"),
            )],
        ))

    duplicate = migrations.RunSQL(
        f"INSERT INTO {table} (id,title) VALUES (1,'duplicate')", reverse_sql=migrations.RunSQL.noop,
    )
    try:
        run(separate([duplicate]), before)
    except IntegrityError:
        connection.close()
        observations["rolled_back"] = view(before)
    else:
        raise AssertionError("the second database operation accepted a duplicate key")

    split = separate()
    after = run(split, before)
    observations["applied"] = view(after)

    def write(apps, editor):
        note = apps.get_model(app, "Note")
        if note._meta.get_field("code").column != "external_code":
            raise AssertionError("the following migration lost the historical column mapping")
        if note.objects.using(editor.connection.alias).filter(id=1, code=None).update(code="followup") != 1:
            raise AssertionError("the following migration did not update the populated row")

    following = change("following", migrations.RunPython(write, reverse_code=migrations.RunPython.noop))
    run(following, after)
    connection.close()
    observations["following"] = view(after)
    run(following, after, reverse=True)
    run(split, before, reverse=True)
    connection.close()
    observations["reversed"] = view(before)
    observations["reapplied"] = view(run(split, before))
    run(split, before, reverse=True)
    run(base, empty, reverse=True)
    return observations
