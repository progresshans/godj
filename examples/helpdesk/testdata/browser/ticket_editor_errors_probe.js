// Run in the authenticated summary fixture. Its native owner checks every
// original ticket and audit after this rejected edit.
async (page) => {
    const origin = new URL(page.url()).origin;
    if (!/^http:\/\/127\.0\.0\.1:\d+$/.test(origin)) throw new Error("expected the local Helpdesk fixture");
    const input = (name) => page.locator('[name="' + name + '"]');
    async function visibleRows() {
        const initial = Number(await input("tickets-INITIAL_FORMS").inputValue());
        const total = Number(await input("tickets-TOTAL_FORMS").inputValue());
        const fields = page.locator("form fieldset[data-row]");
        if (initial < 1 || total !== initial + 2 || await fields.count() !== total) throw new Error("editor management totals differ");
        const rowIds = [], groups = [];
        for (let index = 0; index < total; index++) {
            const prefix = "tickets-" + index;
            const name = "Ticket " + (index + 1) + " of " + total;
            const group = page.getByRole("group", {name, exact: true});
            if (await fields.nth(index).getAttribute("data-row") !== prefix || await group.count() !== 1 ||
                await group.getAttribute("data-row") !== prefix || !await group.isVisible()) throw new Error("editor group lost its row or position");
            const id = await input(prefix + "-id").inputValue();
            if (index < initial) {
                if (!/^[1-9]\d*$/.test(id)) throw new Error("saved editor row omitted its identity");
                rowIds.push(id);
            } else if (id !== "") throw new Error("blank editor row unexpectedly has an identity");
            groups.push(name);
        }
        return {initial, total, row_ids: rowIds, groups};
    }
    const address = new URL("/tickets/edit/", origin);
    await page.goto(address.href);
    const original = await visibleRows();
    const reference = await input("tickets-0-external_reference").inputValue();
    await input("tickets-0-external_reference").fill("not-a-uuid");
    const posted = page.waitForResponse(response => new URL(response.url()).pathname === address.pathname && response.request().method() === "POST");
    await page.getByRole("button", {name: "Save all changes", exact: true}).click();
    const status = (await posted).status();
    const alert = page.locator('fieldset[data-row="tickets-0"]').getByRole("alert");
    await alert.first().waitFor();
    const field = await alert.first().getAttribute("data-error-field");
    const code = await alert.first().getAttribute("data-error-code");
    const fallback = await alert.first().innerText();
    if (fallback !== "Check this value." || status !== 200 || await alert.count() !== 1 || await page.getByRole("alert").count() !== 1 ||
        field !== "external_reference" || code !== "invalid" || await input("tickets-0-external_reference").inputValue() !== "not-a-uuid") {
        throw new Error("invalid UUID did not redisplay its input and row-specific error");
    }
    if (JSON.stringify(original) !== JSON.stringify(await visibleRows())) throw new Error("rejected edit changed editor identities or accessible groups");
    await input("tickets-0-external_reference").fill(reference);
    await input("tickets-0-subject").fill("");
    const requiredPost = page.waitForResponse(response => new URL(response.url()).pathname === address.pathname && response.request().method() === "POST");
    await page.getByRole("button", {name: "Save all changes", exact: true}).click();
    const requiredStatus = (await requiredPost).status();
    const required = page.locator('fieldset[data-row="tickets-0"]').getByRole("alert");
    await required.first().waitFor();
    const specific = await required.first().innerText();
    if (requiredStatus !== 200 || await page.getByRole("alert").count() !== 1 || await required.count() !== 1 ||
        await required.getAttribute("data-error-field") !== "subject" || await required.getAttribute("data-error-code") !== "required" ||
        specific !== "Enter a value." || await input("tickets-0-subject").inputValue() !== "" ||
        JSON.stringify(original) !== JSON.stringify(await visibleRows())) throw new Error("required subject lost its message, input or row");
    return {...original, post_status: status, error_row_id: original.row_ids[0], error_field: field, error_code: code,
        input_retained: true, fallback_message: fallback, specific_message: specific, required_status: requiredStatus};
}
