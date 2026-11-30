// Package consumertest_test verifies the published OpenAPI through an unrelated
// generated Go module. The child has no GoDj imports or source replacement.
package consumertest_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/progresshans/godj/internal/gobuild"
	"github.com/progresshans/godj/internal/testenv"
	"github.com/progresshans/godj/internal/wirejson"
)

var requiredConsumerChecks = []string{
	"article_generated_versioned_pages",
	"article_generated_shared_creation_throttle",
	"account_reset_anonymous_csrf", "account_reset_mail_and_hidden_proof", "account_reset_atomic_completion", "generated_reset_unknown_no_retry",
	"account_session_product_login", "account_session_password_csrf", "account_session_rotation_revocation", "account_session_product_logout", "generated_account_unknown_no_retry",
	"article_bearer_bulk", "article_bearer_slug", "article_bearer_crud", "article_bearer_patch_presence", "article_bearer_put_defaults", "article_bearer_auth_errors",
	"article_session_bulk", "article_session_slug", "article_session_csrf_crud", "article_session_invalid_csrf", "helpdesk_session_relations", "helpdesk_session_create_defaults",
	"helpdesk_session_integer_values", "helpdesk_session_multiline_text", "helpdesk_session_datetime_values", "helpdesk_session_calendar_dates", "helpdesk_session_clock_times", "helpdesk_session_durations", "helpdesk_session_float_values", "helpdesk_session_decimal_values", "helpdesk_session_uuid_values", "helpdesk_session_url_values", "helpdesk_session_binary_digest", "helpdesk_session_uniqueness", "helpdesk_session_json_values", "helpdesk_session_json_search", "helpdesk_service_reports", "helpdesk_report_save", "helpdesk_bulk_tickets", "helpdesk_bulk_ticket_updates", "helpdesk_priority_raise", "helpdesk_ticket_summary", "helpdesk_report_status", "helpdesk_label_usage", "helpdesk_cost_preview", "helpdesk_deadline_preview", "helpdesk_deadline_calendar", "helpdesk_zoned_deadline_calendar", "helpdesk_service_preview", "helpdesk_category_labels", "helpdesk_label_ensure", "helpdesk_ticket_label_links", "helpdesk_ticket_collections", "helpdesk_session_read_only_denied", "generated_no_content_wire", "generated_article_bulk_wire", "generated_slug_wire", "generated_int64_wire", "generated_response_rejections", "pre_canceled_request",
	"helpdesk_session_choices", "generated_choice_response_domain", "helpdesk_nullable_boolean_presence", "helpdesk_put_patch", "generated_nullable_boolean_wire", "generated_calendar_date_wire", "generated_clock_time_wire", "generated_duration_wire", "generated_float_wire", "generated_decimal_wire", "generated_uuid_wire", "generated_url_wire", "generated_binary_wire", "generated_json_wire", "generated_collection_wire", "generated_label_ensure_wire", "generated_report_save_wire", "generated_bulk_tickets_wire", "generated_bulk_ticket_updates_wire", "generated_priority_raise_wire", "generated_ticket_summary_wire", "generated_report_status_wire", "generated_label_usage_wire", "generated_cost_preview_wire", "generated_deadline_preview_wire", "generated_deadline_calendar_wire", "generated_service_preview_wire",
	"identity_bearer_typed_headers", "identity_bearer_crud", "identity_bearer_auth_errors", "identity_bearer_unusable_password", "identity_bearer_password_status", "identity_bearer_last_login", "identity_bearer_email", "identity_stale_bearer_current_authorization",
	"identity_session_typed_headers", "identity_session_crud", "identity_session_conditions_csrf", "identity_session_collection_presence", "identity_session_password_revocation", "identity_session_unusable_password", "identity_session_password_status", "identity_session_last_login", "identity_session_email", "identity_host_deletion", "identity_selected_history",
	"generated_identity_revision_wire", "generated_identity_receipt_wire", "generated_identity_collection_rejections", "generated_identity_unknown_no_retry", "generated_identity_unusable_password_wire", "generated_identity_password_status_wire",
}

