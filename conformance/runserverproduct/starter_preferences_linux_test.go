//go:build linux && godj_starter_browser

package runserverproduct_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"maps"
	"slices"
	"testing"
)

// The browser and both HTTP server processes are gone before this independently
// opened connection inspects storage. Column names come from the test projects.
func checkStoredPreferences(t *testing.T, ctx context.Context, database *sql.DB, variant, phase string, postgres bool) {
	t.Helper()
	table, login, language, zone := "godj_identity_user", "username", "preferred_language", "preferred_timezone"
	if variant != "default" {
		table, login, language, zone = "people_member", "contact", "ui_language", "home_zone"
	}
	rows, err := database.QueryContext(ctx, "SELECT "+login+", "+language+", "+zone+" FROM "+table)
	if err != nil {
		t.Fatal(err)
	}
	values := make(map[string][2]string)
	for rows.Next() {
		var name, lang, tz string
		if err := rows.Scan(&name, &lang, &tz); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		values[name] = [2]string{lang, tz}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	want := map[string][2]string{starterOperator: {"en", "America/New_York"}}
	if phase == "initial" {
		want[starterReader] = [2]string{"ko", "Asia/Seoul"}
	} else if variant == "document" {
		want[starterReader] = [2]string{}
	}
	if !maps.Equal(values, want) {
		t.Fatal("durable account preferences differ")
	}
	timeColumn := "CAST(starts_at AS TEXT)"
	if postgres {
		timeColumn = "to_char(starts_at AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS.US')"
	}
	var count int
	var title, instant string
	if err := database.QueryRowContext(ctx, "SELECT count(*), min(title), min("+timeColumn+") FROM site_appointment").Scan(&count, &title, &instant); err != nil ||
		count != 1 || title != "Team appointment" || instant != "2026-12-11 15:04:05.123456" {
		t.Fatalf("stored appointment count=%d instant=%q: %v", count, instant, err)
	}
	audit, err := database.QueryContext(ctx, "SELECT changed_fields FROM godj_account_audit_event WHERE action = 'change'")
	if err != nil {
		t.Fatal(err)
	}
	defer audit.Close()
	names := []string{language, zone}
	slices.Sort(names)
	var changes int
	for audit.Next() {
		var encoded string
		var fields []string
		if err := audit.Scan(&encoded); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(encoded), &fields); err != nil {
			t.Fatal(err)
		}
		if slices.Contains(fields, language) || slices.Contains(fields, zone) {
			if !slices.Equal(fields, names) {
				t.Fatal("locale audit contains unrelated fields")
			}
			changes++
		}
	}
	wantChanges := 2
	if phase == "restart" {
		wantChanges++
	}
	if audit.Err() != nil || changes != wantChanges {
		t.Fatalf("found %d locale audit events, want %d", changes, wantChanges)
	}
	t.Logf("stored one appointment at %s UTC and %d account preference changes", instant, changes)
}
