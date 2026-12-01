import { parseTree } from "jsonc-parser";

const schemaRoot = "#/components/schemas/";
const int64 = /^-?(?:0|[1-9][0-9]*)$/;
const comparison = ["minimum", "maximum"];
const int64Minimum = -(1n << 63n), int64Maximum = (1n << 63n) - 1n;
export const integerTypeChoices = "x-godj-typescript-enum-tokens";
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

// openapi-typescript receives ordinary JSON. Its native numeric enum would
// otherwise round large literals before the bigint type transform runs.
export function forTypeGeneration(value, overrides) {
  if (value instanceof NumericToken) return Number(value.text);
  if (Array.isArray(value)) return value.map(child => forTypeGeneration(child, overrides));
  if (!value || typeof value !== "object") return value;
  const plain = Object.fromEntries(Object.entries(value).map(([key, child]) => [key, forTypeGeneration(child, overrides)]));
  if (value.type === "integer" && value.format === "int64") {
    delete plain[integerTypeChoices];
    const choices = overrides.get(value)?.enum;
    if (choices) {
      plain[integerTypeChoices] = choices;
      delete plain.enum;
    }
  }
  // A typeless JSON field also needs the transform when it is an array item.
  if (overrides.get(value)?.kind === "json") plain.type = "object";
  return plain;
}

