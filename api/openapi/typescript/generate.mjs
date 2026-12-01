#!/usr/bin/env node
import { mkdir, mkdtemp, readFile, realpath, rename, rm, stat, writeFile } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import openapiTS, { astToString } from "openapi-typescript";
import ts from "typescript";
import { effectiveParameters, forTypeGeneration, integerTypeChoices, parseDocument, readContract } from "./read-contract.mjs";

// The upstream generator owns TypeScript declarations. Keep only the operations
// and components selected for this particular browser application.
function documentForTypes(source, contract) {
  const paths = {};
  const auth = new Set();
  for (const { path, method } of Object.values(contract.operations)) {
    const route = source.paths[path];
    const operation = route[method];
    paths[path] ??= {};
    paths[path][method] = { ...operation, parameters: effectiveParameters(route, operation) };
    for (const entry of operation.security ?? source.security ?? []) for (const name of Object.keys(entry)) auth.add(name);
  }
  const schemas = Object.fromEntries(Object.keys(contract.models).map(name => [name, source.components.schemas[name]]));
  const securitySchemes = Object.fromEntries([...auth].map(name => [name, source.components.securitySchemes[name]]));
  const selected = { openapi: source.openapi, info: source.info, security: source.security, paths, components: { schemas, securitySchemes } };
  function checkReferences(value) {
    if (!value || typeof value !== "object") return;
    if (Object.hasOwn(value, "$ref") && !(typeof value.$ref === "string" && value.$ref.startsWith("#/"))) {
      throw new Error("The browser generator accepts local document references");
    }
    for (const child of Object.values(value)) checkReferences(child);
  }
  checkReferences(selected);
  return selected;
}

function signatures(contract) {
  return Object.entries(contract.operations).map(([name, route]) => {
    const id = JSON.stringify(name);
    const op = `operations[${id}]`;
    const fields = [];
    const hasPath = Object.keys(route.pathParameters).length > 0;
    const needsQuery = Object.values(route.query).some(p => p.required);
    const needsHeaders = Object.values(route.headerParameters ?? {}).some(p => p.required);
    if (hasPath) fields.push(`path: NonNullable<${op}["parameters"]["path"]>`);
    if (Object.keys(route.query).length) {
      fields.push(`query${needsQuery ? "" : "?"}: NonNullable<${op}["parameters"]["query"]>`);
    }
    if (route.headerParameters) fields.push(`headers${needsHeaders ? "" : "?"}: NonNullable<${op}["parameters"]["header"]>`);
    if (route.request) fields.push(`body${route.request.required ? "" : "?"}: NonNullable<${op}["requestBody"]>["content"]["application/json"]`);
    if (route.csrfHeader) fields.push("csrfToken: string");
    const required = hasPath || needsQuery || needsHeaders || route.request?.required || route.csrfHeader;
    const input = fields.length ? `{ ${fields.join("; ")} }` : "Record<string, never>";
    const responseTypes = op + '["responses"]';
    const integers = [];
    for (const [status, response] of Object.entries(route.responses)) {
      if (!response.integerHeaders) continue;
      const keys = Object.keys(response.integerHeaders).map(key => JSON.stringify(key)).join(" | ");
      integers.push(`${status}: Pick<${responseTypes}[${status}]["headers"], ${keys}>`);
    }
    const headerTypes = integers.length ? `, { ${integers.join("; ")} }` : "";
    return `export function request(operation: ${id}, input${required ? "" : "?"}: ${input}, options?: ClientOptions): Promise<ClientResponse<${responseTypes}${headerTypes}>>;`;
  }).join("\n");
}

async function requireSeparateOutput(input, output, label) {
  const inputInfo = await stat(input, { bigint: true });
  const outputInfo = await stat(output, { bigint: true }).catch(error => { if (error.code !== "ENOENT") throw error; });
  if (outputInfo && inputInfo.dev === outputInfo.dev && inputInfo.ino === outputInfo.ino) {
    throw new Error(label + " and generated output paths must differ");
  }
}

export async function generate(input, output, operations) {
  if (!input || !output) throw new Error("Usage: godj-openapi-typescript OPENAPI.json OUTPUT.ts OPERATION_ID... | --operations FILE.json");
  await requireSeparateOutput(input, output, "Input");
  const text = await readFile(input, "utf8");
  // Numeric schema bounds need the source token too. A JS number rounds the
  // legal int64 maximum up before the generated client ever receives a response.
  const document = parseDocument(text);
  const overrides = new WeakMap();
  const contract = readContract(document, operations, overrides);
  const ast = await openapiTS(forTypeGeneration(documentForTypes(document, contract), overrides), {
    alphabetize: true,
    defaultNonNullable: false,
    transform(schema) {
      if (schema["x-godj-json"]) {
        const raw = ts.factory.createTypeReferenceNode("JSONDocument");
        return schema.not ? raw : ts.factory.createUnionTypeNode([raw, ts.factory.createLiteralTypeNode(ts.factory.createNull())]);
      }
      if (schema.type === "integer" && schema.format === "int64") {
        if (schema[integerTypeChoices]) {
          return ts.factory.createUnionTypeNode(schema[integerTypeChoices].map(token => {
            const magnitude = ts.factory.createBigIntLiteral(token.replace(/^-/, "") + "n");
            return ts.factory.createLiteralTypeNode(token.startsWith("-") ? ts.factory.createPrefixUnaryExpression(ts.SyntaxKind.MinusToken, magnitude) : magnitude);
          }));
        }
        return ts.factory.createKeywordTypeNode(ts.SyntaxKind.BigIntKeyword);
      }
    },
  });
  // JSON.parse also preserves names like "__proto__" as ordinary own keys.
  const plan = JSON.stringify(JSON.stringify(contract));
  const runtime = await readFile(new URL("./runtime.ts", import.meta.url), "utf8");
  const result = [
    "// Code generated from OpenAPI by GoDj. DO NOT EDIT.", astToString(ast), runtime.trimEnd(),
    `const routes: ClientContract = JSON.parse(${plan});`,
    signatures(contract) + `
export async function request(operation: string, input: OperationInput = {}, options: ClientOptions = {}) {
  return sendRequest(routes, operation, input, options);
}
`,
  ].join("\n\n");
  const directory = dirname(resolve(output));
  await mkdir(directory, { recursive: true });
  const stage = await mkdtemp(join(directory, ".godj-ts-"));
  try {
    const candidate = join(stage, "client.ts");
    await writeFile(candidate, result, { flag: "wx" });
    await rename(candidate, output);
  } finally {
    await rm(stage, { recursive: true, force: true });
  }
}

if (process.argv[1] && pathToFileURL(await realpath(process.argv[1])).href === import.meta.url) {
  try {
    const [input, output, ...args] = process.argv.slice(2);
    let operations = args;
    if (args[0] === "--operations") {
      if (args.length !== 2) throw new Error("Expected --operations and a JSON file of operation IDs");
      await requireSeparateOutput(args[1], output, "Operation selection");
      operations = JSON.parse(await readFile(args[1], "utf8"));
    }
    await generate(input, output, operations);
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
