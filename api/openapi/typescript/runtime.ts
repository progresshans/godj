import { parseTree, type Node as JSONNode, type ParseError } from "jsonc-parser";

type Shape =
  | { kind: "ref"; name: string }
  | { kind: "nullable"; item: Shape }
  | { kind: "object"; fields: Record<string, Shape>; required: string[] }
  | { kind: "array"; item: Shape; minItems?: number; maxItems?: number }
  | { kind: "int64" | "double"; minimum?: string; maximum?: string }
  | { kind: "string"; enum?: string[]; pattern?: string; minLength?: number; maxLength?: number; "x-godj-max-bytes"?: number; noNul?: boolean;
      decimal?: { digits: number; minExponent: number; maxExponent: number }; duration?: boolean }
  | { kind: "boolean" | "null" };

type QueryField = { kind: "int64" | "string" | "boolean"; required: boolean };
type ReadRoute = {
  path: string;
  query: Record<string, QueryField>;
  responses: Record<string, { media: string; body: Shape }>;
};
type ReadContract = { operations: Record<string, ReadRoute>; models: Record<string, Shape> };
export type ReadOptions = {
  baseURL?: string | URL;
  fetch?: typeof fetch;
  signal?: AbortSignal;
  maxResponseBytes?: number;
};
export type ReadResponse<R> = {
  [S in keyof R & number]: {
    status: S;
    headers: Headers;
    body: R[S] extends { content: infer C } ? C[keyof C] : never;
  }
}[keyof R & number];

const minimumInt64 = -(1n << 63n);
const maximumInt64 = (1n << 63n) - 1n;
const utf8 = new TextEncoder();

function wireError(path: string, expected: string): never {
  throw new TypeError(`Invalid API response at ${path}: expected ${expected}`);
}

function decodeValue(node: JSONNode, schema: Shape, models: ReadContract["models"], text: string, path: string): unknown {
  switch (schema.kind) {
    case "ref":
      return decodeValue(node, models[schema.name]!, models, text, path);
    case "nullable":
      return node.type === "null" ? null : decodeValue(node, schema.item, models, text, path);
    case "null":
      return node.type === "null" ? null : wireError(path, "null");
    case "boolean":
      return node.type === "boolean" ? node.value : wireError(path, "boolean");
    case "string": {
      if (node.type !== "string") return wireError(path, "string");
      const value: string = node.value;
      if (/[\uD800-\uDFFF]/u.test(value)) return wireError(path, "Unicode scalar values");
      if (schema.enum && !schema.enum.includes(value)) return wireError(path, "a declared string value");
      if (schema.pattern && !new RegExp(schema.pattern, "u").test(value)) return wireError(path, "the declared string pattern");
      if (schema.minLength !== undefined || schema.maxLength !== undefined) {
        const length = Array.from(value).length;
        if (length < (schema.minLength ?? 0) || length > (schema.maxLength ?? Infinity)) return wireError(path, "the declared string length");
      }
      if (schema.noNul && value.includes("\0")) return wireError(path, "a string without NUL");
      const bytes = schema["x-godj-max-bytes"];
      if (bytes !== undefined && utf8.encode(value).length > bytes) return wireError(path, "the declared byte length");
      if (schema.decimal) {
        const [whole, fraction = ""] = value.replace(/^-/, "").split(".");
        const digits = whole! + fraction;
        const first = digits.search(/[1-9]/);
        if (first >= 0) {
          const exponent = whole!.length - first - 1;
          const significant = digits.slice(first).replace(/0+$/, "").length;
          if (significant > schema.decimal.digits || exponent < schema.decimal.minExponent || exponent > schema.decimal.maxExponent) {
            return wireError(path, "the declared exact decimal range");
          }
        }
      }
      if (schema.duration && value.endsWith(".000000")) return wireError(path, "a normalized duration");
      return value;
    }
    case "int64": {
      if (node.type !== "number" || node.length > 20) return wireError(path, "an int64 token");
      const token = text.slice(node.offset, node.offset + node.length);
      if (!/^-?(?:0|[1-9][0-9]*)$/.test(token)) return wireError(path, "an int64 token");
      const n = BigInt(token);
      if (n < minimumInt64 || n > maximumInt64 || (schema.minimum !== undefined && n < BigInt(schema.minimum)) ||
          (schema.maximum !== undefined && n > BigInt(schema.maximum))) return wireError(path, "the declared int64 range");
      return n;
    }
    case "double": {
      if (node.type !== "number") return wireError(path, "a JSON number");
      const n: number = node.value;
      if (!Number.isFinite(n) || (schema.minimum !== undefined && n < Number(schema.minimum)) ||
          (schema.maximum !== undefined && n > Number(schema.maximum))) return wireError(path, "a finite number in range");
      return n;
    }
    case "array": {
      const items = node.children ?? [];
      if (node.type !== "array" || items.length < (schema.minItems ?? 0) || items.length > (schema.maxItems ?? Infinity)) {
        return wireError(path, "an array of the declared length");
      }
      return items.map((item, index) => decodeValue(item, schema.item, models, text, `${path}[${index}]`));
    }
    case "object": {
      if (node.type !== "object") return wireError(path, "an object");
      const fields = new Map<string, unknown>();
      for (const property of node.children ?? []) {
        const [name, child] = property.children!;
        const key: string = name!.value;
        if (fields.has(key) || !Object.hasOwn(schema.fields, key)) return wireError(path, "unique declared properties");
        fields.set(key, decodeValue(child!, schema.fields[key]!, models, text, `${path}.${key}`));
      }
      for (const key of schema.required) {
        if (!fields.has(key)) return wireError(path, `required property ${key}`);
      }
      return Object.fromEntries(fields);
    }
  }
}

