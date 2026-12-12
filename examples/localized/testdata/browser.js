async (page, {base, cases}) => {
  const browser = page.context().browser();
  const groups = [...new Set(cases.map(row => row.locale))];
  const observed = await Promise.all(groups.map(async locale => {
    const context = await browser.newContext({locale});
    try {
      const tab = await context.newPage();
      const rows = [];
      for (const {count, zone} of cases.filter(row => row.locale === locale)) {
        const url = new URL("/", base);
        url.searchParams.set("count", count);
        if (zone !== "UTC") url.searchParams.set("tz", zone);
        const response = await tab.goto(url.href);
        const values = await tab.evaluate(() => Object.fromEntries(
          ['count', 'action', 'state', 'books', 'reserved', 'added', 'due-label', 'due'].map(id => [id, document.getElementById(id).textContent])
        ));
        const deadline = tab.locator('time#due');
        rows.push({...values, locale,
          utc: await deadline.getAttribute('data-value'), html_time: await deadline.getAttribute('datetime'), zone: await deadline.getAttribute('data-time-zone'),
          offset: await deadline.getAttribute('data-utc-offset'), status: response.status(), title: await tab.title(),
          lang: await tab.locator('html').getAttribute('lang'), header: await response.headerValue('content-language')});
      }
      const validation = [];
      await tab.goto(base + "/?tz=Asia%2FSeoul");
      for (const input of ["", "book", "-1", "22"]) {
        await tab.locator("form[data-book-count] [name=count]").fill(input);
        const [response] = await Promise.all([tab.waitForNavigation(),
          tab.locator("form[data-book-count] button[type=submit]").click()]);
        const rendered = await tab.evaluate(() => {
          const form = document.querySelector("form[data-book-count]");
          const control = form.elements.namedItem("count");
          return {input: control.value, invalid: control.getAttribute("aria-invalid"),
            describedby: control.getAttribute("aria-describedby"), input_zone: form.elements.namedItem("tz").value,
            error_target: !!document.getElementById("count-errors"),
            errors: Array.from(document.querySelectorAll("[data-count-error]"),
              e => ({code: e.dataset.countError, language: e.lang, text: e.textContent})),
            count: document.getElementById("count")?.textContent ?? null, lang: document.documentElement.lang};
        });
        validation.push({...rendered, locale, status: response.status(), header: await response.headerValue("content-language")});
      }
      return {rows, validation};
    } finally {
      await context.close();
    }
  }));
  return {chromium: browser.version(), rows: observed.flatMap(g => g.rows), validation: observed.flatMap(g => g.validation)};
}
