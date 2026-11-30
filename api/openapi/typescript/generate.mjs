#!/usr/bin/env node
import { mkdtemp, readFile, realpath, rename, rm, writeFile } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import openapiTS, { astToString } from "openapi-typescript";
import ts from "typescript";
import { parseDocument, readContract } from "./read-contract.mjs";

// The upstream generator owns TypeScript declarations. Keep only the operations
// and components selected for this particular browser application.
function documentForTypes(source, contract) {
  const paths = {};
  for (const { path } of Object.values(contract.operations)) {
    paths[path] = { get: source.paths[path].get };
  }
  const schemas = Object.fromEntries(Object.keys(contract.models).map(name => [name, source.components.schemas[name]]));
  return { openapi: source.openapi, info: source.info, paths,
    components: { schemas, securitySchemes: source.components?.securitySchemes ?? {} } };
}

function signatures(contract) {
  return Object.entries(contract.operations).map(([name, route]) => {
    const id = JSON.stringify(name);
    const params = `NonNullable<operations[${id}]["parameters"]["query"]>`;
    const query = Object.keys(route.query).length ? params : "Record<string, never>";
    const optional = Object.values(route.query).some(p => p.required) ? "" : "?";
    return `export function get(operation: ${id}, query${optional}: ${query}, options?: ReadOptions): Promise<ReadResponse<operations[${id}]["responses"]>>;`;
  }).join("\n");
}

export async function generate(input, output, operations) {
  if (!input || !output || !operations.length) throw new Error("Usage: godj-openapi-typescript OPENAPI.json OUTPUT.ts OPERATION_ID...");
  if (resolve(input) === resolve(output)) throw new Error("Input and generated output paths must differ");
  const text = await readFile(input, "utf8");
  // Numeric schema bounds need the source token too. A JS number rounds the
  // legal int64 maximum up before the generated client ever receives a response.
  const contract = readContract(parseDocument(text), operations);
  const ast = await openapiTS(documentForTypes(JSON.parse(text), contract), {
    alphabetize: true,
    defaultNonNullable: false,
    transform(schema) {
      if (schema.type === "integer" && schema.format === "int64") {
        return ts.factory.createKeywordTypeNode(ts.SyntaxKind.BigIntKeyword);
      }
    },
  });
  // JSON.parse also preserves names like "__proto__" as ordinary own keys.
  const plan = JSON.stringify(JSON.stringify(contract));
  const runtime = await readFile(new URL("./runtime.ts", import.meta.url), "utf8");
  const result = [
    "// Code generated from OpenAPI by GoDj. DO NOT EDIT.", astToString(ast), runtime.trimEnd(),
    `const readRoutes: ReadContract = JSON.parse(${plan});`,
    signatures(contract) + `
export async function get(operation: string, query: object = {}, options: ReadOptions = {}) {
  return requestRead(readRoutes, operation, query, options);
}
`,
  ].join("\n\n");
  const stage = await mkdtemp(join(dirname(resolve(output)), ".godj-ts-"));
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
    const [input, output, ...operations] = process.argv.slice(2);
    await generate(input, output, operations);
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