func TestGeneratedOpenAPIClientContract(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	input, documents, verifyDatabase := newConsumerFixtures(t)
	fixtureRoot := filepath.Join(repositoryRoot(t), "api", "openapi", "consumertest", "testdata", "client")
	module := filepath.Join(t.TempDir(), "consumer")
	if err := copyRegularTree(fixtureRoot, module); err != nil {
		t.Fatal(err)
	}
	locks := make(map[string][]byte)
	profiles := []string{"articlebearer", "articlesession", "articlev2session", "helpdesksession", "identitysession", "identitybearer", "accountsession"}
	for _, name := range []string{"go.mod", "go.sum", "ogen.yml", "ogen-articlev2.yml"} {
		locks[name] = readConsumerFile(t, filepath.Join(module, name))
	}
	for _, name := range profiles {
		actual, found := documents[name]
		if !found || len(actual) == 0 {
			t.Fatalf("actual schema %s is missing", name)
		}
		if !bytes.Equal(actual, readConsumerFile(t, filepath.Join(module, "specs", name+".json"))) {
			t.Fatalf("schema %s differs from the actual API; regenerate the external consumer from the current declaration", name)
		}
		candidate := filepath.Join(t.TempDir(), name)
		generatorConfig := "ogen.yml"
		if name == "articlev2session" {
			generatorConfig = "ogen-articlev2.yml"
		}
		command := exec.CommandContext(ctx, "go", "tool", "ogen", "-loglevel", "warn", "-config", generatorConfig, "-target", candidate,
			"-package", name, filepath.Join("specs", name+".json"))
		command.Dir = module
		command.Env = testenv.OfflineGo(os.Environ(), "-mod=readonly")
		if _, err := runConsumerCommand(command, false); err != nil {
			t.Fatalf("generate %s with the locked tool: %v; prepare dependencies with make api-client-dependencies", name, err)
		}
		if err := sameRegularTree(filepath.Join(module, name), candidate); err != nil {
			t.Fatalf("generated %s drift: %v", name, err)
		}
	}
	executable, distribution := buildExternalClient(t, ctx, module, fixtureRoot, profiles)
	for name, before := range locks {
		if !bytes.Equal(before, readConsumerFile(t, filepath.Join(module, name))) {
			t.Fatalf("generation or compilation changed locked input %s", name)
		}
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		t.Fatal("encode the private fixture input")
	}
	// Generation/build and the complete protocol consumer have separate
	// owners. The child's per-flow/request deadlines remain authoritative;
	// this parent bound also joins a child that fails to terminate itself.
	cancel()
	executionBudget := 5*time.Minute + 30*time.Second
	if consumerRaceEnabled {
		executionBudget = 10*time.Minute + 30*time.Second
	}
	execution, stop := context.WithTimeout(t.Context(), executionBudget)
	defer stop()
	client := exec.CommandContext(execution, executable)
	client.Dir = module
	if distribution != "" {
		client.Dir = filepath.Dir(executable)
	}
	client.Env = testenv.With(os.Environ(), map[string]string{"GODEBUG": "", "GORACE": ""})
	client.Stdin = bytes.NewReader(encoded)
	output, err := runConsumerCommand(client, true)
	if err != nil {
		t.Fatalf("run the external generated client: %v", err)
	}
	if err := validateConsumerReceipt(output, consumerRaceEnabled); err != nil {
		t.Fatal(err)
	}
	verifyDatabase(t)
	if dir := os.Getenv("GODJ_PORTABLE_EVIDENCE_DIR"); dir != "" && !t.Failed() {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "openapi-client.json"), output, 0o600); err != nil {
			t.Fatal(err)
		}
		if distribution != "" {
			receipt, err := json.Marshal(map[string]string{
				"binary_sha256": fmt.Sprintf("%x", sha256.Sum256(readConsumerFile(t, executable))),
				"http_sha256":   fmt.Sprintf("%x", sha256.Sum256(output)),
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(distribution, "execution.json"), receipt, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := copyRegularTree(distribution, filepath.Join(dir, "go-sdk")); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func buildExternalClient(t *testing.T, ctx context.Context, module, original string, profiles []string) (string, string) {
	t.Helper()
	flags := "-mod=readonly -trimpath"
	if consumerRaceEnabled {
		flags += " -race"
	}
	env := testenv.OfflineGo(os.Environ(), flags)
	executable := filepath.Join(t.TempDir(), "consumer")
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	packaged := os.Getenv("GODJ_VERIFY_GO_SDK_MODULE") == "1"
	args := []string{"build", "-o", executable, "./cmd/consumer"}
	if packaged {
		// Keep the original cross-directory cache check without linking a
		// second executable. The installed client will own the HTTP run.
		args = []string{"build"}
		for _, name := range profiles {
			args = append(args, "./"+name)
		}
	}
	build := exec.CommandContext(ctx, "go", args...)
	build.Dir, build.Env = module, env
	if _, err := runConsumerCommand(build, false); err != nil {
		t.Fatalf("build the generated client packages: %v", err)
	}
	verifyGeneratedClientBuildReuse(t, ctx, original, env, profiles)
	if !packaged {
		return executable, ""
	}
	distribution := filepath.Join(t.TempDir(), "go-sdk")
	script := filepath.Join(repositoryRoot(t), "scripts", "ci", "go_sdk_module.py")
	install := exec.CommandContext(ctx, "python3", "-B", script, "build", module, executable, distribution)
	install.Env = env
	if _, err := runConsumerCommand(install, false); err != nil {
		t.Fatalf("install and link the versioned SDK in an external application: %v", err)
	}
	return executable, distribution
}

func verifyGeneratedClientBuildReuse(t *testing.T, ctx context.Context, original string, environment, profiles []string) {
	t.Helper()
	// The completed build used a fresh TempDir. The byte-identical libraries
	// in the original module must now hit the same build cache. Listing only
	// staleness performs no compilation or link, so a miss cannot warm itself.
	arguments := []string{"list", "-f", "{{.ImportPath}}|{{.Stale}}"}
	want := make([]string, len(profiles))
	for index, name := range profiles {
		arguments = append(arguments, "./"+name)
		want[index] = "example.com/godj-openapi-client/" + name + "|false"
	}
	command := exec.CommandContext(ctx, "go", arguments...)
	command.Dir = original
	command.Env = append([]string(nil), environment...)
	output, err := runConsumerCommand(command, false)
	if err != nil {
		t.Fatalf("inspect external SDK build reuse: %v", err)
	}
	got := strings.Split(strings.TrimSpace(string(output)), "\n")
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatal("identical external SDK packages did not reuse the TempDir build cache")
	}
	t.Logf("external SDK build cache reused across module directories for all %d profiles", len(profiles))
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(readConsumerFile(t, filepath.Join(root, "go.mod")), []byte("module github.com/progresshans/godj\n")) {
		t.Fatal("OpenAPI consumer source is outside the expected module")
	}
	return root
}

func readConsumerFile(t *testing.T, path string) []byte {
	t.Helper()
	value, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

// Compiler output is drained even on failure, but truncated output is never
// accepted as successful evidence. The generator may emit ordinary warnings;
// the consumer executable must keep stderr empty. Credentials travel only on stdin.
func runConsumerCommand(command *exec.Cmd, requireQuietStderr bool) ([]byte, error) {
	var stdout, stderr gobuild.Capture
	command.Stdout, command.Stderr = &stdout, &stderr
	command.WaitDelay = 5 * time.Second
	if err := command.Run(); err != nil {
		if requireQuietStderr && stderr.Len() == len(stderr.Bytes()) {
			if stage := consumerFailureStage(stderr.Bytes()); stage != "" {
				return nil, fmt.Errorf("process failed: %w: consumer stage %q", err, stage)
			}
		}
		return nil, fmt.Errorf("process failed: %w: %s", err, gobuild.Summary(stdout.Bytes(), stderr.Bytes(), command.Env))
	}
	if stdout.Len() != len(stdout.Bytes()) || stderr.Len() != len(stderr.Bytes()) {
		return nil, errors.New("process output exceeded its capture limit")
	}
	if requireQuietStderr && stderr.Len() != 0 {
		return nil, fmt.Errorf("process returned diagnostic output: %s", gobuild.Summary(nil, stderr.Bytes(), command.Env))
	}
	return stdout.Bytes(), nil
}

func validateConsumerReceipt(output []byte, race bool) error {
	if err := wirejson.Scan(output, wirejson.Limits{
		Bytes: 4096, ValueDepth: 2, Values: len(requiredConsumerChecks) + 3, ObjectKeys: 2,
		ArrayValues: len(requiredConsumerChecks), StringBytes: 128, KeyBytes: 16, RejectNull: true,
	}); err != nil {
		return fmt.Errorf("generated client returned invalid completion framing: %w", err)
	}
	var receipt struct {
		Checks []string `json:"checks"`
		Race   *bool    `json:"race"`
	}
	decoder := json.NewDecoder(bytes.NewReader(output))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&receipt); err != nil {
		return fmt.Errorf("generated client did not return a valid completion receipt: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errors.New("generated client returned trailing output")
	}
	if receipt.Race == nil || *receipt.Race != race {
		return errors.New("generated client was not built in the parent's race mode")
	}
	got := slices.Clone(receipt.Checks)
	want := slices.Clone(requiredConsumerChecks)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		return errors.New("generated client completion receipt omitted, duplicated, or replaced required checks")
	}
	return nil
}

func regularTree(root string) (map[string][]byte, error) {
	files := make(map[string][]byte)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return errors.New("consumer input tree contains a non-regular file")
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		value, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(name)] = value
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, errors.New("consumer input tree is empty")
	}
	return files, nil
}

