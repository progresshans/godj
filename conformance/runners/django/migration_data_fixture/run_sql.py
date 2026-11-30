"""Observe authored SQL on populated rows through Django's real migration API."""
from django.db import IntegrityError, connection, migrations
from django.db.migrations.exceptions import IrreversibleError
from django.db.migrations.state import ProjectState


def observe_run_sql():
    table = 'm1_sql_notes'
    label = "l'été; 50% 한국"

    def change(name, operation):
        migration = migrations.Migration(name, "m1_sql")
        migration.operations = [operation]
        return migration

    def run(migration, reverse=False):
        with connection.schema_editor() as editor:
            action = migration.unapply if reverse else migration.apply
            action(ProjectState(), editor)

    def rows():
        with connection.cursor() as cursor:
            cursor.execute(f"SELECT id, note FROM {table} ORDER BY id")
            return [list(pair) for pair in cursor.fetchall()]

    base = change("base", migrations.RunSQL(
        f"CREATE TABLE {table} (id integer PRIMARY KEY, note varchar(80) NOT NULL)",
        reverse_sql=f"DROP TABLE {table}",
    ))
    edit = change("edit", migrations.RunSQL([
        (f"UPDATE {table} SET note = %s WHERE id = %s", [label, 1]),
        (f"INSERT INTO {table} (id,note) VALUES (%s,%s)", [2, "marker"]),
    ], reverse_sql=[
        (f"DELETE FROM {table} WHERE id = %s", [2]),
        (f"UPDATE {table} SET note = %s WHERE id = %s", ["before", 1]),
    ]))
    run(base)
    with connection.cursor() as cursor:
        cursor.executemany(f"INSERT INTO {table} (id,note) VALUES (%s,%s)", [(1, "before"), (2, "occupied")])
    result = {"before": rows()}
    try:
        run(edit)
    except IntegrityError:
        connection.close()
        result["rolled_back"] = rows()
    else:
        raise AssertionError("duplicate key accepted")
    with connection.cursor() as cursor:
        cursor.execute(f"DELETE FROM {table} WHERE id = 2")
    run(edit)
    connection.close()
    result["applied"] = rows()
    noop = change("noop", migrations.RunSQL(migrations.RunSQL.noop, migrations.RunSQL.noop))
    run(noop)
    run(noop, reverse=True)
    result["noop"] = rows()
    run(edit, reverse=True)
    connection.close()
    result["reversed"] = rows()
    irreversible = change("freeze", migrations.RunSQL(migrations.RunSQL.noop))
    run(irreversible)
    try:
        run(irreversible, reverse=True)
    except IrreversibleError:
        result["irreversible"] = rows()
    else:
        raise AssertionError("missing reverse SQL accepted")
    run(base, reverse=True)
    return result
