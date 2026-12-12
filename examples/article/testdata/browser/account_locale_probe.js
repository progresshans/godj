async (page, {origin}) => {
  const browser = page.context().browser();
  const url = origin + "/account/login/";
  const marker = "Reader <example> & guest";
  const contexts = [];

  async function observe(locale, zone, preference) {
    const context = await browser.newContext({locale, timezoneId: zone});
    contexts.push(context);
    const tab = await context.newPage();
    const initial = await tab.goto(url);
    const form = tab.locator('form[action="/account/login/"]');
    const first = {
      status: initial.status(),
      language: await tab.locator("html").getAttribute("lang"),
      header: await initial.headerValue("content-language"),
      vary: (await initial.headerValue("vary")).toLowerCase().split(",").map(s => s.trim()).sort(),
      title: await tab.title(),
      submit: await form.getByRole("button").innerText(),
      username_label: await form.locator('label[for="id_username"]').innerText(),
      password_label: await form.locator('label[for="id_password"]').innerText(),
      csrf_present: Boolean(await form.locator('input[name="csrfmiddlewaretoken"]').inputValue()),
    };
    await form.locator('[name="username"]').fill(marker);
    // Reach server-side validation with the actual form and its CSRF token.
    await form.evaluate(node => { node.noValidate = true; });
    const posted = tab.waitForResponse(r => r.url() === url && r.request().method() === "POST");
    await form.getByRole("button").click();
    const response = await posted;
    const error = form.locator('[data-error-field="password"][data-error-code="required"]');
    await error.waitFor();
    const rejected = {
      status: response.status(),
      header: await response.headerValue("content-language"),
      language: await tab.locator("html").getAttribute("lang"),
      code: await error.getAttribute("data-error-code"),
      text: await error.innerText(),
      echoed: await form.locator('[name="username"]').inputValue(),
      cache: await response.headerValue("cache-control"),
    };
    const missingToken = await context.request.post(url, {form: {username: marker}});
    // The account page disallows scripts and connections. Open the API as a
    // separate document in the same browser session, as a direct client can.
    const apiResponse = await tab.goto(origin + "/api/account/csrf/");
    const api = {status: apiResponse.status(), code: (await apiResponse.json()).code};
    await context.addCookies([{name: "godj_language", value: preference, url: origin}]);
    const switched = await tab.goto(url);
    return {first, rejected, missing_token: missingToken.status(), api,
      cookie: {language: await tab.locator("html").getAttribute("lang"),
        header: await switched.headerValue("content-language"), title: await tab.title()}};
  }

  try {
    const [english, korean] = await Promise.all([
      observe("en-US", "America/New_York", "ko"),
      observe("ko-KR", "Asia/Seoul", "en"),
    ]);
    return {en: english, ko: korean};
  } finally {
    await Promise.all(contexts.map(context => context.close()));
  }
}
