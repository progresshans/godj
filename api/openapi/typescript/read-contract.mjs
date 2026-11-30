import { parseTree } from "jsonc-parser";

const schemaRoot = "#/components/schemas/";
const int64 = /^-?(?:0|[1-9][0-9]*)$/;
const comparison = ["minimum", "maximum"];
const annotations = new Set(["title", "description", "default", "examples", "example", "deprecated", "readOnly", "writeOnly"]);
const facets = new Set(["type", "format", "$ref", "anyOf", "properties", "additionalProperties", "required", "items",
  "minItems", "maxItems", "minimum", "maximum", "enum", "pattern", "minLength", "maxLength"]);

class NumericToken {
  constructor(text) { this.text = text; }
}

export function parseDocument(text) {
  const errors = [];
  const root = parseTree(text, errors, { disallowComments: true, allowTrailingComma: false });
  if (!root || errors.length) throw new Error("Invalid OpenAPI JSON");
  function value(node) {
    if (node.type === "number") return new NumericToken(text.slice(node.offset, node.offset + node.length));
    if (node.type === "array") return (node.children ?? []).map(value);
    if (node.type === "object") {
      const properties = new Map();
      for (const property of node.children ?? []) {
        const [key, child] = property.children;
        if (properties.has(key.value)) throw new Error(`Duplicate OpenAPI property at offset ${key.offset}`);
        properties.set(key.value, value(child));
      }
      return Object.fromEntries(properties);
    }
    return node.value;
  }
  return value(root);
}

function numberText(value, integer, path) {
  if (!(value instanceof NumericToken) || (integer && !int64.test(value.text)) || !Number.isFinite(Number(value.text))) {
    throw new Error(`Invalid numeric bound at ${path}`);
  }
  return value.text;
}

function lengthBounds(source, keys, path) {
  const out = {};
  for (const key of keys) {
    if (source[key] === undefined) continue;
    const value = Number(numberText(source[key], true, path));
    if (!Number.isSafeInteger(value) || value < 0) throw new Error(`Invalid ${key} at ${path}`);
    out[key] = value;
  }
  return out;
}

// Compile the OpenAPI shapes used by these responses. Local component names
// stay references so repeated models share one plan.
function shape(source, path, useModel) {
  if (!source || typeof source !== "object" || Array.isArray(source)) throw new Error(`Missing schema at ${path}`);
  const keys = Object.keys(source).filter(key => !annotations.has(key) && !key.startsWith("x-"));
  for (const key of keys) if (!facets.has(key)) throw new Error(`Unsupported ${key} at ${path}`);
  if (source.enum !== undefined && source.type !== "string") throw new Error(`Unsupported enum at ${path}`);
  if (source.$ref !== undefined) {
    if (typeof source.$ref !== "string" || !source.$ref.startsWith(schemaRoot) || keys.length !== 1) {
      throw new Error(`Unsupported schema reference at ${path}`);
    }
    const name = source.$ref.slice(schemaRoot.length);
    useModel(name);
    return { kind: "ref", name };
  }
  if (source.anyOf !== undefined) {
    const alternatives = source.anyOf;
    if (keys.length !== 1 || !Array.isArray(alternatives) || alternatives.length !== 2 || alternatives.filter(s => s.type === "null").length !== 1) {
      throw new Error(`Expected a nullable value at ${path}`);
    }
    return { kind: "nullable", item: shape(alternatives.find(s => s.type !== "null"), path, useModel) };
  }
  switch (source.type) {
    case "object": {
      if (source.additionalProperties !== false || !source.properties || typeof source.properties !== "object" || Array.isArray(source.properties)) {
        throw new Error(`Expected a closed object at ${path}`);
      }
      const fields = Object.fromEntries(Object.entries(source.properties).map(([key, child]) =>
        [key, shape(child, `${path}.${key}`, useModel)]));
      const required = source.required ?? [];
      if (!Array.isArray(required) || new Set(required).size !== required.length || required.some(k => !Object.hasOwn(fields, k))) {
        throw new Error(`Invalid required properties at ${path}`);
      }
      return { kind: "object", fields, required };
    }
    case "array":
      return { kind: "array", item: shape(source.items, path + "[]", useModel), ...lengthBounds(source, ["minItems", "maxItems"], path) };
    case "integer":
    case "number": {
      const integral = source.type === "integer";
      if (integral ? source.format !== "int64" : source.format !== "double") throw new Error(`Unsupported numeric format at ${path}`);
      const plan = { kind: integral ? "int64" : "double" };
      for (const key of comparison) {
        if (source[key] !== undefined) plan[key] = numberText(source[key], integral, path);
      }
      return plan;
    }
    case "string": {
      if (source.format !== undefined) throw new Error(`Unsupported string format at ${path}`);
      const plan = { kind: "string", ...lengthBounds(source, ["minLength", "maxLength", "x-godj-max-bytes"], path) };
      if (source.enum !== undefined) {
        if (!Array.isArray(source.enum) || source.enum.some(v => typeof v !== "string")) throw new Error(`Invalid string enum at ${path}`);
        plan.enum = source.enum;
      }
      if (source.pattern !== undefined) {
        new RegExp(source.pattern, "u");
        plan.pattern = source.pattern;
      }
      if (source["x-godj-no-nul"] === true) plan.noNul = true;
      const decimal = source["x-godj-decimal"];
      if (decimal && Object.hasOwn(decimal, "maxSignificantDigits")) {
        if (decimal.representation !== "canonical-decimal-string") throw new Error(`Unsupported decimal representation at ${path}`);
        const limits = ["maxSignificantDigits", "minimumAdjustedExponent", "maximumAdjustedExponent"]
          .map(key => Number(numberText(decimal[key], true, path)));
        if (!limits.every(Number.isSafeInteger) || limits[0] < 1 || limits[1] > limits[2]) throw new Error(`Invalid decimal limits at ${path}`);
        plan.decimal = { digits: limits[0], minExponent: limits[1], maxExponent: limits[2] };
      }
      if (source["x-godj-duration"] !== undefined) {
        if (source["x-godj-duration"] !== "normalized-days-and-microseconds") throw new Error(`Unsupported duration at ${path}`);
        plan.duration = true;
      }
      return plan;
    }
    case "boolean":
    case "null":
      return { kind: source.type };
    default:
      throw new Error(`Unsupported response type at ${path}`);
  }
}

