import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtemp, readFile, rm, symlink, writeFile } from "node:fs/promises";
import { createServer } from "node:http";
import { fileURLToPath, pathToFileURL } from "node:url";
import { build } from "esbuild";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { generate } from "./generate.mjs";
import { parseDocument, readContract } from "./read-contract.mjs";

const doc = {
  openapi: "3.1.1", info: { title: "Meter", version: "test" },
  paths: { "/meter/": { get: { operationId: "meter:read", responses: {
    200: { description: "Meter", content: { "application/json": { schema: { $ref: "#/components/schemas/Meter" } } } },
  } } } },
  components: { schemas: { Meter: { type: "object", additionalProperties: false, properties: {
    value: { type: "integer", format: "int64", maximum: "EXACT_MAX" },
  }, required: ["value"] } } },
};
const wire = JSON.stringify(doc).replace('"EXACT_MAX"', "9223372036854775806");

test("reads integer limits from the document before JavaScript rounds them", () => {
  const contract = readContract(parseDocument(wire), ["meter:read"]);
  assert.equal(contract.models.Meter.fields.value.maximum, "9223372036854775806");
  assert.throws(() => parseDocument('{"model":1,"model":1}'), /Duplicate/);
  assert.throws(() => parseDocument('{"model":1,}'), /Invalid/);
});

