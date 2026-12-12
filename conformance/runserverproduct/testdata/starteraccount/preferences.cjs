const assert = require("node:assert/strict");
const reference = require("../../../../i18n/testdata/django61-account-preferences.json");

async function post(page, form, expected) {
    const action = new URL(await form.getAttribute("action"), page.url()).href;
    const [response] = await Promise.all([
        page.waitForResponse(r => r.url() === action && r.request().method() === "POST"),
        form.locator('button[type="submit"]').first().click(),
    ]);
    assert.equal(response.status(), expected);
    await page.waitForLoadState("domcontentloaded");
}

async function settings(page, origin) {
    const response = await page.goto(origin + "/account/preferences/");
    assert.equal(response.status(), 200);
    assert.match(response.headers()["cache-control"], /no-store/);
    await page.locator('body[data-account-view="preferences"]').waitFor();
    const form = page.locator("main form");
    assert.ok(await form.locator('[name="csrfmiddlewaretoken"]').inputValue());
    return form;
}

async function setValues(page, form, language, zone, status) {
    await form.locator('[name="language"]').selectOption(language);
    await form.locator('[name="timezone"]').fill(zone);
    await post(page, form, status);
}

async function appointment(page, url, lang) {
    const response = await page.goto(url);
    if (response.status() !== 200) {
        // Report the failing representation without leaking a body, URL or session.
        const kind = url.endsWith("/print/") ? "print" : "page";
        process.stderr.write("appointment " + kind + " expected 200 received " + response.status() + "\n");
    }
    assert.equal(response.status(), 200);
    assert.match(response.headers()["cache-control"], /no-store/);
    const headers = await response.headersArray();
    const varies = headers.filter(h => h.name.toLowerCase() === "vary")
        .flatMap(h => h.value.split(",")).map(v => v.trim().toLowerCase());
    for (const name of ["accept-language", "cookie"]) {
        assert.equal(varies.filter(value => value === name).length, 1);
    }
    const audience = headers.filter(h => h.name.toLowerCase() === "content-language");
    assert.deepEqual(audience.map(h => h.value), [lang]);
    const field = page.locator("main time");
    const observed = {
        language: await page.locator("html").getAttribute("lang"),
        zone: await field.getAttribute("data-zone"), offset: await field.getAttribute("data-offset"),
        text: await field.innerText(), utc: await field.getAttribute("data-value"),
    };
    assert.deepEqual(observed, {language: lang, ...reference.read[lang], utc: reference.utc});
    return observed;
}

async function view(page, origin, lang) {
    const url = origin + "/account/appointment/";
    const observed = await appointment(page, url, lang);
    const print = await appointment(page, url + "print/", lang);
    assert.deepEqual(print, observed);
    const api = await page.request.get(origin + "/api/appointment/");
    assert.equal(api.status(), 200);
    assert.equal(api.headers()["content-language"], undefined);
    observed.wire = await api.json();
    assert.equal(observed.wire, reference.utc);
    observed.print = print;
    return observed;
}

async function createAppointment(admin, origin) {
    const response = await admin.goto(origin + "/admin/appointment/add/");
    assert.equal(response.status(), 200);
    const form = admin.locator('form:has([name="starts_at"])');
    await form.locator('[name="title"]').fill("Team appointment");
    const input = form.locator('[name="starts_at"]');
    const rejected = [];
    for (const [raw, expected] of Object.entries(reference.inputs)) {
        await input.fill(raw);
        if (expected.error) {
            await post(admin, form, 200);
            const fieldError = form.locator('[data-error-field="starts_at"]');
            assert.equal(await fieldError.getAttribute("data-error-code"), expected.error);
            assert.equal(await input.inputValue(), raw);
            assert.equal((await admin.request.get(origin + "/api/appointment/")).status(), 404);
            rejected.push(raw);
        } else {
            await post(admin, form, 302);
            await admin.locator('body[data-admin-view="list"]').waitFor();
        }
    }
    return rejected;
}

async function exercisePreferences(admin, member, origin, phase) {
    const pages = [admin, member];
    for (const page of pages) {
        await page.context().addCookies([{name: "godj_language", value: "fr", url: origin}]);
    }
    const forms = await Promise.all(pages.map(page => settings(page, origin)));
    const langs = ["en", "ko"];
    const evidence = {};
    if (phase === "initial") {
        for (const form of forms) {
            assert.equal(await form.locator('[name="language"]').inputValue(), "");
            assert.equal(await form.locator('[name="timezone"]').inputValue(), "");
        }
        const missingToken = await member.request.post(origin + "/account/preferences/", {form: {
            expected_revision: await forms[1].locator('[name="expected_revision"]').inputValue(),
            language: "ko", timezone: reference.read.ko.zone,
        }, maxRedirects: 0});
        assert.equal(missingToken.status(), 403);
        assert.equal(await (await settings(member, origin)).locator('[name="timezone"]').inputValue(), "");
        const tabs = await admin.context().browser().newContext({locale: "en-US", storageState: await admin.context().storageState()});
        const stale = await tabs.newPage();
        const old = await settings(stale, origin);
        const editor = await tabs.newPage();
        await editor.goto(origin + "/admin/appointment/add/");
        const oldEdit = editor.locator('form:has([name="starts_at"])');
        await oldEdit.locator('[name="title"]').fill("Stale appointment");
        await oldEdit.locator('[name="starts_at"]').fill("2026-12-11 10:04:05");
        await setValues(member, forms[1], "ko", "Mars/Olympus", 200);
        const zone = forms[1].locator('[name="timezone"]');
        assert.equal(await zone.getAttribute("aria-invalid"), "true");
        assert.equal(await member.locator("#" + await zone.getAttribute("aria-describedby")).getAttribute("data-error-code"), "invalid_timezone");
        await Promise.all(pages.map((page, i) => setValues(page, forms[i], langs[i], reference.read[langs[i]].zone, 302)));
        await setValues(stale, old, "fr", "UTC", 409);
        assert.equal(await stale.locator('[role="alert"]').getAttribute("data-error-code"), "revision_conflict");
        assert.equal(await old.locator('[name="timezone"]').inputValue(), reference.read.en.zone);
        await post(editor, oldEdit, 409);
        assert.equal((await editor.request.get(origin + "/api/appointment/")).status(), 404);
        await tabs.close();
        const current = await settings(admin, origin);
        const revision = await current.locator('[name="expected_revision"]').inputValue();
        await setValues(admin, current, "en", reference.read.en.zone, 302);
        assert.equal(await current.locator('[name="expected_revision"]').inputValue(), revision);
        evidence.rejected = await createAppointment(admin, origin);
    } else {
        for (const [i, form] of forms.entries()) {
            assert.equal(await form.locator('[name="language"]').inputValue(), langs[i]);
            assert.equal(await form.locator('[name="timezone"]').inputValue(), reference.read[langs[i]].zone);
        }
    }
    evidence.views = await Promise.all(pages.map((page, i) => view(page, origin, langs[i])));
    // Both sessions keep their own representation on a second concurrent read.
    // A failure in either round is terminal.
    const again = await Promise.all(pages.map((page, i) => view(page, origin, langs[i])));
    assert.deepEqual(again, evidence.views);
    if (phase === "restart") {
        await setValues(member, await settings(member, origin), "", "", 302);
        evidence.cleared = await view(member, origin, "fr");
        await view(admin, origin, "en");
    }
    return evidence;
}

module.exports = {exercisePreferences};