export function readContract(document, names) {
  if (!document.openapi?.startsWith("3.1.") || !names.length || new Set(names).size !== names.length) {
    throw new Error("Select distinct operation IDs from an OpenAPI 3.1 document");
  }
  const schemas = document.components?.schemas ?? {};
  const models = new Map();
  const visiting = new Set();
  function useModel(name) {
    if (models.has(name)) return;
    if (!Object.hasOwn(schemas, name) || visiting.has(name)) throw new Error(`Unknown or recursive response schema: ${name}`);
    visiting.add(name);
    models.set(name, shape(schemas[name], name, useModel));
    visiting.delete(name);
  }
  const operations = new Map();
  for (const [path, route] of Object.entries(document.paths)) {
    const op = route.get;
    if (!op || !names.includes(op.operationId)) continue;
    if (operations.has(op.operationId) || !/^\/(?!\/)/.test(path) || /[{}?#\\]/.test(path) || route.parameters || op.requestBody) {
      throw new Error(`Expected a unique literal GET route for ${op.operationId}`);
    }
    const security = op.security ?? document.security ?? [];
    if (!Array.isArray(security) || security.some(group => Object.keys(group).some(name => {
      const scheme = document.components?.securitySchemes?.[name];
      return scheme?.type !== "apiKey" || scheme.in !== "cookie";
    }))) throw new Error(`Unsupported browser authentication for ${op.operationId}`);
    const query = new Map();
    for (const p of op.parameters ?? []) {
      if (p.in !== "query" || !p.name || query.has(p.name) || (p.style && p.style !== "form") || p.allowReserved) {
        throw new Error(`Unsupported query parameter for ${op.operationId}`);
      }
      const arg = shape(p.schema, p.name, useModel);
      if (!["int64", "string", "boolean"].includes(arg.kind)) throw new Error(`Unsupported query value at ${p.name}`);
      query.set(p.name, { kind: arg.kind, required: p.required === true });
    }
    const responses = new Map();
    for (const [status, response] of Object.entries(op.responses)) {
      const media = Object.keys(response.content ?? {});
      if (!/^[1-5][0-9]{2}$/.test(status) || media.length !== 1 || !["application/json", "text/plain"].includes(media[0])) {
        throw new Error(`Unsupported response at ${op.operationId} ${status}`);
      }
      const body = shape(response.content[media[0]].schema, `${op.operationId} ${status}`, useModel);
      if (media[0] === "text/plain" && body.kind !== "string") throw new Error("Expected text/plain string");
      responses.set(status, { media: media[0], body });
    }
    if (!responses.size) throw new Error(`No responses for ${op.operationId}`);
    operations.set(op.operationId, { path, query: Object.fromEntries(query), responses: Object.fromEntries(responses) });
  }
  for (const name of names) if (!operations.has(name)) throw new Error(`Unknown or unsupported GET operation: ${name}`);
  return { operations: Object.fromEntries(operations), models: Object.fromEntries(models) };
}
