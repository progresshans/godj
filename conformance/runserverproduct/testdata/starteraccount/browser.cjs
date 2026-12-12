const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const {exercisePreferences} = require("./preferences.cjs");

const [tools, origin, variant, phase, mailbox] = process.argv.slice(2);
const modules = path.join(tools, "node_modules");
const { chromium } = require(path.join(modules, "playwright"));
const browsers = JSON.parse(fs.readFileSync(path.join(modules, "playwright-core", "browsers.json"), "utf8"));
const expectedVersion = browsers.browsers.find(item => item.name === "chromium").browserVersion;
const operator = "operator@example.test";
const reader = "reader@example.test";
const readerPassword = "Sunlit-Cliff-812!private";
const changedPassword = "Willow-Grove-829!private";
const resetPassword = "Linen-Forest-437!private";
const custom = variant !== "default";
const loginField = custom ? "contact" : "username";
const profile = custom ? "region" : "first_name";
const active = custom ? "enabled" : "active";
const groupName = custom ? "title" : "name";
const groupGrants = custom ? "grants" : "permissions";
const grantCode = custom ? "key" : "code";
const grantName = custom ? "title" : "name";
const schemaGrant = custom ? "people.read_schema" : "godj_identity.view_user";
const noteGrant = "people.read_note";
const base = "/api/identity/";
let stage = "arguments";
let unexpectedStatus = "";
let launchDiagnostic = "";
let preferences;

async function api(page, method, route, expected, data, revision) {
    const headers = {Accept: "application/json"};
    if (method !== "GET") {
        const csrf = await page.request.get(origin + "/api/account/csrf/");
        assert.equal(csrf.status(), 204);
        const token = csrf.headers()["x-godj-csrftoken"];
        assert.ok(token);
        headers["X-GoDj-CSRFToken"] = token;
    }
    if (revision !== undefined) headers["If-Revision"] = String(revision);
    const response = await page.request.fetch(origin + route, {method, headers, data, maxRedirects: 0});
    if (response.status() !== expected) {
        unexpectedStatus = method + " " + route + " expected " + expected + " received " + response.status();
        throw new Error("unexpected HTTP status");
    }
    return response;
}

async function login(browser, name, password, accepted = true) {
    const page = await browser.newPage({locale: "en-US"});
    await page.goto(origin + "/admin/login/");
    await page.getByLabel(custom ? "Contact" : "Username", {exact: true}).fill(name);
    await page.getByLabel("Password", {exact: true}).fill(password);
    await page.getByRole("button", {name: "Sign in"}).click();
    if (accepted) {
        await page.waitForURL(origin + "/admin/");
    } else {
        await page.locator('[data-login-error="invalid_credentials"]').waitFor();
    }
    return page;
}

async function koreanAdminLogin(browser) {
    const page = await browser.newPage({locale: "ko-KR"});
    try {
        const response = await page.goto(origin + "/admin/login/");
        assert.equal(response.status(), 200);
        const form = page.locator("main form");
        const user = form.locator('input[autocomplete="username"]');
        const password = form.locator('input[type="password"]');
        assert.equal(await password.inputValue(), "");
        assert.ok(await form.locator('input[type="hidden"][name="csrfmiddlewaretoken"]').inputValue());
        return {
            language: response.headers()["content-language"],
            html: await page.locator("html").getAttribute("lang"),
            heading: await page.getByRole("heading", {level: 1}).innerText(),
            username: await user.evaluate(input => input.labels[0].textContent.trim()),
            password: await password.evaluate(input => input.labels[0].textContent.trim()),
            submit: await form.getByRole("button").innerText(),
        };
    } finally {
        await page.close();
    }
}

async function checkColumns(page, slug, fields) {
    const response = await page.goto(origin + "/admin/" + slug + "/");
    assert.equal(response.status(), 200);
    const actual = await page.locator("th[data-list-field]").evaluateAll(nodes => nodes.map(node => node.dataset.listField));
    assert.deepEqual(actual, fields);
}

async function submitProfile(page, form, expectedStatus) {
    const action = new URL(await form.getAttribute("action"), page.url()).href;
    const [response] = await Promise.all([
        page.waitForResponse(result => result.url() === action && result.request().method() === "POST"),
        form.locator(':scope > button[type="submit"]').click(),
    ]);
    if (response.status() !== expectedStatus) {
        unexpectedStatus = "profile form expected " + expectedStatus + " received " + response.status();
        throw new Error("unexpected form status");
    }
    return response;
}