test("encodes declared integer headers and reads exact status-specific response fields", async () => {
  const dir = await mkdtemp(join(tmpdir(), "godj-revision-client-"));
  try {
    const integer = { type: "integer", format: "int64" };
    const revision = { ...integer, minimum: 1, maximum: "MAX_WRITE", "x-godj-header-integer": "canonical-decimal", "x-godj-max-bytes": 19 };
    const parameter = (name, schema, required = true) => ({ in: "header", name, required, schema });
    const op = { operationId: "counter:advance", parameters: [parameter("If-Revision", revision), parameter("X-Count", {
      ...integer, minimum: 0, "x-godj-header-integer": "unsigned-digits", "x-godj-max-bytes": 2 }, false)],
      responses: { 204: { description: "Saved", headers: { Revision: { required: true, schema: integer },
        "X-Optional": { schema: { ...integer, "x-godj-header-integer": "canonical-decimal" } } } },
        412: { description: "Stale", content: { "text/plain": { schema: { type: "string" } } } } } };
    const spec = { openapi: "3.1.1", info: { title: "Counter", version: "1" }, paths: {
      "/counter/": { parameters: [parameter("if-revision", { ...integer, maximum: 2 })], patch: op },
    } };
    const input = join(dir, "counter.json"), output = join(dir, "client.ts"), module = join(dir, "client.mjs");
    const publish = async value => {
      await writeFile(input, JSON.stringify(value).replaceAll('"MAX_WRITE"', "9223372036854775806"));
      await generate(input, output, [op.operationId]);
    };
    await publish(spec);
    const savedSource = await readFile(output, "utf8");
    const deps = fileURLToPath(new URL("./node_modules", import.meta.url));
    await symlink(deps, join(dir, "node_modules"), "dir");
    await writeFile(join(dir, "package.json"), '{"type":"module"}');
    await writeFile(join(dir, "use.ts"), `import { request } from "./client.js";
      const result = await request("counter:advance", {headers: {"If-Revision": 9007199254740993n}});
      if (result.status === 204) {
        const saved: bigint = result.integerHeaders.Revision;
        const optional: bigint | undefined = result.integerHeaders["X-Optional"];
        void [saved, optional];
      } else {
        // @ts-expect-error The conflict response declares no Revision field.
        result.integerHeaders.Revision;
      }
      // @ts-expect-error The header is required.
      request("counter:advance", {});
      // @ts-expect-error A number could already have been rounded.
      request("counter:advance", {headers: {"If-Revision": 1}});
      // @ts-expect-error The operation has overridden the inherited spelling.
      request("counter:advance", {headers: {"if-revision": 1n}});
    `);
    execFileSync(process.execPath, [join(deps, "typescript/bin/tsc"), "--noEmit", "--strict", "--exactOptionalPropertyTypes",
      "--module", "NodeNext", "--verbatimModuleSyntax", "--target", "ES2022", "use.ts"], {cwd: dir});
    await build({ entryPoints: [output], outfile: module, bundle: true, platform: "browser", format: "esm", target: "es2022",
      nodePaths: [fileURLToPath(new URL("./node_modules", import.meta.url))], logLevel: "silent" });
    const { request } = await import(pathToFileURL(module).href);
    const calls = [];
    const send = (headers, reply = { Revision: "9223372036854775807" }) =>
      request(op.operationId, { headers }, { baseURL: "https://example.invalid", fetch: async (_url, init) => {
        calls.push([...new Headers(init.headers)]);
        return new Response(null, { status: 204, headers: reply });
      } });
    const value = { "If-Revision": 9223372036854775806n };
    const result = await send(value);
    assert.equal(result.integerHeaders.Revision, 9223372036854775807n);
    assert.equal(result.headers.get("Revision"), "9223372036854775807");
    assert.equal(Object.hasOwn(result.integerHeaders, "X-Optional"), false);
    assert.deepEqual(calls[0], [["accept", "application/json"], ["if-revision", "9223372036854775806"]]);
    const optional = await send({ ...value, "X-Count": 0n }, { revision: "-9223372036854775808", "X-Optional": "0" });
    assert.equal(optional.integerHeaders.Revision, -9223372036854775808n);
    assert.equal(optional.integerHeaders["X-Optional"], 0n);
    assert.equal(Object.isFrozen(optional.integerHeaders), true);
    for (const wrong of [undefined, {}, { "If-Revision": 9007199254740992 }, { "If-Revision": 0n },
      { "If-Revision": 9223372036854775807n }, { ...value, "X-Count": 100n }, { ...value, "if-revision": 1n }]) {
      await assert.rejects(() => send(wrong), TypeError);
    }
    assert.equal(calls.length, 2);
    for (const reply of [{}, { Revision: "" }, { Revision: "9223372036854775808" }, { Revision: "1, 1" },
      { Revision: "1.0" }, { Revision: "-0x1" }, { Revision: "1", "X-Optional": "+1" }, { Revision: "1", "X-Optional": "01" }]) {
      await assert.rejects(() => send(value, reply), TypeError);
    }
    const stale = await request(op.operationId, { headers: value }, { baseURL: "https://example.invalid",
      fetch: async () => new Response("stale", { status: 412, headers: { "Content-Type": "text/plain" } }) });
    assert.equal(stale.body, "stale");
    assert.deepEqual(Object.keys(stale.integerHeaders), []);
    for (const name of ["Cookie", "Authorization", "Content-Length", "Sec-Fetch-Site", "bad header"]) {
      const changed = structuredClone(spec); changed.paths["/counter/"].patch.parameters.push(parameter(name, integer));
      await assert.rejects(() => publish(changed), /header/);
    }
    const duplicate = structuredClone(spec); duplicate.paths["/counter/"].patch.parameters.push(parameter("IF-REVISION", revision));
    await assert.rejects(() => publish(duplicate), /duplicate/);
    assert.equal(await readFile(output, "utf8"), savedSource);
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
});

test("generates exact bigint enum declarations and enforces non-null JSON and decoded binary limits", async () => {
  const dir = await mkdtemp(join(tmpdir(), "godj-ticket-codecs-"));
  try {
    const json = { numbers: "exact-token", objectOrder: "canonical", duplicateKeys: "reject",
      unicode: "valid-scalar-no-nul", nullInput: "sql-null", limits: "request-and-model-budgets" };
    const binary = { maximumDecodedBytes: 1, padding: "standard-required", whitespace: "reject",
      nonzeroPadBits: "accepted-input-canonical-output" };
    const properties = { choice: { type: "integer", format: "int64", enum: ["HIGH_A", "HIGH_B", "LOW"] },
      buffer: { type: "string", contentEncoding: "base64", "x-godj-binary": binary },
      document: { "x-godj-json": json, not: { type: "null" } } };
    const shape = { type: "object", additionalProperties: false, required: Object.keys(properties), properties };
    const content = { "application/json": { schema: shape } };
    const operation = { operationId: "sample:save", requestBody: { required: true, content },
      responses: { 200: { description: "Result", content } } };
    const spec = { openapi: "3.1.1", info: { title: "Fields", version: "1" }, paths: { "/sample/": { post: operation } } };
    const original = JSON.stringify(spec).replaceAll('"HIGH_A"', "9223372036854775806").replaceAll('"HIGH_B"', "9223372036854775807")
      .replaceAll('"LOW"', "-9223372036854775808");
    const input = join(dir, "schema.json"), output = join(dir, "client.ts"), module = join(dir, "client.mjs");
    await writeFile(input, original);
    await generate(input, output, [operation.operationId]);
    const declarations = await readFile(output, "utf8");
    for (const n of ["9223372036854775806n", "9223372036854775807n", "-9223372036854775808n"]) assert.ok(declarations.includes(n));
    assert.match(declarations, /document: JSONDocument;/);
    await build({ entryPoints: [output], outfile: module, format: "esm", platform: "browser", target: "es2022", bundle: true,
      nodePaths: [fileURLToPath(new URL("./node_modules", import.meta.url))], logLevel: "silent" });
    const { request, jsonDocument } = await import(pathToFileURL(module).href);
    const sent = [];
    const body = { choice: 9223372036854775806n, buffer: "AB==", document: jsonDocument('{"n":1e+999}') };
    const result = '{"choice":9223372036854775807,"buffer":"AA==","document":1e+999}';
    const options = { baseURL: "https://example.invalid", fetch: async (_url, init) => {
      sent.push(init.body);
      return new Response(result, { headers: { "Content-Type": "application/json" } });
    } };
    const response = await request(operation.operationId, { body }, options);
    assert.equal(response.body.choice, 9223372036854775807n);
    assert.equal(response.body.document.text, "1e+999");
    assert.equal(sent[0], '{"choice":9223372036854775806,"buffer":"AB==","document":{"n":1e+999}}');
    for (const change of [{ choice: 9223372036854775805n }, { buffer: "AAA=" }, { document: null }, { document: jsonDocument("null") }]) {
      await assert.rejects(() => request(operation.operationId, { body: { ...body, ...change } }, options), TypeError);
    }
    assert.equal(sent.length, 1);
    for (const invalid of [original.replaceAll("9223372036854775806", "9223372036854775807"),
      original.replaceAll("9223372036854775807", "9223372036854775808"), original.replaceAll("exact-token", "rounded"),
      original.replaceAll('"maximumDecodedBytes":1', '"maximumDecodedBytes":-1'), original.replaceAll("standard-required", "optional")]) {
      await writeFile(input, invalid);
      await assert.rejects(() => generate(input, output, [operation.operationId]));
      assert.equal(await readFile(output, "utf8"), declarations);
    }
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
});

test("keeps Gregorian dates and offset DateTime input distinct from canonical UTC responses", async () => {
  const dir = await mkdtemp(join(tmpdir(), "godj-calendar-client-"));
  try {
    const policy = { timezone: "UTC", precision: "microsecond", subMicrosecond: "truncate",
      minimum: "0001-01-01T00:00:00.000000Z", maximum: "9999-12-31T23:59:59.999999Z" };
    const instant = { type: "string", format: "date-time", "x-godj-datetime": policy };
    const shape = { type: "object", additionalProperties: false, required: ["day", "at"],
      properties: { day: { type: "string", format: "date" }, at: instant } };
    const content = { "application/json": { schema: shape } };
    const op = { operationId: "moment:save", requestBody: { required: true, content },
      responses: { 200: { description: "Saved", content } } };
    const spec = { openapi: "3.1.1", info: { title: "Calendar", version: "1" }, paths: { "/moments/": { post: op } } };
    const input = join(dir, "schema.json"), output = join(dir, "client.ts"), module = join(dir, "client.mjs");
    await writeFile(input, JSON.stringify(spec));
    await generate(input, output, [op.operationId]);
    const good = await readFile(output);
    await build({ entryPoints: [output], outfile: module, format: "esm", platform: "browser", target: "es2022", bundle: true,
      nodePaths: [fileURLToPath(new URL("./node_modules", import.meta.url))], logLevel: "silent" });
    const { request } = await import(pathToFileURL(module).href);
    const sent = [];
    const stored = { day: "2000-02-29", at: "0001-01-01T00:00:00.000001Z" };
    const transport = { baseURL: "https://example.invalid", fetch: async (_url, init) => {
      sent.push(JSON.parse(init.body));
      return Response.json(stored);
    } };
    for (const at of ["0001-01-01t00:30:00.000001999+00:30", "9999-12-31T23:00:00-00:59", "2000-02-29t00:00:00z"]) {
      const body = { day: stored.day, at };
      assert.deepEqual((await request(op.operationId, { body }, transport)).body, stored);
      assert.deepEqual(sent.at(-1), body);
    }
    for (const body of [
      { ...stored, day: "1900-02-29" }, { ...stored, day: "0000-01-01" }, { ...stored, day: "2024-04-31" },
      { ...stored, at: "0001-01-01T00:00:00+00:01" }, { ...stored, at: "9999-12-31T23:59:00-00:01" },
      { ...stored, at: "2024-02-29T24:00:00Z" }, { ...stored, at: "2024-02-29T23:59:60Z" },
      { ...stored, at: "2024-02-29T01:02:03" }, { ...stored, at: "2024-02-29T01:02:03+24:00" },
    ]) await assert.rejects(() => request(op.operationId, { body }, transport), TypeError);
    assert.equal(sent.length, 3);
    const last = { day: "9999-12-31", at: policy.maximum };
    assert.deepEqual((await request(op.operationId, { body: last }, { ...transport, fetch: async () => Response.json(last) })).body, last);
    for (const change of [{ precision: "millisecond" }, { timezone: "local" }, { subMicrosecond: "round" }, { maximum: "unbounded" }]) {
      instant["x-godj-datetime"] = { ...policy, ...change };
      await writeFile(input, JSON.stringify(spec));
      await assert.rejects(() => generate(input, output, [op.operationId]), /Unsupported string format/);
      assert.deepEqual(await readFile(output), good);
    }
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
});

test("compiles HEAD headers and empty or represented OPTIONS responses", async () => {
  const responses = { 200: { description: "Resource metadata" }, 404: { description: "No resource" } };
  const head = { operationId: "meter:head", responses };
  const options = { operationId: "meter:options", responses: {
    200: { description: "Available", content: { "application/json": { schema: { type: "boolean" } } } },
    204: { description: "No content" }, 403: { description: "Denied" },
  } };
  const spec = { ...doc, paths: { "/meter/": { head, options } } };
  const names = [head.operationId, options.operationId];
  const routes = readContract(parseDocument(JSON.stringify(spec)), names).operations;
  assert.deepEqual(routes[head.operationId].responses, { 200: { media: null }, 404: { media: null } });
  assert.equal(routes[options.operationId].responses[200].media, "application/json");
  assert.equal(routes[options.operationId].responses[403].media, null);
  const dir = await mkdtemp(join(tmpdir(), "godj-method-contract-"));
  try {
    const input = join(dir, "openapi.json"), output = join(dir, "client.ts");
    await writeFile(input, JSON.stringify(spec));
    await generate(input, output, names);
    const good = await readFile(output);
    const jsonBody = options.responses[200].content;
    for (const invalid of [
      { head: { ...head, requestBody: { content: jsonBody } }, options },
      { head: { ...head, responses: { ...responses, 404: { description: "Missing", content: jsonBody } } }, options },
      { head, options: { ...options, responses: { 204: { description: "Empty", content: jsonBody } } } },
    ]) {
      await writeFile(input, JSON.stringify({ ...spec, paths: { "/meter/": invalid } }));
      await assert.rejects(() => generate(input, output, names), /request body|Unexpected body/);
      assert.deepEqual(await readFile(output), good);
    }
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
});

test("failed generation preserves the previous module and an aliased input", async () => {
  const dir = await mkdtemp(join(tmpdir(), "godj-ts-source-"));
  try {
    const input = join(dir, "spec.json"), output = join(dir, "generated", "src", "client.ts");
    await writeFile(input, wire);
    await generate(input, output, ["meter:read"]);
    const expected = await readFile(output);
    await generate(input, output, ["meter:read"]);
    assert.deepEqual(await readFile(output), expected);
    for (const invalid of [
      wire.replace('"int64"', '"int32"'),
      wire.replace('"maximum"', '"exclusiveMaximum"'),
      wire.replace('"value"]', '"missing"]'),
      wire.replace('#/components/schemas/Meter', 'https://example.invalid/schema.json'),
      wire.replace('"description":"Meter"', '"headers":{"X-Unexpected":{"$ref":"https://example.invalid/header"}},"description":"Meter"'),
    ]) {
      await writeFile(input, invalid);
      await assert.rejects(() => generate(input, output, ["meter:read"]));
      assert.deepEqual(await readFile(output), expected);
    }
    await writeFile(input, wire);
    await assert.rejects(() => generate(input, output, ["missing"]));
    await assert.rejects(() => generate(input, output, ["meter:read", "meter:read"]));
    const alias = join(dir, "input-alias");
    await symlink(input, alias);
    await assert.rejects(() => generate(alias, input, ["meter:read"]), /paths must differ/);
    assert.equal(await readFile(input, "utf8"), wire);
    assert.deepEqual(await readFile(output), expected);
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
});

test("sends signed int64 JSON and a schema-named CSRF header over HTTP", async () => {
  const dir = await mkdtemp(join(tmpdir(), "godj-ts-http-"));
  const seen = [];
  const server = createServer(async (req, res) => {
    const chunks = [];
    for await (const chunk of req) chunks.push(chunk);
    const body = Buffer.concat(chunks).toString("utf8");
    seen.push({ method: req.method, path: req.url, token: req.headers["x-project-csrf"], media: req.headers["content-type"], body });
    res.writeHead(200, { "Content-Type": "application/json" });
    res.end(body);
  });
  try {
    const number = { type: "integer", format: "int64" };
    const ref = { $ref: "#/components/schemas/Measurement" };
    const content = { "application/json": { schema: ref } };
    const put = { operationId: "meter:save", security: [{ csrfCookie: [], csrfHeader: [], sessionAuth: [] }],
      requestBody: { required: true, content }, responses: { 200: { description: "Saved", content } } };
    const spec = { openapi: "3.1.1", info: { title: "Meter", version: "test" }, paths: { "/meter/{id}/": {
      parameters: [{ in: "path", name: "id", required: true, schema: number }], put } }, components: {
      securitySchemes: { csrfHeader: { type: "apiKey", in: "header", name: "X-Project-CSRF" },
        csrfCookie: { type: "apiKey", in: "cookie", name: "project-csrf" }, sessionAuth: { type: "apiKey", in: "cookie", name: "project-session" } },
      schemas: { Measurement: { type: "object", additionalProperties: false, required: ["value", "samples", "ratio"],
        properties: { value: number, samples: { type: "array", items: { anyOf: [number, { type: "null" }] } },
          ratio: { type: "number", format: "double" }, caption: { type: "string" } } } },
    } };
    const input = join(dir, "schema.json"), output = join(dir, "client.ts"), module = join(dir, "client.mjs");
    await writeFile(input, JSON.stringify(spec));
    await generate(input, output, ["meter:save"]);
    await build({ entryPoints: [output], outfile: module, format: "esm", platform: "browser", target: "es2022", bundle: true,
      nodePaths: [fileURLToPath(new URL("./node_modules", import.meta.url))], logLevel: "silent" });
    const { request } = await import(pathToFileURL(module).href);
    await new Promise((resolve, reject) => server.once("error", reject).listen(0, "127.0.0.1", resolve));
    const baseURL = "http://127.0.0.1:" + server.address().port;
    const min = -(1n << 63n), max = (1n << 63n) - 1n;
    const body = { value: min, samples: [max, null], ratio: -0 };
    const args = { path: { id: max }, csrfToken: "fixture-token", body };
    const reply = await request("meter:save", args, { baseURL });
    assert.equal(reply.status, 200);
    assert.deepEqual(reply.body, body);
    assert.deepEqual(seen, [{ method: "PUT", path: "/meter/9223372036854775807/", token: "fixture-token", media: "application/json",
      body: '{"value":-9223372036854775808,"samples":[9223372036854775807,null],"ratio":-0}' }]);
    for (const changed of [{ value: Number(min) }, { value: max + 1n }, { samples: [undefined] }, { ratio: Infinity }, { caption: undefined }]) {
      await assert.rejects(() => request("meter:save", { ...args, body: { ...body, ...changed } }, { baseURL }), TypeError);
    }
    assert.equal(seen.length, 1);
    for (const invalid of [
      { ...put, security: [{ csrfHeader: [] }] },
      { ...put, responses: { 204: { description: "No body", content } } },
      { ...put, requestBody: { content: { "image/jpeg": { schema: { type: "string" } } } } },
      { ...put, servers: [{ url: "/another-base" }] },
    ]) {
      spec.paths["/meter/{id}/"].put = invalid;
      assert.throws(() => readContract(parseDocument(JSON.stringify(spec)), ["meter:save"]));
    }
  } finally {
    if (server.listening) await new Promise(resolve => server.close(resolve));
    await rm(dir, { recursive: true, force: true });
  }
});
