// An isolated session reads the same real SQLite objects in three languages.
// Only unsaved rows change in the browser during this probe.
async (page) => {
    const origin = new URL(page.url()).origin;
    if (!origin.startsWith("http://127.0.0.1:")) throw new Error("expected local Admin fixture");
    const browser = page.context().browser();
    const context = await browser.newContext({extraHTTPHeaders: {"Accept-Language": "fr-CA"}});
    context.setDefaultTimeout(10000);
    context.setDefaultNavigationTimeout(20000);
    const formButton = p => p.locator("main form > button[type=submit]");
    const edit = origin + "/admin/tickets/change/?id=1";
    try {
        const fr = await context.newPage();
        await fr.goto(origin + "/admin/login/?next=/admin/");
        const login = await fr.locator("main h1").innerText();
        const user = fr.getByRole("textbox", {name: "Nom d’utilisateur", exact: true});
        await user.fill("editor");
        await fr.getByLabel("Mot de passe", {exact: true}).fill("incorrect");
        await fr.getByRole("button", {name: login, exact: true}).click();
        const invalid = await fr.locator("[data-login-error]").innerText();
        await fr.getByLabel("Mot de passe", {exact: true}).fill("demo-password");
        await fr.getByRole("button", {name: login, exact: true}).click();
        await fr.waitForURL(origin + "/admin/");
        const home = await fr.locator("header h1").innerText();
        const ko = await context.newPage();
        const en = await context.newPage();
        await Promise.all([ko.setExtraHTTPHeaders({"Accept-Language":"ko-KR"}), en.setExtraHTTPHeaders({"Accept-Language":"en-US"})]);
        const pages = [fr,ko,en];
        const editors = await Promise.all(pages.map(async p => {
            const res = await p.goto(edit);
            const doc = await p.locator("html").getAttribute("lang");
            const heading = await p.locator("main h1").innerText();
            const html = await formButton(p).innerText();
            const logout = await p.locator("[data-admin-logout] button").innerText();
            const subject = await p.locator('input[name=subject]').inputValue();
            return [res.status(),res.headers()["content-language"],doc,heading,html,logout,subject];
        }));
        const choices = fr.locator('[data-field-name="labels"]');
        const status = choices.locator("[data-choice-status]");
        await choices.locator("[data-choice-next]").click();
        await fr.waitForFunction(() => document.querySelector('[data-field-name="labels"] [data-choice-status]').textContent.startsWith("Page 2."));
        const second = await status.innerText();
        const selectedBefore = await choices.locator("select").inputValue();
        const match = "**/admin/tickets/change/choices/labels/**";
        await fr.route(match, route => route.abort());
        await choices.getByRole("button", {name:"Rechercher", exact:true}).click();
        await fr.waitForFunction(() => document.querySelector('[data-field-name="labels"] [data-choice-status]').textContent.startsWith("Impossible"));
        const failed = await status.innerText();
        await fr.unroute(match);
        await choices.getByRole("button", {name:"Rechercher", exact:true}).click();
        await fr.waitForFunction(() => document.querySelector('[data-field-name="labels"] [data-choice-status]').textContent.startsWith("Page 1."));
        const recovered = await status.innerText();
        const selectedAfter = await choices.locator("select").inputValue();

        await ko.goto(origin + "/admin/categories/change/?id=1");
        const rows = ko.locator('[data-inline-prefix="tickets"]');
        const add = rows.getByRole("button", {name:"항목 추가",exact:true});
        await add.click();
        await add.click();
        const before = await rows.locator('[data-inline-row="2"] > legend').innerText();
        await rows.getByRole("button", {name:"2번 항목 제거",exact:true}).click();
        const after = await rows.locator('[data-inline-row="1"] > legend').innerText();
        const remove = await rows.locator('[data-inline-row="1"] [data-inline-remove]').getAttribute("aria-label");
        const remaining = await rows.locator('[name="tickets-TOTAL_FORMS"]').inputValue();
        await ko.goto(edit);
        const stored = await ko.locator('input[name="subject"]').inputValue();

        const plain = await browser.newContext({javaScriptEnabled:false,locale:"fr-CA"});
        let baseline;
        try {
            await plain.addCookies(await context.cookies());
            const reader = await plain.newPage();
            await reader.goto(edit);
            const box = reader.locator('[data-field-name="labels"]');
            baseline = [await box.locator("[data-choice-status]").innerText(), await box.locator("[data-choice-controls]").isHidden(),
                await formButton(reader).innerText(), await box.locator("select").inputValue()];
        } finally { await plain.close(); }
        return {login,invalid,home,editors,choices:[second,failed,recovered,selectedBefore,selectedAfter],
            inline:[before,after,remove,remaining,stored],baseline};
    } finally { await context.close(); }
}