function mailLink() {
    const message = JSON.parse(fs.readFileSync(path.join(mailbox, "message.json"), "utf8"));
    assert.equal(message.from, "sender@example.test");
    assert.equal(message.to, reader);
    const links = message.text.split("\n").filter(line => line.startsWith("http://"));
    assert.equal(links.length, 1);
    const link = new URL(links[0]);
    assert.equal(link.origin, origin);
    assert.match(link.pathname, /^\/account\/reset\/[A-Za-z0-9_-]+\/[A-Za-z0-9._-]+\/$/);
    return link;
}

function confirmURL(link) {
    return origin + link.pathname.replace(/\/[^/]+\/$/, "/set-password/");
}

async function requestReset(browser, email) {
    const page = await browser.newPage({locale: "en-US"});
    await page.goto(origin + "/account/reset/");
    await page.getByLabel("Email address").fill(email);
    await page.getByRole("button", {name: "Send reset link"}).click();
    await page.waitForURL(origin + "/account/reset/sent/");
    const text = await page.locator("main").innerText();
    await page.close();
    return text;
}

async function prepareReset(browser, member) {
    const unknown = await requestReset(browser, "absent@example.test");
    assert.equal(fs.existsSync(path.join(mailbox, "message.json")), false);
    assert.equal(await requestReset(browser, reader), unknown);
    const link = mailLink();
    const page = await browser.newPage({locale: "en-US"});
    const confirm = await page.goto(link.href);
    assert.equal(page.url(), confirmURL(link));
    assert.equal(confirm.headers()["cache-control"], "no-store");
    assert.equal(confirm.headers()["referrer-policy"], "no-referrer");
    await page.locator('body[data-account-view="reset-confirm"]').waitFor();
    await page.context().storageState({path: path.join(mailbox, "proof.json")});
    await member.context().storageState({path: path.join(mailbox, "member.json")});
    await page.close();
}