func sameRegularTree(expected, actual string) error {
	want, err := regularTree(expected)
	if err != nil {
		return err
	}
	got, err := regularTree(actual)
	if err != nil {
		return err
	}
	if len(got) != len(want) {
		return errors.New("generated file set differs")
	}
	for name, expected := range want {
		actual, exists := got[name]
		if !exists || !bytes.Equal(expected, actual) {
			return fmt.Errorf("generated file %s differs", name)
		}
	}
	return nil
}

func copyRegularTree(source, destination string) error {
	files, err := regularTree(source)
	if err != nil {
		return err
	}
	for name, contents := range files {
		path := filepath.Join(destination, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, contents, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func TestConsumerReceiptRejectsMissingFalseOrTruncatedCompletion(t *testing.T) {
	complete, err := json.Marshal(struct {
		Checks []string `json:"checks"`
		Race   bool     `json:"race"`
	}{requiredConsumerChecks, consumerRaceEnabled})
	if err != nil {
		t.Fatal(err)
	}
	if err := validateConsumerReceipt(complete, consumerRaceEnabled); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range [][]byte{
		nil, []byte(`{}`), []byte(`{"checks":[],"race":false}`),
		complete[:len(complete)-1], append(slices.Clone(complete), []byte("\n{}")...),
		[]byte(strings.Replace(string(complete), requiredConsumerChecks[0], requiredConsumerChecks[1], 1)),
		[]byte(strings.Replace(string(complete), `"race":`, `"unknown":`, 1)),
		[]byte(strings.Replace(string(complete), `"race":`, `"race":false,"race":`, 1)),
		[]byte(strings.Replace(string(complete), `"checks":`, `"checks":[],"checks":`, 1)),
	} {
		if err := validateConsumerReceipt(invalid, consumerRaceEnabled); err == nil {
			t.Fatal("invalid consumer completion was accepted")
		}
	}
	if err := validateConsumerReceipt(complete, !consumerRaceEnabled); err == nil {
		t.Fatal("child race mismatch was accepted")
	}
}

func TestGeneratedTreeCheckRejectsChangedMissingAndUnexpectedFiles(t *testing.T) {
	root := t.TempDir()
	expected, actual := filepath.Join(root, "expected"), filepath.Join(root, "actual")
	if err := os.Mkdir(expected, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(expected, "client.go"), []byte("package client\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyRegularTree(expected, actual); err != nil {
		t.Fatal(err)
	}
	if err := sameRegularTree(expected, actual); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(actual, "client.go"), []byte("package changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := sameRegularTree(expected, actual); err == nil {
		t.Fatal("changed generated code passed drift validation")
	}
	if err := os.Rename(filepath.Join(actual, "client.go"), filepath.Join(actual, "unexpected.go")); err != nil {
		t.Fatal(err)
	}
	if err := sameRegularTree(expected, actual); err == nil {
		t.Fatal("same-size changed generated file roster passed drift validation")
	}
	// Empty files still have identities; missing keys must not equal empty bytes.
	if err := os.WriteFile(filepath.Join(expected, "client.go"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(actual, "unexpected.go"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := sameRegularTree(expected, actual); err == nil {
		t.Fatal("renamed empty generated file passed drift validation")
	}
}

func TestConsumerProcessRejectsFailureDiagnosticsTruncationAndCancellation(t *testing.T) {
	for _, mode := range []string{"exit", "stderr", "overflow", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			if mode == "cancel" {
				cancel()
			}
			command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestConsumerProcessFixture$")
			command.Env = testenv.With(os.Environ(), map[string]string{"GODJ_API_CONSUMER_PROCESS_FIXTURE": mode})
			if _, err := runConsumerCommand(command, true); err == nil {
				t.Fatal("unsuccessful child evidence was accepted")
			}
		})
	}
}

func TestConsumerProcessFixture(t *testing.T) {
	switch os.Getenv("GODJ_API_CONSUMER_PROCESS_FIXTURE") {
	case "exit":
		os.Exit(3)
	case "stderr":
		_, _ = os.Stderr.WriteString("fixture diagnostic\n")
		os.Exit(0)
	case "overflow":
		_, _ = os.Stdout.Write(bytes.Repeat([]byte("x"), 256<<10))
		os.Exit(0)
	}
}
