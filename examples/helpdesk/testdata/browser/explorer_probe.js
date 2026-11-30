async (page, scope) => {
    const origin = new URL(page.url());
    if (origin.protocol !== "http:" || origin.hostname !== "127.0.0.1" || !origin.port) throw new Error("expected the local Helpdesk fixture");
    const docs = "/docs/api/", raw = "/api/openapi.json", collection = "/api/labels/", detail = collection + "{id}/";
    const requests = [];
    const tab = await page.context().newPage();
    function check(ok, message) { if (!ok) throw new Error(message); }
    try {
        const loading = tab.waitForResponse(r => r.url() === origin.origin + raw && r.request().resourceType() === "fetch");
        const pageResponse = await tab.goto(origin.origin + docs);
        const documentResponse = await loading;
        check(pageResponse.status() === 200 && documentResponse.status() === 200, "authenticated documentation did not load");
        const source = await documentResponse.text(), schema = JSON.parse(source);
        const checksum = await tab.evaluate(async text => {
            const hash = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(text));
            return Array.from(new Uint8Array(hash), n => n.toString(16).padStart(2, "0")).join("");
        }, source);
        const operations = tab.getByRole("navigation", {name: "Operations", exact: true});
        await operations.getByRole("button").first().waitFor();
        const count = Object.values(schema.paths).flatMap(path => Object.values(path).filter(op => op.operationId)).length;
        check(schema.info.title === "Helpdesk API" && await operations.getByRole("button").count() === count, "the explorer and published operations differ");
        check(await tab.getByRole("link", {name: "OpenAPI JSON"}).getAttribute("href") === raw, "different raw document link");
        const csrf = schema.components.securitySchemes.csrfHeader.name;
        const token = await documentResponse.headerValue(csrf);
        check(!!token, "the published document supplied no session CSRF token");

        async function observe(via, method, path, response, status, withCSRF) {
            const text = await response.text();
            check(response.status() === status, method + " " + path + " returned " + response.status() + ", expected " + status);
            if (via === "explorer") {
                await tab.waitForFunction(({status, text}) => !document.querySelector("#response").hidden
                    && document.querySelector("#response-status").textContent === "HTTP " + status
                    && document.querySelector("#response-body").textContent === (text || "(empty body)"), {status, text});
            }
            const body = text ? JSON.parse(text) : null;
            requests.push({via, method, path, status, csrf: withCSRF, body});
            return body;
        }
        async function send(method, template, status, {id, json, limit} = {}) {
            const operation = schema.paths[template][method.toLowerCase()];
            await operations.getByRole("button", {name: method + " " + operation.summary, exact: true}).click();
            if (id !== undefined) await tab.getByLabel("id · path (required)", {exact: true}).fill(String(id));
            if (json !== undefined) await tab.getByLabel("JSON body").fill(JSON.stringify(json));
            if (limit !== undefined) await tab.getByLabel("limit · query", {exact: true}).fill(String(limit));
            const path = template.replace("{id}", String(id)) + (limit === undefined ? "" : "?limit=" + limit);
            const pending = tab.waitForResponse(r => r.url() === origin.origin + path && r.request().method() === method);
            await tab.getByRole("button", {name: "Send request", exact: true}).click();
            const response = await pending;
            const sent = !!(await response.request().headerValue(csrf));
            check(sent === (method !== "GET"), "unexpected CSRF header on the explorer request");
            if (json !== undefined) check(response.request().postData() === JSON.stringify(json), "the submitted body differs");
            return observe("explorer", method, path, response, status, sent);
        }
        async function direct(method, id, status, json, withCSRF = false) {
            const path = collection + id + "/";
            const headers = {Accept: "application/json"};
            if (json !== undefined) headers["Content-Type"] = "application/json";
            if (withCSRF) headers[csrf] = token;
            const pending = tab.waitForResponse(r => r.url() === origin.origin + path && r.request().method() === method);
            await tab.evaluate(async request => {
                const response = await fetch(request.path, {method: request.method, headers: request.headers,
                    credentials: "same-origin", body: request.body});
                await response.arrayBuffer();
            }, {path, method, headers, body: json === undefined ? undefined : JSON.stringify(json)});
            const wire = await pending;
            const sent = !!(await wire.request().headerValue(csrf));
            check(sent === withCSRF, "unexpected CSRF header on the direct API request");
            return observe("api", method, path, wire, status, sent);
        }

        const result = {schema_sha256: checksum, operations: count, requests};
        if (scope) {
            const guest = await page.context().browser().newContext();
            try {
                result.guest = [];
                for (const path of [docs, raw]) {
                    const response = await guest.request.get(origin.origin + path);
                    result.guest.push({path, status: response.status(), code: (await response.json()).code});
                }
            } finally {
                await guest.close();
            }
            result.scope = scope;
            result.document = source;
            await send("GET", collection, 200, {limit: 100});
            await send("GET", detail, 200, {id: scope.selected});
            await direct("GET", scope.selected, 200);
            await send("GET", detail, 404, {id: scope.outside});
            await direct("GET", scope.outside, 404);
            const update = {name: "Candidate name"};
            await send("PATCH", detail, 404, {id: scope.outside, json: update});
            await direct("PATCH", scope.outside, 404, update, true);
            await direct("PATCH", scope.selected, 403, update);
        } else {
            const created = await send("POST", collection, 201, {json: {name: "  Explorer label  "}});
            result.created_id = created.id;
            await send("PATCH", detail, 200, {id: created.id, json: {name: "Explorer renamed"}});
            await direct("GET", created.id, 200);
            await send("DELETE", detail, 204, {id: created.id});
            await direct("GET", created.id, 404);
        }
        return result;
    } finally {
        await tab.close();
    }
}
