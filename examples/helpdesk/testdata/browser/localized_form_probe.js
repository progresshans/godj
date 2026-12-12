// Two open Admin pages share a session and keep independent language headers.
async (page, id) => {
    const origin = new URL(page.url()).origin;
    if (!origin.startsWith("http://127.0.0.1:") || !/^[1-9][0-9]*$/.test(id)) {
        throw new Error("unexpected local ticket");
    }
    const change = origin + "/admin/tickets/change/?id=" + id;
    const api = origin + "/api/tickets/" + id + "/";
    const fr = await page.context().newPage();
    const en = await page.context().newPage();
    const field = (p, name) => p.locator('main form [name="' + name + '"]');
    const names = ["expected_cost", "service_on", "service_at", "due_at"];
    const controls = p => Promise.all(names.map(name => field(p, name).inputValue()));
    const record = async p => {
        const response = await p.request.get(api);
        if (response.status() !== 200) throw new Error("ticket API failed");
        const {ticket} = await response.json();
        return names.map(name => ticket[name]);
    };
    const messages = p => p.locator("main [data-error-field]").evaluateAll(nodes =>
        nodes.map(n => {
            const form = n.closest("form");
            const input = form.elements.namedItem(n.dataset.errorField);
            const refs = (input.getAttribute("aria-describedby") || "").split(/\s+/);
            const associated = input.getAttribute("aria-invalid") === "true" &&
                refs.some(ref => document.getElementById(ref)?.contains(n));
            return [n.dataset.errorField, n.dataset.errorCode, n.textContent, n.lang, associated];
        }).sort((a,b) => a[0].localeCompare(b[0])));
    const submit = (p, name = p === fr ? "Enregistrer" : "Save") => Promise.all([
        p.waitForNavigation(),
        p.locator("main form").getByRole("button", {name, exact: true}).click(),
    ]);
    try {
        await Promise.all([fr.setExtraHTTPHeaders({"Accept-Language":"fr"}), en.setExtraHTTPHeaders({"Accept-Language":"en-US"})]);
        const [frenchPage, englishPage] = await Promise.all([fr.goto(change), en.goto(change)]);
        const languages = [frenchPage.headers()["content-language"], englishPage.headers()["content-language"]];
        if (languages.join() !== "fr,en" || !frenchPage.headers().vary.toLowerCase().includes("accept-language")) {
            throw new Error("unexpected form languages or Vary: " + JSON.stringify([languages, frenchPage.headers().vary]));
        }
        if (await field(fr,"expected_cost").getAttribute("type") !== "text" ||
            await field(fr,"service_on").getAttribute("placeholder") !== "DD/MM/YYYY") {
            throw new Error("a browser control would reject or mislabel localized input");
        }
        const chrome = await Promise.all([fr, en].map(p => p.evaluate(() => [
            document.documentElement.lang, document.querySelector("header > a").textContent,
            document.querySelector("[data-admin-logout] button").textContent,
            document.querySelector('main form > button[type="submit"]').textContent,
        ])));
        const before = await record(fr);
        await field(fr,"expected_cost").fill("1\u202f234,50");
        await field(fr,"service_on").fill("31/02/2026");
        await field(en,"expected_cost").fill("many");
        await field(en,"service_on").fill("2026-02-31");
        await Promise.all([submit(fr), submit(en)]);
        const validation = await Promise.all([messages(fr), messages(en)]);
        const englishRejected = (await controls(en)).slice(0,2);
        const errors = await fr.locator("main [data-error-field]").evaluateAll(nodes =>
            nodes.map(n => [n.dataset.errorField, n.dataset.errorCode]).sort());
        const rejected = (await controls(fr)).slice(0,2);
        if (rejected[0] !== "1\u202f234,50" || rejected[1] !== "31/02/2026" ||
            JSON.stringify(errors) !== JSON.stringify([["expected_cost","invalid"],["service_on","invalid"]]) ||
            JSON.stringify(await record(fr)) !== JSON.stringify(before)) {
            throw new Error("invalid localized input changed the ticket or lost the submitted text: " + JSON.stringify({errors,rejected}));
        }
        await field(fr,"expected_cost").fill("1\u00a0234,50");
        await field(fr,"service_on").fill("11/12/2026");
        await field(fr,"service_at").fill("15:04:05.123456");
        await field(fr,"due_at").fill("11/12/2026 15:04:05.123456");
        await submit(fr);
        if (new URL(fr.url()).pathname !== "/admin/tickets/") {
            throw new Error("localized edit did not save: " + await fr.locator("main [data-error-code]").allTextContents());
        }
        const listText = await fr.locator("main").innerText();
        if (!listText.includes("1\u00a0234,50") || !listText.includes("11 décembre 2026")) {
            throw new Error("the Admin list did not render the saved values in French");
        }
        const readCells = p => p.locator('tr[data-object-id="' + id + '"]').evaluate(row => {
            const headers = Array.from(row.closest("table").tHead.rows[0].cells);
            return ["service_on", "service_at", "due_at"].map(name => {
                const index = headers.findIndex(h => h.dataset.listField === name);
                const value = row.cells[index].querySelector("time");
                return [value.lang, value.textContent, value.dateTime, value.dataset.value, value.dataset.timeZone || "", value.dataset.utcOffset || ""];
            });
        });
        await en.goto(origin + "/admin/tickets/");
        const read = await Promise.all([readCells(fr), readCells(en)]);
        await fr.getByRole("link", {name:"Edit multiple tickets", exact:true}).click();
        const formset = await Promise.all(["tickets-0-expected_cost","tickets-0-service_on","tickets-INITIAL_FORMS"]
            .map(name => field(fr,name).inputValue()));
        await field(fr,"tickets-0-service_on").fill("31/02/2026");
        await submit(fr,"Edit multiple tickets");
        const rowValidation = await messages(fr);
        const rowInput = await field(fr,"tickets-0-service_on").inputValue();
        await Promise.all([fr.goto(change), en.goto(change)]);
        return {languages, chrome, rejected, englishRejected, errors, validation, formset, rowValidation, rowInput, read, french:await controls(fr), english:await controls(en), wire:await record(en)};
    } finally {
        await Promise.all([fr.close(), en.close()]);
    }
}