async function readText(response: Response, maximum: number): Promise<string> {
  if (!response.body) return "";
  const reader = response.body.getReader();
  const decoder = new TextDecoder("utf-8", { fatal: true });
  const chunks: string[] = [];
  let size = 0;
  try {
    for (;;) {
      const { value, done } = await reader.read();
      if (done) break;
      size += value.byteLength;
      if (size > maximum) throw new RangeError("API response exceeds maxResponseBytes");
      chunks.push(decoder.decode(value, { stream: true }));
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

async function requestRead(contract: ReadContract, operation: string, query: object, options: ReadOptions) {
  if (!Object.hasOwn(contract.operations, operation)) throw new TypeError("Unknown API operation");
  const route = contract.operations[operation]!;
  if (!query || typeof query !== "object" || Array.isArray(query)) throw new TypeError("Expected query parameters as an object");
  const origin = options.baseURL ?? globalThis.location?.origin;
  if (!origin) throw new TypeError("A baseURL is required outside a browser");
  const url = new URL(route.path, origin);
  if (!["http:", "https:"].includes(url.protocol) || url.username || url.password ||
      (globalThis.location && url.origin !== globalThis.location.origin)) throw new TypeError("Expected a same-origin API URL");
  for (const [key, field] of Object.entries(route.query)) {
    if (field.required && (!Object.hasOwn(query, key) || Reflect.get(query, key) === undefined)) throw new TypeError(`Missing query parameter ${key}`);
  }
  for (const [key, value] of Object.entries(query)) {
    if (!Object.hasOwn(route.query, key)) throw new TypeError(`Unknown query parameter ${key}`);
    if (value === undefined) continue;
    const kind = route.query[key]!.kind;
    if (kind === "int64" ? typeof value !== "bigint" || value < minimumInt64 || value > maximumInt64 : typeof value !== kind) {
      throw new TypeError(`Invalid ${kind} query parameter ${key}`);
    }
    url.searchParams.set(key, String(value));
  }
  const maximum = options.maxResponseBytes ?? (1 << 20);
  if (!Number.isSafeInteger(maximum) || maximum < 1 || maximum > (8 << 20)) throw new RangeError("Invalid maxResponseBytes");
  options.signal?.throwIfAborted();
  const send = options.fetch ?? globalThis.fetch;
  const response = await send(url, { method: "GET", headers: { Accept: "application/json" },
    credentials: "same-origin", redirect: "error", signal: options.signal ?? null });
  const declared = route.responses[response.status];
  if (!declared || response.headers.get("content-type")?.split(";")[0]?.trim().toLowerCase() !== declared.media) {
    await response.body?.cancel();
    throw new TypeError(`Undeclared API response for ${operation} (${response.status})`);
  }
  const text = await readText(response, maximum);
  const errors: ParseError[] = [];
  const node = declared.media === "application/json"
    ? parseTree(text, errors, { disallowComments: true, allowTrailingComma: false })
    : { type: "string" as const, value: text, offset: 0, length: text.length };
  if (!node || errors.length) return wireError("$", "JSON");
  return { status: response.status, headers: response.headers, body: decodeValue(node, declared.body, contract.models, text, "$") };
}
