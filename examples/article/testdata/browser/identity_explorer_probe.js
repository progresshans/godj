async (sessionPage, fixture) => {
  const origin = new URL(sessionPage.url()).origin;
  const documentPath = "/api/identity/openapi.json";
  let page = sessionPage;

  async function readWire(response, label) {
    try {
      return {response, text: await response.text()};
    } catch (error) {
      throw new Error(label + ": " + error.message);
    }
  }

  async function openIdentity(role) {
    // A fetch from the outgoing document can have the same URL. Its response
    // belongs to that document and can disappear when navigation commits.
    if (page !== sessionPage) await page.close();
    page = await sessionPage.context().newPage();
    const raw = page.waitForResponse(r => r.url() === origin + documentPath &&
      r.request().method() === "GET" && r.request().resourceType() === "fetch")
      .then(r => readWire(r, role + " GET " + documentPath));
    const [html, {response, text}] = await Promise.all([page.goto(origin + "/docs/identity/"), raw]);
    if (html.status() !== 200 || response.status() !== 200 ||
        await page.getByRole("link", {name: "OpenAPI JSON"}).getAttribute("href") !== documentPath) {
      throw new Error("The Identity explorer did not load its protected document.");
    }
    return {page_status: html.status(), schema_status: response.status(), document: text};
  }
  const editor = await openIdentity("editor"), schema = JSON.parse(editor.document);
  const csrfHeader = schema.components.securitySchemes.csrfHeader.name.toLowerCase();
  const collection = "/api/identity/groups/", detail = collection + "{id}/";
  const requests = [];
  let role = "editor";

  async function send(method, template, id, revision, name) {
    const operation = schema.paths[template][method.toLowerCase()];
    const nav = page.getByRole("navigation", {name: "Operations", exact: true});
    await nav.getByRole("button", {name: method + " " + operation.summary, exact: true}).click();
    if (id) await page.getByLabel("id · path (required)", {exact: true}).fill(id);
    if (revision) await page.getByLabel("If-Revision · header (required)", {exact: true}).fill(revision);
    if (name) await page.getByLabel("JSON body").fill(JSON.stringify({fields: {name}}));
    const path = id ? collection + id + "/" : collection;
    const pending = page.waitForResponse(r => r.url() === origin + path && r.request().method() === method &&
      r.request().resourceType() === "fetch").then(r => readWire(r, role + " " + method + " " + path));
    const [{response, text}] = await Promise.all([pending, page.getByRole("button", {name: "Send request", exact: true}).click()]);
    await page.waitForFunction(({text, status}) => !document.getElementById("response").hidden &&
      document.getElementById("response-status").textContent === "HTTP " + status &&
      document.getElementById("response-body").textContent === text, {text, status: response.status()});
    const displayed = await page.locator("#headers").evaluate(list => Array.from(list.querySelectorAll("dt"),
      key => [key.textContent.toLowerCase(), key.nextElementSibling.textContent]));
    const headers = new Map(displayed), wire = response.headers();
    if (displayed.length !== headers.size || headers.has(csrfHeader) || headers.has("set-cookie")) {
      throw new Error("Duplicate or credential-bearing response header in Identity explorer.");
    }
    const received = wire.revision ?? null, shown = headers.get("revision") ?? null;
    if (shown !== received) throw new Error("HTTP Revision was " + received + " but the explorer displayed " + (shown ?? "(missing)"));
    requests.push({role, method, path, status: response.status(), sent: response.request().headers()["if-revision"] ?? null,
      received, displayed: shown, csrf_received: Boolean(wire[csrfHeader])});
    // Read integers from their original JSON text, including IDs above the safe Number range.
    const body = JSON.parse(text, (_key, value, context) => typeof value === "number" ? context.source : value);
    return {status: response.status(), revision: shown, body};
  }

  const list = await send("GET", collection);
  const group = list.body.items.find(item => item.fields.name === "Explorer revision draft");
  if (!group) throw new Error("The documented list did not return the editable group.");
  const id = group.id;
  const first = await send("GET", detail, id);
  if (first.status !== 200 || first.revision !== "9007199254740993" || first.body.revision !== first.revision) {
    throw new Error("The Identity explorer did not preserve the original revision.");
  }
  const saved = await send("PATCH", detail, id, first.revision, "Explorer revision saved");
  if (saved.status !== 200 || saved.revision !== "9007199254740994" || saved.body.revision !== saved.revision) {
    throw new Error("The confirmed edit did not return the next revision.");
  }
  const stale = await send("PATCH", detail, id, first.revision, "Stale explorer draft");
  const again = await send("GET", detail, id);
  if (stale.status !== 412 || stale.body.code !== "revision_conflict" || stale.revision !== null ||
      again.revision !== saved.revision || again.body.fields.name !== "Explorer revision saved") {
    throw new Error("The stale edit did not preserve the confirmed group.");
  }
  await sessionPage.context().clearCookies();
  await sessionPage.goto(origin + "/admin/login/");
  await sessionPage.getByLabel("Username", {exact: true}).fill("explorer-group-reader");
  await sessionPage.getByLabel("Password", {exact: true}).fill(fixture.group_reader);
  const login = sessionPage.waitForResponse(r => r.url() === origin + "/admin/login/" && r.request().method() === "POST");
  await sessionPage.getByRole("button", {name: "Sign in", exact: true}).click();
  if ((await login).status() !== 302) throw new Error("Cannot log in as the group reader.");
  const articlePage = await sessionPage.request.get(origin + "/docs/api/");
  const reader = await openIdentity("group_reader");
  if (articlePage.status() !== 403 || reader.document !== editor.document) throw new Error("Incorrect group reader scope.");
  role = "group_reader";
  const read = await send("GET", detail, id);
  const nav = page.getByRole("navigation", {name: "Operations", exact: true});
  await nav.getByRole("button", {name: "PATCH " + schema.paths[detail].patch.summary, exact: true}).click();
  const canWrite = await page.getByRole("button", {name: "Send request", exact: true}).isVisible();
  if (read.status !== 200 || read.revision !== saved.revision || canWrite || !await page.locator("#access-note").isVisible()) {
    throw new Error("The group reader must see the committed group and its read-only form policy.");
  }
  await page.close();
  return {...editor, requests, id, initial: first.revision, saved: saved.revision, name: again.body.fields.name,
    conflict: stale.body.code, group_reader: {page_status: reader.page_status, schema_status: reader.schema_status,
      article_status: articlePage.status(), write_form: canWrite}};
}
