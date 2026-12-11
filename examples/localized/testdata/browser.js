async (page, {base, cases}) => {
  const browser = page.context().browser();
  const groups = [...new Set(cases.map(row => row.locale))];
  const observed = await Promise.all(groups.map(async locale => {
    const context = await browser.newContext({locale});
    try {
      const tab = await context.newPage();
      const rows = [];
      for (const {count} of cases.filter(row => row.locale === locale)) {
        const response = await tab.goto(`${base}/?count=${count}`);
        const values = await tab.evaluate(() => Object.fromEntries(
          ['count', 'action', 'state', 'books', 'reserved', 'added'].map(id => [id, document.getElementById(id).textContent])
        ));
        rows.push({...values, locale, status: response.status(), title: await tab.title(),
          lang: await tab.locator('html').getAttribute('lang'), header: await response.headerValue('content-language')});
      }
      return rows;
    } finally {
      await context.close();
    }
  }));
  return {chromium: browser.version(), rows: observed.flat()};
}
