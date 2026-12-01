// All requests target a route from the selected document on this origin.
// Session credentials are browser-owned. Masked CSRF tokens stay in memory.
(() => {
  "use strict";
  const get = id => document.getElementById(id);
  const node = (tag, text) => {
    const result = document.createElement(tag);
    if (text !== undefined) result.textContent = text;
    return result;
  };
  const methods = new Set(["get", "head", "options", "post", "put", "patch", "delete"]);
  const fieldName = /^[!#$%&'*+.^_`|~0-9a-z-]+$/i;
  let spec, current, docRequest, activeRequest, responseHeaders, sending = false;
  let operations = [], controls = [];
  const maxBytes = 8 * 1024 * 1024;

  async function bodyText(response) {
    if (!response.body) return "";
    const reader = response.body.getReader();
    const decoder = new TextDecoder("utf-8", {fatal: true});
    let size = 0, chunks = [];
    try {
      for (;;) {
        const {value, done} = await reader.read();
        if (done) break;
        size += value.byteLength;
        if (size > maxBytes) throw new Error("The response exceeds the 8 MiB display limit.");
        chunks.push(decoder.decode(value, {stream: true}));
      }
      chunks.push(decoder.decode());
      return chunks.join("");
    } catch (error) {
      await reader.cancel().catch(() => {});
      throw error;
    } finally {
      reader.releaseLock();
    }
  }

  function parseDocument(text) {
    // JSON Schema bounds and examples can exceed JavaScript's safe integers.
    return JSON.parse(text, (_key, value, context) => {
      if (typeof value !== "number") return value;
      if (context && typeof JSON.rawJSON === "function") return JSON.rawJSON(context.source);
      if (Number.isSafeInteger(value) && !Object.is(value, -0)) return value;
      throw new Error("This browser cannot display exact numeric values. Open the raw document.");
    });
  }

  function routeURL(template, values = new Map()) {
    if (!template.startsWith("/") || template.startsWith("//") || /[?#\\]/u.test(template)) {
      throw new Error("Expected a site-relative API route.");
    }
    const pieces = template.split("/").map(segment => {
      const match = /^\{([A-Za-z_][A-Za-z0-9_]*)\}$/u.exec(segment);
      const value = match ? values.get(match[1]) : segment;
      if (match && !value) throw new Error("Enter the path parameter " + match[1] + ".");
      if (value === "." || value === ".." || /[/\\\u0000-\u001f\u007f]/u.test(value) ||
          (!match && /[{}%]/u.test(value))) throw new Error("Invalid API path segment.");
      return encodeURIComponent(value);
    });
    return new URL(pieces.join("/"), location.origin);
  }

  function editableHeader(name) {
    return typeof name === "string" && fieldName.test(name) &&
      !/^(authorization|cookie|set-cookie|host|origin|referer|content-type|content-length|connection|accept)$/i.test(name) &&
      !/^(proxy-|sec-)/i.test(name);
  }

  function parameters(entry) {
    const result = new Map();
    for (const p of [...(entry.item.parameters || []), ...(entry.op.parameters || [])]) {
      if (!p || typeof p.name !== "string" || !p.name || !["path", "query", "header"].includes(p.in)) {
        throw new Error("This parameter is not supported by the request form.");
      }
      const type = p.schema?.type;
      const array = type === "array" && p.in === "query" && (!p.style || p.style === "form") &&
        ["string", "integer", "number", "boolean"].includes(p.schema.items?.type);
      const style = p.in === "query" ? "form" : "simple";
      if ((!array && !["string", "integer", "number", "boolean"].includes(type)) ||
          (p.style && p.style !== style) || p.allowReserved || p.content) {
        throw new Error("Unsupported parameter encoding for " + p.name + ".");
      }
      if (p.in === "header" && (!editableHeader(p.name) ||
          p.name.toLowerCase() === (spec.components?.securitySchemes?.csrfHeader?.name || "").toLowerCase())) {
        throw new Error("This header is managed by the browser or the document's authentication policy.");
      }
      result.set(p.in + "\n" + (p.in === "header" ? p.name.toLowerCase() : p.name), p);
    }
    return Array.from(result.values());
  }

  function csrfFor(operation) {
    const policies = operation.security ?? spec.security ?? [];
    if (!policies.length) return null;
    for (const policy of policies) {
      let csrf = null, usable = true;
      for (const key of Object.keys(policy)) {
        const scheme = spec.components?.securitySchemes?.[key];
        if (scheme?.type === "apiKey" && scheme.in === "cookie") continue;
        if (key === "csrfHeader" && scheme?.type === "apiKey" && scheme.in === "header" && editableHeader(scheme.name)) csrf = scheme.name;
        else usable = false;
      }
      if (usable) return csrf;
    }
    throw new Error("This operation requires credentials outside the current browser session.");
  }

  function renderNavigation() {
    const selected = current?.op.operationId;
    const filter = get("filter").value.trim().toLowerCase();
    const nav = get("operations");
    nav.replaceChildren();
    for (const entry of operations) {
      if (![entry.path, entry.method, entry.op.summary, entry.op.operationId].join(" ").toLowerCase().includes(filter)) continue;
      const button = node("button");
      button.type = "button";
      button.disabled = sending;
      button.setAttribute("aria-current", String(selected === entry.op.operationId));
      const verb = node("span", entry.method);
      verb.className = "verb";
      verb.dataset.verb = entry.method;
      button.append(verb, node("span", entry.op.summary || entry.path));
      button.addEventListener("click", () => { if (!sending) select(entry); });
      nav.append(button);
    }
    if (!nav.children.length && operations.length) nav.append(node("p", "No matching operations."));
  }

  function jsonSchema(parent, title, schema) {
    if (!schema) return;
    const details = node("details");
    details.append(node("summary", title));
    const definitions = spec.components?.schemas ?? {};
    const used = new Map();
    function collect(value) {
      if (!value || typeof value !== "object") return;
      const ref = value.$ref;
      if (typeof ref === "string" && ref.startsWith("#/components/schemas/")) {
        const name = ref.slice("#/components/schemas/".length);
        if (Object.hasOwn(definitions, name) && !used.has(name)) {
          used.set(name, definitions[name]);
          collect(definitions[name]);
        }
      }
      Object.values(value).forEach(collect);
    }
    collect(schema);
    details.append(node("pre", JSON.stringify(schema, null, 2)));
    for (const [name, definition] of used) {
      details.append(node("h3", name), node("pre", JSON.stringify(definition, null, 2)));
    }
    parent.append(details);
  }

  function renderContract(entry) {
    const pane = get("contract");
    pane.replaceChildren();
    if (entry.op.operationId) pane.append(node("p", entry.op.operationId));
    if (entry.op.requestBody) {
      jsonSchema(pane, "Request schema", entry.op.requestBody.content?.["application/json"]?.schema);
    }
    pane.append(node("h3", "Documented responses"));
    const list = node("ul");
    for (const [status, response] of Object.entries(entry.op.responses || {})) {
      const item = node("li", status + " · " + (response.description || "Response"));
      for (const [media, value] of Object.entries(response.content || {})) jsonSchema(item, media, value.schema);
      if (response.headers) item.append(node("small", "Headers: " + Object.keys(response.headers).join(", ")));
      list.append(item);
    }
    pane.append(list);
  }

  function select(entry) {
    current = entry;
    get("operation").hidden = false;
    get("response").hidden = true;
    get("summary").textContent = entry.op.summary || entry.op.operationId;
    get("method").textContent = entry.method;
    get("method").dataset.verb = entry.method;
    get("path").textContent = entry.path;
    get("description").textContent = entry.op.description || "";
    get("body").value = "";
    const body = entry.op.requestBody;
    get("json-input").hidden = !body;
    get("body").required = body?.required === true;
    get("request-note").textContent = "";
    get("parameters").replaceChildren();
    controls = [];
    get("send").disabled = false;
    renderNavigation();
    renderContract(entry);
    const admitted = get("source").selectedOptions[0].dataset.forms.split(" ").includes(entry.op.operationId);
    get("request").hidden = !admitted;
    get("access-note").hidden = admitted;
    if (!admitted) {
      get("send").disabled = true;
      return;
    }
    try {
      if (body && !body.content?.["application/json"]) throw new Error("This request body is not JSON.");
      const csrf = csrfFor(entry.op);
      if (csrf && !responseHeaders.get(csrf)) throw new Error("Reload the document to obtain its CSRF token.");
      for (const p of parameters(entry)) {
        const label = node("label", p.name + " · " + p.in + (p.required ? " (required)" : ""));
        const isArray = p.schema.type === "array";
        const input = node(isArray ? "textarea" : "input");
        if (isArray) { input.rows = 2; input.placeholder = "One value per line"; }
        input.required = p.required === true || p.in === "path";
        input.id = "parameter-" + controls.length;
        label.htmlFor = input.id;
        const box = node("div");
        box.append(label, input);
        let include;
        if (!input.required) {
          include = node("input");
          include.type = "checkbox";
          const toggle = node("label");
          toggle.className = "include-parameter";
          toggle.append(include, "Include " + p.name);
          input.addEventListener("input", () => { include.checked = true; });
          box.append(toggle);
        }
        get("parameters").append(box);
        controls.push([p, input, include]);
      }
    } catch (error) {
      get("request-note").textContent = error.message;
      get("send").disabled = true;
    }
  }

  async function loadDocument() {
    if (docRequest) docRequest.abort();
    const request = new AbortController();
    docRequest = request;
    current = null; operations = []; responseHeaders = null;
    get("operation").hidden = true;
    get("operations").replaceChildren();
    get("filter").value = "";
    get("load-state").hidden = false;
    get("load-state").textContent = "Loading the API document…";
    const path = get("source").value;
    get("raw-document").setAttribute("href", path);
    try {
      const url = new URL(path, location.origin);
      if (url.origin !== location.origin) throw new Error("The document must be on this origin.");
      const response = await fetch(url, {credentials: "same-origin", mode: "same-origin", cache: "no-store",
        redirect: "error", headers: {Accept: "application/json"}, signal: request.signal});
      if (!response.ok) throw new Error("The document returned HTTP " + response.status + ".");
      const document = parseDocument(await bodyText(response));
      if (request.signal.aborted) return;
      if (!String(document.openapi).startsWith("3.1.") || !document.paths) throw new Error("Expected an OpenAPI 3.1 document.");
      const entries = [];
      for (const [path, item] of Object.entries(document.paths)) {
        for (const [verb, op] of Object.entries(item)) {
          if (methods.has(verb)) entries.push({path, item, op, method: verb.toUpperCase()});
        }
      }
      if (!entries.length) throw new Error("No operations in this API document.");
      spec = document; operations = entries; responseHeaders = response.headers;
      get("document-title").textContent = [spec.info?.title, spec.info?.version].filter(Boolean).join(" · ");
      get("load-state").hidden = true;
      select(entries[0]);
    } catch (error) {
      if (!request.signal.aborted) get("load-state").textContent = error.message;
    }
  }

  // Resolve response links against documented GET operations. A link can
  // prefill only that operation's declared path and query parameters.
  function resource(target, base) {
    let url, segments;
    try {
      url = new URL(target, base);
      if (url.origin !== location.origin || url.username || url.password || url.hash) return null;
      segments = url.pathname.split("/").map(decodeURIComponent);
    } catch { return null; }
    for (const entry of operations.filter(op => op.method === "GET")) {
      const template = entry.path.split("/");
      if (template.length !== segments.length) continue;
      const path = new Map();
      if (!template.every((part, index) => {
        const param = /^\{([A-Za-z_][A-Za-z0-9_]*)\}$/u.exec(part);
        if (!param) return part === segments[index];
        path.set(param[1], segments[index]);
        return true;
      })) continue;
      try {
        if (routeURL(entry.path, path).pathname !== url.pathname) continue;
        const declarations = parameters(entry);
        if (declarations.some(p => p.in === "header" && p.required)) continue;
        const query = new Map(declarations.filter(p => p.in === "query").map(p => [p.name, p]));
        if ([...url.searchParams.keys()].some(name => !query.has(name))) continue;
        const values = new Map();
        for (const [name, param] of query) {
          const items = url.searchParams.getAll(name);
          if (!items.length && param.required) throw new Error();
          if (!items.length) continue;
          if (param.schema.type === "array") {
            values.set(name, (param.explode === false ? items.flatMap(v => v.split(",")) : items).join("\n"));
          } else {
            if (items.length !== 1) throw new Error();
            values.set(name, items[0]);
          }
        }
        return {entry, path, query: values, url};
      } catch { continue; }
    }
    return null;
  }

  function renderResourceLinks(response, text) {
    const box = get("resource-links");
    box.replaceChildren();
    const links = [["Open created resource", response.status === 201 && response.headers.get("Location")]];
    if (response.ok && (response.headers.get("Content-Type") || "").includes("application/json")) {
      let data;
      try { data = JSON.parse(text); } catch { /* Non-JSON responses remain available as text. */ }
      links.push(["Previous page", data?.previous], ["Next page", data?.next]);
    }
    for (const [label, target] of links) {
      if (typeof target !== "string" || !target) continue;
      const match = resource(target, response.url);
      if (!match) continue;
      const anchor = node("a", label);
      anchor.href = match.url.href;
      anchor.addEventListener("click", event => {
        if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
        event.preventDefault();
        if (sending) return;
        select(match.entry);
        for (const [p, input, include] of controls) {
          const source = p.in === "path" ? match.path : p.in === "query" ? match.query : null;
          if (source?.has(p.name)) {
            input.value = source.get(p.name);
            if (include) include.checked = true;
          }
        }
        if (!get("send").disabled) get("request").requestSubmit();
      });
      box.append(anchor);
    }
  }

  function renderResponseHeaders(operation, response) {
    const list = get("headers");
    list.replaceChildren();
    const hidden = new Set(["authorization", "authentication-info", "cookie", "set-cookie", "set-cookie2"]);
    for (const scheme of Object.values(spec.components?.securitySchemes ?? {})) {
      if (scheme?.in === "header" && typeof scheme.name === "string") hidden.add(scheme.name.toLowerCase());
    }
    const declared = operation.responses?.[response.status]?.headers ?? {};
    const names = ["Content-Type", "Location", "Retry-After", "Allow", "Cache-Control", ...Object.keys(declared)];
    const displayed = new Set();
    for (const name of names) {
      const key = name.toLowerCase();
      if (!fieldName.test(name) || hidden.has(key) || /^(proxy-|sec-)/.test(key) || displayed.has(key)) continue;
      const value = response.headers.get(name);
      if (value === null) continue;
      displayed.add(key);
      list.append(node("dt", name), node("dd", value));
    }
  }

  async function submit(event) {
    event.preventDefault();
    if (!current || sending || get("send").disabled) return;
    const entry = current;
    const note = get("request-note");
    note.textContent = "";
    get("response").hidden = true;
    sending = true;
    activeRequest = new AbortController();
    get("source").disabled = get("send").disabled = true;
    get("cancel").hidden = false;
    renderNavigation();
    try {
      const pathValues = new Map(), query = new URLSearchParams();
      const headers = new Headers({Accept: "application/json"});
      for (const [p, input, include] of controls) {
        const value = input.value;
        if (include && !include.checked) continue;
        if (p.in === "path") pathValues.set(p.name, value);
        else if (p.in === "header") headers.set(p.name, value);
        else if (p.schema.type === "array") {
          const items = value.split(/\r?\n/);
          if (p.explode === false) query.set(p.name, items.join(","));
          else for (const item of items) query.append(p.name, item);
        } else query.append(p.name, value);
      }
      const url = routeURL(entry.path, pathValues);
      url.search = query.toString();
      const csrf = csrfFor(entry.op);
      if (csrf) {
        const token = responseHeaders.get(csrf);
        if (!token) throw new Error("Reload the document to obtain its CSRF token.");
        headers.set(csrf, token);
      }
      let body;
      if (entry.op.requestBody && get("body").value !== "") {
        body = get("body").value;
        if (new TextEncoder().encode(body).byteLength > maxBytes) throw new Error("The body exceeds 8 MiB.");
        JSON.parse(body); // Check syntax, then send the exact original bytes, including int64 literals.
        headers.set("Content-Type", "application/json");
      }
      note.textContent = "Sending request…";
      const response = await fetch(url, {method: entry.method, headers, body, credentials: "same-origin",
        mode: "same-origin", redirect: "error", cache: "no-store", signal: activeRequest.signal});
      const rotated = spec.components?.securitySchemes?.csrfHeader?.name;
      if (["GET", "HEAD", "OPTIONS"].includes(entry.method) && response.ok && editableHeader(rotated) &&
          response.headers.has(rotated)) responseHeaders = response.headers;
      const data = await bodyText(response);
      renderResponseHeaders(entry.op, response);
      get("response-status").textContent = "HTTP " + response.status;
      get("response-body").textContent = data || "(empty body)";
      renderResourceLinks(response, data);
      get("response").hidden = false;
      note.textContent = "";
    } catch (error) {
      note.textContent = activeRequest.signal.aborted ? "Request canceled." : error.message;
    } finally {
      activeRequest = null;
      sending = false;
      get("cancel").hidden = true;
      get("source").disabled = get("send").disabled = false;
      renderNavigation();
    }
  }

  get("source").addEventListener("change", loadDocument);
  get("filter").addEventListener("input", renderNavigation);
  get("request").addEventListener("submit", submit);
  get("cancel").addEventListener("click", () => activeRequest?.abort());
  loadDocument();
})();