// Compile the OpenAPI shapes used by these responses. Local component names
// stay references so repeated models share one plan.
function shape(source, path, useModel, overrides) {
  if (!source || typeof source !== "object" || Array.isArray(source)) throw new Error(`Missing schema at ${path}`);
  const keys = Object.keys(source).filter(key => !annotations.has(key) && !key.startsWith("x-"));
  const json = source["x-godj-json"];
  if (json !== undefined) {
    const excludesNull = keys.length === 1 && keys[0] === "not" && source.not?.type === "null" && Object.keys(source.not).length === 1;
    if ((keys.length && !excludesNull) || json?.numbers !== "exact-token" || json.objectOrder !== "canonical" ||
        json.duplicateKeys !== "reject" || json.unicode !== "valid-scalar-no-nul" || json.nullInput !== "sql-null" ||
        json.limits !== "request-and-model-budgets") throw new Error(`Unsupported JSON field at ${path}`);
    const plan = { kind: "json", allowNull: !excludesNull };
    overrides.set(source, plan);
    return plan;
  }
  for (const key of keys) {
    if (!facets.has(key) && !(key === "contentEncoding" && source.type === "string" && source["x-godj-binary"])) {
      throw new Error(`Unsupported ${key} at ${path}`);
    }
  }
  if (source.enum !== undefined && source.type !== "string" && source.type !== "integer") throw new Error(`Unsupported enum at ${path}`);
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
    return { kind: "nullable", item: shape(alternatives.find(s => s.type !== "null"), path, useModel, overrides) };
  }
  switch (source.type) {
    case "object": {
      if (source.additionalProperties !== false || !source.properties || typeof source.properties !== "object" || Array.isArray(source.properties)) {
        throw new Error(`Expected a closed object at ${path}`);
      }
      const fields = Object.fromEntries(Object.entries(source.properties).map(([key, child]) =>
        [key, shape(child, `${path}.${key}`, useModel, overrides)]));
      const required = source.required ?? [];
      if (!Array.isArray(required) || new Set(required).size !== required.length || required.some(k => typeof k !== "string" || !Object.hasOwn(fields, k))) {
        throw new Error(`Invalid required properties at ${path}`);
      }
      return { kind: "object", fields, required };
    }
    case "array":
      return { kind: "array", item: shape(source.items, path + "[]", useModel, overrides), ...lengthBounds(source, ["minItems", "maxItems"], path) };
    case "integer":
    case "number": {
      const integral = source.type === "integer";
      if (integral ? source.format !== "int64" : source.format !== "double") throw new Error(`Unsupported numeric format at ${path}`);
      const plan = { kind: integral ? "int64" : "double" };
      for (const key of comparison) {
        if (source[key] !== undefined) plan[key] = numberText(source[key], integral, path);
      }
      if (source.enum !== undefined) {
        if (!Array.isArray(source.enum) || !source.enum.length) throw new Error(`Invalid integer enum at ${path}`);
        const values = source.enum.map(v => BigInt(numberText(v, true, path)));
        if (new Set(values).size !== values.length || values.some(n => n < int64Minimum || n > int64Maximum ||
            (plan.minimum !== undefined && n < BigInt(plan.minimum)) || (plan.maximum !== undefined && n > BigInt(plan.maximum)))) {
          throw new Error(`Invalid integer enum at ${path}`);
        }
        plan.enum = values.map(String);
        overrides.set(source, plan);
      }
      return plan;
    }
    case "string": {
      const plan = { kind: "string", ...lengthBounds(source, ["minLength", "maxLength", "x-godj-max-bytes"], path) };
      if (source.format !== undefined) {
        const instant = source["x-godj-datetime"];
        const uuid = source["x-godj-uuid"];
        const canonicalUUID = source.format === "uuid" && uuid?.representation === "lowercase-hyphenated" &&
          numberText(uuid.bits, true, path) === "128" && uuid.input === "uuid-alias-or-exact-unsigned-integer" &&
          uuid.integerMaximum === "340282366920938463463374607431768211455" && uuid.booleanInput === "zero-or-one" && uuid.floatingToken === "reject";
        if (source.format !== "date" && !canonicalUUID && !(source.format === "date-time" &&
            instant?.timezone === "UTC" && instant.precision === "microsecond" && instant.subMicrosecond === "truncate" &&
            instant.minimum === "0001-01-01T00:00:00.000000Z" && instant.maximum === "9999-12-31T23:59:59.999999Z")) {
          throw new Error(`Unsupported string format at ${path}`);
        }
        plan.format = source.format;
      }
      const clock = source["x-godj-time"];
      if (clock !== undefined) {
        const modelInput = clock?.inputOffset === "discard-preserving-clock" && clock.subMicrosecond === "truncate";
        const canonicalInput = clock?.inputOffset === "reject" && clock.subMicrosecond === "reject";
        if (source.format !== undefined || clock?.timezone !== "none" || clock.precision !== "microsecond" || !(modelInput || canonicalInput)) {
          throw new Error(`Unsupported clock profile at ${path}`);
        }
        plan.format = "clock";
      }
      if (source.enum !== undefined) {
        if (!Array.isArray(source.enum) || source.enum.some(v => typeof v !== "string")) throw new Error(`Invalid string enum at ${path}`);
        plan.enum = source.enum;
      }
      if (source.pattern !== undefined) {
        new RegExp(source.pattern, "u");
        plan.pattern = source.pattern;
      }
      const binary = source["x-godj-binary"];
      if (binary !== undefined) {
        if (source.contentEncoding !== "base64" || binary?.padding !== "standard-required" || binary.whitespace !== "reject" ||
            binary.nonzeroPadBits !== "accepted-input-canonical-output") throw new Error(`Unsupported base64 policy at ${path}`);
        const maximum = Number(numberText(binary.maximumDecodedBytes, true, path));
        if (!Number.isSafeInteger(maximum) || maximum < 0 || maximum > (1 << 20)) throw new Error(`Invalid binary limit at ${path}`);
        plan.binaryBytes = maximum;
        // The runtime checks alphabet, padding and decoded length together.
        if (plan.pattern === "^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$") delete plan.pattern;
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

const methods = new Set(["get", "head", "options", "post", "put", "patch", "delete"]);

function pathVariables(path) {
  if (!path.startsWith("/") || path.startsWith("//")) throw new Error(`Invalid API path: ${path}`);
  const segments = path === "/" ? [] : path.replace(/\/$/, "").slice(1).split("/");
  const variables = new Set();
  for (const segment of segments) {
    const parameter = /^\{([A-Za-z_][A-Za-z_0-9]*)\}$/.exec(segment);
    if (parameter) {
      if (variables.has(parameter[1])) throw new Error(`Repeated path parameter: ${path}`);
      variables.add(parameter[1]);
    } else if (!/^[A-Za-z0-9._~-]+$/.test(segment) || segment === "." || segment === "..") {
      throw new Error(`Unsupported API path: ${path}`);
    }
  }
  return variables;
}

// Header field names are case-insensitive, including an operation override of
// a path item's declaration. Feed the same effective declarations to both generators.
export function effectiveParameters(route, op) {
  const declared = new Map();
  for (const group of [route.parameters ?? [], op.parameters ?? []]) {
    const local = new Set();
    for (const p of group) {
      if (!["query", "path", "header"].includes(p.in) || typeof p.name !== "string" || !p.name || p.allowReserved) {
        throw new Error(`Unsupported parameter at ${op.operationId}`);
      }
      const key = JSON.stringify([p.in, p.in === "header" ? p.name.toLowerCase() : p.name]);
      if (local.has(key)) {
        throw new Error(`Unsupported or duplicate parameter at ${op.operationId}`);
      }
      local.add(key);
      declared.set(key, p);
    }
  }
  return [...declared.values()];
}

const fieldName = /^[A-Za-z0-9!#$%&'*+.^_`|~-]+$(?![\s\S])/;
// Fetch owns its forbidden request headers. GoDj's transport, representation
// and authentication headers also have their own producer.
const reservedHeaders = new Set(["accept", "authorization", "content-type", "accept-charset", "accept-encoding",
  "access-control-request-headers", "access-control-request-method", "connection", "content-length", "cookie",
  "cookie2", "date", "dnt", "expect", "host", "keep-alive", "origin", "permissions-policy", "referer", "set-cookie",
  "te", "trailer", "transfer-encoding", "upgrade", "via"]);

function integerHeader(schema, required, path, compile) {
  const shape = compile(schema, path);
  if (shape.kind !== "int64") throw new Error(`Expected an int64 header at ${path}`);
  const minimum = shape.minimum === undefined ? int64Minimum : BigInt(shape.minimum);
  const maximum = shape.maximum === undefined ? int64Maximum : BigInt(shape.maximum);
  if (minimum < int64Minimum || maximum > int64Maximum || minimum > maximum ||
      (required !== undefined && typeof required !== "boolean")) throw new Error(`Invalid header declaration at ${path}`);
  const grammar = schema["x-godj-header-integer"];
  if (grammar !== undefined && !["canonical-decimal", "unsigned-digits"].includes(grammar)) throw new Error(`Unsupported header grammar at ${path}`);
  if (grammar === "unsigned-digits" && minimum < 0n) throw new Error(`Invalid unsigned header at ${path}`);
  const maximumBytes = lengthBounds(schema, ["x-godj-max-bytes"], path)["x-godj-max-bytes"];
  if (maximumBytes !== undefined && (maximumBytes < 1 || maximumBytes > (1 << 20))) throw new Error(`Invalid header byte limit at ${path}`);
  return { shape, required: required === true, grammar, maximumBytes };
}

function parameters(path, route, op, compile, csrf) {
  const variables = pathVariables(path);
  const query = new Map(), segments = new Map(), headers = new Map();
  for (const p of effectiveParameters(route, op)) {
    if (p.in === "header") {
      const name = p.name.toLowerCase();
      if (!fieldName.test(p.name) || reservedHeaders.has(name) || name === csrf?.toLowerCase() ||
          /^(sec-|proxy-)/.test(name) || (p.style && p.style !== "simple") || p.content || p.allowEmptyValue) {
        throw new Error(`Unsupported application header at ${op.operationId}: ${p.name}`);
      }
      headers.set(p.name, integerHeader(p.schema, p.required, p.name, compile));
      continue;
    }
    const field = compile(p.schema, p.name);
    if (p.in === "path") {
      if (!variables.delete(p.name) || p.required !== true || (p.style && p.style !== "simple") || !["int64", "string"].includes(field.kind)) {
        throw new Error(`Invalid path parameter at ${op.operationId}: ${p.name}`);
      }
      segments.set(p.name, field);
    } else {
      if ((p.style && p.style !== "form") || !["int64", "string", "boolean"].includes(field.kind)) {
        throw new Error(`Unsupported query parameter at ${op.operationId}: ${p.name}`);
      }
      query.set(p.name, { kind: field.kind, required: p.required === true });
    }
  }
  if (variables.size) throw new Error(`Missing path parameters at ${op.operationId}`);
  return { pathParameters: Object.fromEntries(segments), query: Object.fromEntries(query),
    headerParameters: headers.size ? Object.fromEntries(headers) : undefined };
}

// GoDj publishes the masked header and its companion HttpOnly cookie together.
// Session state belongs to the browser and the caller supplies a token per write.
function csrfHeader(document, op, method) {
  const groups = op.security ?? document.security ?? [];
  if (!Array.isArray(groups) || groups.length > 1) throw new Error(`Unsupported authentication alternatives for ${op.operationId}`);
  const group = groups.length ? groups[0] : {};
  if (!group || typeof group !== "object" || Array.isArray(group)) throw new Error(`Invalid security requirement for ${op.operationId}`);
  let header;
  for (const [key, scopes] of Object.entries(group)) {
    const scheme = document.components?.securitySchemes?.[key];
    if (!Array.isArray(scopes) || scopes.length || scheme?.type !== "apiKey" || typeof scheme.name !== "string" || !scheme.name) {
      throw new Error(`Unsupported authentication for ${op.operationId}`);
    }
    if (scheme.in === "cookie") continue;
    if (scheme.in !== "header" || key !== "csrfHeader" || !/^x-[!#$%&'*+.^_`|~0-9a-z-]+$/i.test(scheme.name) ||
        /^x-(forwarded-|real-ip$)/i.test(scheme.name)) throw new Error(`Unsupported authentication header for ${op.operationId}`);
    header = scheme.name;
  }
  if (Object.hasOwn(group, "csrfCookie") !== Boolean(header) || (header && ["get", "head", "options"].includes(method))) {
    throw new Error(`Invalid CSRF cookie and header at ${op.operationId}`);
  }
  return header;
}

function requestBody(op, method, compile) {
  if (!op.requestBody) return;
  const body = op.requestBody;
  const media = Object.keys(body.content ?? {});
  if (method === "get" || method === "head" || media.length !== 1 || media[0] !== "application/json") {
    throw new Error(`Unsupported request body for ${op.operationId}`);
  }
  return { required: body.required === true, shape: compile(body.content[media[0]].schema, op.operationId + " request") };
}

function responses(op, method, compile) {
  const result = new Map();
  for (const [status, response] of Object.entries(op.responses ?? {})) {
    if (!/^[1-5][0-9]{2}$/.test(status)) throw new Error(`Unsupported status at ${op.operationId}`);
    const headers = new Map(), seen = new Set();
    for (const [name, header] of Object.entries(response.headers ?? {})) {
      const folded = name.toLowerCase();
      if (!fieldName.test(name) || seen.has(folded)) throw new Error(`Invalid or duplicate response header at ${op.operationId}: ${name}`);
      seen.add(folded);
      if (header.schema?.type === "integer") {
        if (["set-cookie", "set-cookie2"].includes(folded) || (header.style && header.style !== "simple")) throw new Error(`Unsupported response header: ${name}`);
        headers.set(name, integerHeader(header.schema, header.required, name, compile));
      }
    }
    const headerPlan = headers.size ? { integerHeaders: Object.fromEntries(headers) } : {};
    const media = Object.keys(response.content ?? {});
    if (method === "head" || status === "204" || status === "205" || (method === "options" && media.length === 0)) {
      if (media.length) throw new Error(`Unexpected body at ${op.operationId} ${status}`);
      result.set(status, { media: null, ...headerPlan });
      continue;
    }
    if (media.length !== 1 || !["application/json", "text/plain"].includes(media[0])) {
      throw new Error(`Unsupported response at ${op.operationId} ${status}`);
    }
    const body = compile(response.content[media[0]].schema, `${op.operationId} ${status}`);
    if (media[0] === "text/plain" && body.kind !== "string") throw new Error("Expected text/plain string");
    result.set(status, { media: media[0], body, ...headerPlan });
  }
  if (!result.size) throw new Error(`No responses for ${op.operationId}`);
  return Object.fromEntries(result);
}

function boundDocumentResponses(operations, models) {
  const known = new WeakMap();
  function containers(shape) {
    if (known.has(shape)) return known.get(shape);
    let result;
    if (shape.kind === "ref") result = containers(models.get(shape.name));
    else if (shape.kind === "nullable") result = containers(shape.item);
    else if (shape.kind === "json") result = { depth: 64, document: true };
    else if (shape.kind === "object" || shape.kind === "array") {
      const children = shape.kind === "array" ? [shape.item] : Object.values(shape.fields);
      result = children.reduce((bound, child) => {
        const member = containers(child);
        return { depth: Math.max(bound.depth, 1 + member.depth), document: bound.document || member.document };
      }, { depth: 1, document: false });
    } else result = { depth: 0, document: false };
    known.set(shape, result);
    return result;
  }
  for (const route of operations.values()) {
    for (const response of Object.values(route.responses)) {
      if (response.media !== "application/json") continue;
      const bound = containers(response.body);
      if (bound.document) response.maxContainers = bound.depth;
    }
  }
}

export function readContract(document, names, overrides = new WeakMap()) {
  if (!document.openapi?.startsWith("3.1.") || !Array.isArray(names) || !names.length ||
      names.some(name => typeof name !== "string" || !name) || new Set(names).size !== names.length) {
    throw new Error("Select distinct operation IDs from an OpenAPI 3.1 document");
  }
  const schemas = document.components?.schemas ?? {};
  const models = new Map();
  const visiting = new Set();
  function compile(source, path) { return shape(source, path, useModel, overrides); }
  function useModel(name) {
    if (models.has(name)) return;
    if (!Object.hasOwn(schemas, name) || visiting.has(name)) throw new Error(`Unknown or recursive schema: ${name}`);
    visiting.add(name);
    models.set(name, compile(schemas[name], name));
    visiting.delete(name);
  }
  const operations = new Map();
  for (const [path, route] of Object.entries(document.paths)) {
    for (const [method, op] of Object.entries(route)) {
      if (!op || !names.includes(op.operationId)) continue;
      if (!methods.has(method) || operations.has(op.operationId)) throw new Error(`Unsupported or repeated operation: ${op.operationId}`);
      const servers = op.servers ?? route.servers ?? document.servers ?? [];
      if (!Array.isArray(servers) || servers.some(server => server.url !== "/")) {
        throw new Error(`Expected root-relative same-origin routes at ${op.operationId}`);
      }
      const csrf = csrfHeader(document, op, method);
      const reservedCSRF = document.components?.securitySchemes?.csrfHeader?.name;
      operations.set(op.operationId, { path, method, ...parameters(path, route, op, compile, typeof reservedCSRF === "string" ? reservedCSRF : csrf),
        csrfHeader: csrf, request: requestBody(op, method, compile), responses: responses(op, method, compile) });
    }
  }
  for (const name of names) if (!operations.has(name)) throw new Error(`Unknown operation: ${name}`);
  boundDocumentResponses(operations, models);
  return { operations: Object.fromEntries(operations), models: Object.fromEntries(models) };
}