async function completeReset(browser) {
    const link = mailLink();
    const proof = await browser.newContext({locale: "en-US", storageState: path.join(mailbox, "proof.json")});
    const existing = await browser.newContext({locale: "en-US", storageState: path.join(mailbox, "member.json")});
    const session = await existing.newPage();
    await api(session, "GET", "/api/account/csrf/", 204);
    const page = await proof.newPage();
    await page.goto(confirmURL(link));
    await page.locator('body[data-account-view="reset-confirm"]').waitFor();
    await page.getByLabel("New password", {exact: true}).fill(resetPassword);
    await page.getByLabel("New password confirmation", {exact: true}).fill(resetPassword);
    await page.getByRole("button", {name: "Reset password"}).click();
    await page.waitForURL(origin + "/account/reset/complete/");
    await api(session, "GET", "/api/account/csrf/", 403);
    const signedOutSettings = await session.request.get(origin + "/account/preferences/", {maxRedirects: 0});
    assert.equal(signedOutSettings.status(), 302);
    assert.match(signedOutSettings.headers().location, /^\/account\/login\//);
    await page.goto(link.href);
    await page.locator('body[data-account-view="reset-invalid"]').waitFor();
    await Promise.all([proof.close(), existing.close()]);
    const old = await login(browser, reader, changedPassword, false);
    await old.close();
    return login(browser, reader, resetPassword);
}

async function chooseDocumentRelation(form, field, term, id) {
    const select = form.locator('select[name="' + field + '"]');
    const option = select.locator('option[value="' + id + '"]');
    if (!await option.count()) {
        const chooser = form.locator('[data-field-name="' + field + '"][data-choice-url]');
        await chooser.getByRole("searchbox").fill(term);
        await option.waitFor({state: "attached"});
    }
    await select.selectOption(String(id));
}

async function exerciseDocuments(browser) {
    stage = "login with the provisioned document account";
    const admin = await login(browser, operator, "Slate-Meadow-946!private");
    const accounts = base + "accounts/";
    const listing = async () => (await api(admin, "GET", accounts, 200)).json();
    const upload = (form, content, name = "reader.txt") => form.locator('input[type="file"][name="document"]').setInputFiles({
        name, mimeType: "text/plain", buffer: Buffer.from(content),
    });
    const before = await listing();
    assert.equal(before.items.find(row => row.fields.contact === operator).fields.document, "documents/operator.txt");
    if (phase === "initial") {
        stage = "required file on account creation";
        assert.equal(before.count, 1);
        const permission = await (await api(admin, "POST", base + "permissions/", 201, {fields: {key: schemaGrant, title: "Read schema"}})).json();
        const group = await (await api(admin, "POST", base + "groups/", 201, {fields: {title: "Schema readers", grants: [permission.id]}})).json();
        const fields = {contact: reader, region: "Initial", teams: [group.id], grants: [permission.id]};
        for (const input of [fields, {...fields, document: "documents/operator.txt"}]) {
            await api(admin, "POST", accounts, 400, {fields: input, credential: {password: readerPassword}});
        }
        assert.equal((await listing()).count, 1);
        await admin.goto(origin + "/admin/users/add/");
        const form = admin.locator('form:has(input[type="file"][name="document"])');
        assert.equal(await form.getAttribute("enctype"), "multipart/form-data");
        await form.locator('[name="contact"]').fill(reader);
        await form.locator('[name="region"]').fill("Initial");
        await form.locator('[name="enabled"]').check();
        await chooseDocumentRelation(form, "teams", "Schema readers", group.id);
        await chooseDocumentRelation(form, "grants", schemaGrant, permission.id);
        await form.locator('[name="password1"]').fill(readerPassword);
        await form.locator('[name="password2"]').fill(readerPassword);
        await upload(form, "starter member document\n");
        await submitProfile(admin, form, 302);
        const created = await listing();
        assert.equal(created.count, 2);
        assert.equal(created.items.find(row => row.fields.contact === reader).fields.document, "documents/reader.txt");
        const member = await login(browser, reader, readerPassword);
        stage = "document-account preferences";
        preferences = await exercisePreferences(admin, member, origin, phase);
        await member.close();
    } else {
        stage = "edit a stored document after restart";
        const target = before.items.find(row => row.fields.contact === reader);
        assert.equal(target.fields.document, "documents/reader.txt");
        await admin.goto(origin + "/admin/users/");
        await admin.locator('tr[data-object-id="' + target.id + '"]').getByRole("link", {name: "Change"}).click();
        const form = admin.locator('form:has([name="expected_revision"])');
        const changeURL = admin.url();
        await form.locator('[name="region"]').fill("Reviewed");
        await upload(form, "starter revised document\n");
        await submitProfile(admin, form, 302);
        const detail = accounts + target.id + "/";
        const revised = await (await api(admin, "GET", detail, 200)).json();
        assert.equal(revised.fields.region, "Reviewed");
        assert.notEqual(revised.fields.document, target.fields.document);
        assert.ok(revised.revision > target.revision);
        await api(admin, "PATCH", detail, 412, {fields: {region: "Stale"}}, target.revision);
        assert.equal((await (await api(admin, "GET", detail, 200)).json()).fields.document, revised.fields.document);
        stage = "reconcile a committed edit after the report sink refused it";
        await admin.goto(changeURL);
        await upload(form, "starter unreported document\n", "reconciled.txt");
        const failed = await submitProfile(admin, form, 500);
        const body = await failed.text();
        assert.ok(!body.includes("edit.json") && !body.includes("starter unreported document"));
        const committed = await (await api(admin, "GET", detail, 200)).json();
        assert.equal(committed.revision, revised.revision + 1);
        assert.equal(committed.fields.document, "documents/reconciled.txt");
        stage = "document-account preferences after restart";
        const member = await login(browser, reader, readerPassword);
        preferences = await exercisePreferences(admin, member, origin, phase);
        await member.close();
    }
    await admin.close();
}

async function exercise(browser) {
    if (variant === "document") return exerciseDocuments(browser);
    stage = "anonymous schema";
    const anonymous = await browser.newPage();
    await api(anonymous, "GET", base + "openapi.json", 403);
    assert.equal((await anonymous.request.get(origin + "/account/preferences/", {maxRedirects: 0})).status(), 302);
    await anonymous.close();
    stage = "operator login and selected Admin columns";
    const admin = await login(browser, operator, "Slate-Meadow-946!private");
    await checkColumns(admin, "users", custom ? ["id", "contact", "enabled", "root"] : ["id", "username", "email", "active", "staff", "superuser"]);
    assert.ok(await admin.locator("tbody").getByText(operator, {exact: true}).count());
    await checkColumns(admin, "groups", ["id", groupName]);
    await checkColumns(admin, "permissions", ["id", grantCode, grantName]);
    const accountPath = base + "accounts/";
    if (phase === "restart") {
        stage = "persisted reset proof after restart";
        const member = await completeReset(browser);
        stage = "account preferences after restart and password reset";
        preferences = await exercisePreferences(admin, member, origin, phase);
        await api(member, "GET", base + "openapi.json", 200);
        stage = "deactivation after reset";
        const listing = await (await api(admin, "GET", accountPath, 200)).json();
        const target = listing.items.find(row => row.fields[loginField] === reader);
        assert.equal(target.fields[profile], "Updated");
        assert.equal(target.fields[active], true);
        const detail = accountPath + target.id + "/";
        const disabled = await (await api(admin, "PATCH", detail, 200, {fields: {[active]: false}}, target.revision)).json();
        await api(member, "GET", "/api/account/csrf/", 403);
        await member.close();
        const denied = await login(browser, reader, resetPassword, false);
        await denied.close();
        stage = "delete with current revision";
        await api(admin, "DELETE", detail, 412, undefined, target.revision);
        await api(admin, "DELETE", detail, 200, undefined, disabled.revision);
        await api(admin, "GET", detail, 404);
        await admin.close();
        return;
    }
    stage = "catalog and typed account creation";
    const grant = await (await api(admin, "POST", base + "permissions/", 201, {fields: {[grantCode]: schemaGrant, [grantName]: "Read schema"}})).json();
    const group = await (await api(admin, "POST", base + "groups/", 201, {fields: {[groupName]: "Schema readers", [groupGrants]: [grant.id]}})).json();
    const fields = {[loginField]: reader, [custom ? "teams" : "groups"]: [group.id]};
    if (!custom) { fields.staff = true; fields.email = reader; }
    if (custom) {
        await api(admin, "POST", accountPath, 400, {fields, credential: {password: readerPassword}});
        const before = await (await api(admin, "GET", accountPath, 200)).json();
        assert.equal(before.count, 1);
    }
    fields[profile] = "Initial";
    const target = await (await api(admin, "POST", accountPath, 201, {fields, credential: {password: readerPassword}})).json();
    const detail = accountPath + target.id + "/";
    stage = "schema grant and model permissions";
    const member = await login(browser, reader, readerPassword);
    const schema = await (await api(member, "GET", base + "openapi.json", 200)).json();
    assert.ok(schema.paths[accountPath]);
    await api(member, "GET", accountPath, custom ? 403 : 200);
    const groupPath = base + "groups/" + group.id + "/";
    const revoked = await (await api(admin, "PATCH", groupPath, 200, {fields: {[groupGrants]: []}}, group.revision)).json();
    await api(member, "GET", base + "openapi.json", 403);
    await api(admin, "PATCH", groupPath, 200, {fields: {[groupGrants]: [grant.id]}}, revoked.revision);
    await api(member, "GET", base + "openapi.json", 200);

    stage = "password change and session revocation";
    const other = await login(browser, reader, readerPassword);
    await member.goto(origin + "/account/password/");
    await member.locator('[name="old_password"]').fill(readerPassword);
    await member.locator('[name="new_password1"]').fill(changedPassword);
    await member.locator('[name="new_password2"]').fill(changedPassword);
    await member.locator('form:has([name="old_password"]) button[type="submit"]').click();
    await member.waitForURL(origin + "/account/password/done/");
    await api(other, "GET", "/api/account/csrf/", 403);
    await other.close();
    const old = await login(browser, reader, readerPassword, false);
    await old.close();
    const current = await login(browser, reader, changedPassword);
    await api(current, "GET", base + "openapi.json", 200);
    stage = "profile revision";
    const before = await (await api(admin, "GET", detail, 200)).json();
    let directGrant;
    if (custom) {
        // A distinct grant keeps schema access dependent on the group.
        directGrant = await (await api(admin, "POST", base + "permissions/", 201, {
            fields: {[grantCode]: noteGrant, [grantName]: "Read note"},
        })).json();
    }
    await admin.goto(origin + "/admin/users/");
    await admin.locator('tr[data-object-id="' + target.id + '"]').getByRole("link", {name: "Change"}).click();
    const modelForm = admin.locator('form:has([name="expected_revision"])');
    await modelForm.locator('[name="' + profile + '"]').fill("Updated");
    if (custom) {
        stage = "profile required direct grant";
        await submitProfile(admin, modelForm, 200);
        await modelForm.locator('[data-error-field="grants"][data-error-code="required"]').waitFor();
        assert.equal(await modelForm.locator("[data-error-code]").count(), 1);
        const unchanged = await (await api(admin, "GET", detail, 200)).json();
        assert.equal(unchanged.revision, before.revision);
        assert.equal(unchanged.fields[profile], "Initial");
        assert.deepEqual(unchanged.fields.teams, [group.id]);
        assert.deepEqual(unchanged.fields.grants, []);
        stage = "search direct grants on the rejected form";
        const chooser = modelForm.locator('[data-field-name="grants"][data-choice-url]');
        const choices = new URL(await chooser.getAttribute("data-choice-url"), origin);
        assert.equal(choices.origin, origin);
        const [page] = await Promise.all([
            admin.waitForResponse(response => {
                const url = new URL(response.url());
                return response.request().method() === "GET" && url.origin === origin && url.pathname === choices.pathname &&
                    url.searchParams.get("id") === String(target.id) && url.searchParams.get("q") === noteGrant;
            }),
            chooser.getByRole("searchbox").fill(noteGrant),
        ]);
        if (page.status() !== 200) {
            unexpectedStatus = "grant search received " + page.status();
            throw new Error("unexpected choice status");
        }
        const results = await page.json();
        assert.deepEqual(results.items.map(item => item.value), [String(directGrant.id)]);
        await chooser.locator('select[name="grants"]').selectOption(String(directGrant.id));
    }
    stage = "save profile and reject stale revision";
    await submitProfile(admin, modelForm, 302);
    await admin.locator('body[data-admin-view="list"]').waitFor();
    await api(admin, "PATCH", detail, 412, {fields: {[profile]: "Stale"}}, before.revision);
    const after = await (await api(admin, "GET", detail, 200)).json();
    assert.equal(after.fields[profile], "Updated");
    assert.ok(after.revision > before.revision);
    if (custom) {
        assert.deepEqual(after.fields.teams, [group.id]);
        assert.deepEqual(after.fields.grants, [directGrant.id]);
    }
    stage = "two accounts localize the same appointment";
    preferences = await exercisePreferences(admin, current, origin, phase);
    stage = "recipient mail and exchange for a reset proof";
    await prepareReset(browser, current);
    await Promise.all([member.close(), current.close(), admin.close()]);
}

async function main() {
    assert.ok(["custom", "default", "document"].includes(variant) && ["initial", "restart"].includes(phase));
    assert.match(origin, /^http:\/\/127\.0\.0\.1:[1-9][0-9]*$/);
    stage = "Chromium executable";
    const executablePath = chromium.executablePath();
    fs.accessSync(executablePath, fs.constants.X_OK);
    stage = "Chromium launch";
    const browser = await chromium.launch({executablePath, headless: true});
    const version = browser.version();
    let adminLocale;
    try {
        stage = "Chromium version";
        launchDiagnostic = "expected " + expectedVersion + " observed " + version;
        assert.equal(version, expectedVersion);
        launchDiagnostic = "";
        stage = "Korean Admin login on the generated project";
        adminLocale = await koreanAdminLogin(browser);
        await exercise(browser);
    } finally {
        await browser.close();
    }
    process.stdout.write(JSON.stringify({variant, phase, browser_version: version, admin_locale: adminLocale, preferences}) + "\n");
}

main().catch(error => {
    // Keep credentials, cookies, form values and response bodies out of CI logs.
    const line = /(browser|preferences)\.cjs:(\d+):(\d+)/.exec(error.stack || "");
    const location = line ? " " + line[0] : "";
    if (stage === "Chromium launch") {
        const cause = /(ENAMETOOLONG|SingletonSocket|ProcessSingleton|EACCES|ENOENT|error while loading shared libraries|No usable sandbox)/i.exec(error.message || "");
        launchDiagnostic = cause ? cause[1] : "launcher rejected before the browser connected";
    }
    process.stderr.write(["Starter browser failed at " + stage + location, launchDiagnostic, unexpectedStatus].filter(Boolean).join(" | ") + "\n");
    process.exitCode = 1;
});
