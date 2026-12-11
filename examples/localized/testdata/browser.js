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
      return rows;
    } finally {
      await context.close();
    }
  }));
  return {chromium: browser.version(), rows: observed.flat()};
}
