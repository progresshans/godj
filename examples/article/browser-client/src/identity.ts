// Code generated from OpenAPI by GoDj. DO NOT EDIT.

export interface paths {
    "/api/identity/groups/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * list groups
         * @description Authentication and transport CSRF precede path, query, revision and body validation. Owners recheck current authority, credential domain, target state, revision, uniqueness and related effects in their native snapshot or transaction. Object IDs are canonical signed int64 decimal strings, including zero and negative keys, without a plus sign or leading zeroes. Read fields are explicitly selected. Writes return only confirmed ID and revision metadata and never reread a target or actor after commit. Outcome-unknown is 503 without Retry-After; reconcile durable state before another operation. Responses use Cache-Control: no-store.
         */
        get: operations["godj_conformance:groups-list"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/identity/groups/{id}/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * detail groups
         * @description Authentication and transport CSRF precede path, query, revision and body validation. Owners recheck current authority, credential domain, target state, revision, uniqueness and related effects in their native snapshot or transaction. Object IDs are canonical signed int64 decimal strings, including zero and negative keys, without a plus sign or leading zeroes. Read fields are explicitly selected. Writes return only confirmed ID and revision metadata and never reread a target or actor after commit. Outcome-unknown is 503 without Retry-After; reconcile durable state before another operation. Responses use Cache-Control: no-store.
         */
        get: operations["godj_conformance:groups-detail"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        /**
         * Patch groups
         * @description Authentication and transport CSRF precede path, query, revision and body validation. Owners recheck current authority, credential domain, target state, revision, uniqueness and related effects in their native snapshot or transaction. Object IDs are canonical signed int64 decimal strings, including zero and negative keys, without a plus sign or leading zeroes. Read fields are explicitly selected. Writes return only confirmed ID and revision metadata and never reread a target or actor after commit. Outcome-unknown is 503 without Retry-After; reconcile durable state before another operation. Responses use Cache-Control: no-store.  If-Revision must contain exactly one canonical positive decimal row revision, for example 1. No wildcard, list, weak validator or leading zero is accepted. Missing header returns 428; invalid header 400; stale revision 412. Fetch current state and resolve the conflict explicitly. Outcome-unknown returns 503 with code outcome_unknown: reconcile durable state before submitting any new operation. No-op updates retain the revision.
         */
        patch: operations["godj_conformance:groups-Patch"];
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        GoDjAPIError: {
            code: string;
            errors: {
                code: string;
                field: string;
                params: {
                    key: string;
                    value: string;
                }[];
            }[];
        };
        Group: {
            fields: {
                readonly name: string;
                readonly permissions: bigint[];
            };
            /** Format: int64 */
            id: bigint;
            /** Format: int64 */
            revision: bigint;
        };
        GroupPage: {
            /** Format: int64 */
            count: bigint;
            items: components["schemas"]["GroupSummary"][];
            /** Format: int64 */
            limit: bigint;
            /** Format: int64 */
            offset: bigint;
        };
        GroupPatch: {
            fields: {
                name?: string;
                permissions?: bigint[];
            };
        };
        GroupSummary: {
            fields: {
                readonly name: string;
            };
            /** Format: int64 */
            id: bigint;
            /** Format: int64 */
            revision: bigint;
        };
    };
    responses: never;
    parameters: never;
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    "godj_conformance:groups-list": {
        parameters: {
            query?: {
                /** @description Maximum rows, excluding collections. */
                limit?: bigint;
                /** @description Page offset. */
                offset?: bigint;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GroupPage"];
                };
            };
            /** @description Bad Request */
            400: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Forbidden */
            403: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Not Acceptable */
            406: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "godj_conformance:groups-detail": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description A nonempty UTF-8 path segment, bounded in decoded bytes as well as code points. Dot segments, slash, backslash and ASCII controls are not routed. Values are URL-escaped once, never normalized or decoded twice. The decoded and received URL paths, and URLs generated by reverse, must each fit 4096 bytes. */
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    /** @description Confirmed positive decimal row revision. */
                    Revision: bigint;
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Group"];
                };
            };
            /** @description Bad Request */
            400: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Forbidden */
            403: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Not Found */
            404: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Not Acceptable */
            406: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "godj_conformance:groups-Patch": {
        parameters: {
            query?: never;
            header: {
                /** @description One canonical positive decimal row revision, without leading zeroes. Missing is 428, invalid is 400, stale is 412. This is not an ETag. */
                "If-Revision": bigint;
            };
            path: {
                /** @description A nonempty UTF-8 path segment, bounded in decoded bytes as well as code points. Dot segments, slash, backslash and ASCII controls are not routed. Values are URL-escaped once, never normalized or decoded twice. The decoded and received URL paths, and URLs generated by reverse, must each fit 4096 bytes. */
                id: string;
            };
            cookie?: never;
        };
        /** @description Selected fields. PATCH preserves omission; PUT applies declared scalar defaults. Omitted collections are preserved. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["GroupPatch"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    /** @description Confirmed positive decimal row revision. */
                    Revision: bigint;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        /** Format: int64 */
                        id: bigint;
                        /** Format: int64 */
                        revision: bigint;
                    };
                };
            };
            /** @description Bad Request */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Not Found */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Not Acceptable */
            406: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Precondition Failed */
            412: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Request Entity Too Large */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Unsupported Media Type */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Precondition Required */
            428: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
            /** @description Service Unavailable */
            503: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
        };
    };
}


import { parseTree, visit, type Node as JSONNode, type ParseError } from "jsonc-parser";

type Shape =
  | { kind: "ref"; name: string }
  | { kind: "nullable"; item: Shape }
  | { kind: "object"; fields: Record<string, Shape>; required: string[] }
  | { kind: "array"; item: Shape; minItems?: number; maxItems?: number }
  | { kind: "json"; allowNull: boolean }
  | { kind: "int64" | "double"; minimum?: string; maximum?: string; enum?: string[] }
  | { kind: "string"; enum?: string[]; pattern?: string; minLength?: number; maxLength?: number; "x-godj-max-bytes"?: number; noNul?: boolean;
      decimal?: { digits: number; minExponent: number; maxExponent: number }; duration?: boolean; binaryBytes?: number;
      format?: "date" | "date-time" | "clock" | "uuid" }
  | { kind: "boolean" | "null" };

type QueryField = { kind: "int64" | "string" | "boolean"; required: boolean };
type IntegerHeader = { shape: Extract<Shape, { kind: "int64" | "double" }>; required: boolean;
  grammar?: "canonical-decimal" | "unsigned-digits"; maximumBytes?: number };
type OperationInput = { path?: object; query?: object; headers?: object; body?: unknown; csrfToken?: string };
type Route = {
  method: "get" | "head" | "options" | "post" | "patch" | "put" | "delete";
  pathParameters: Record<string, Shape>;
  headerParameters?: Record<string, IntegerHeader>;
  csrfHeader?: string;
  request?: { required: boolean; shape: Shape };
  path: string;
  query: Record<string, QueryField>;
  responses: Record<string, ({ media: string; body: Shape; maxContainers?: number } | { media: null }) &
    { integerHeaders?: Record<string, IntegerHeader> }>;
};
type ClientContract = { operations: Record<string, Route>; models: Record<string, Shape> };
export type ClientOptions = {
  baseURL?: string | URL;
  fetch?: typeof fetch;
  signal?: AbortSignal;
  maxResponseBytes?: number;
  maxRequestBytes?: number;
};
export type ClientResponse<R, H = {}> = {
  [S in keyof R & number]: {
    status: S;
    headers: Headers;
    integerHeaders: Readonly<S extends keyof H ? H[S] : {}>;
    body: R[S] extends { content: infer C } ? C[keyof C] : undefined;
  }
}[keyof R & number];

const minimumInt64 = -(1n << 63n);
const maximumInt64 = (1n << 63n) - 1n;
const utf8 = new TextEncoder();

function wireError(path: string, expected: string): never {
  throw new TypeError(`Invalid API value at ${path}: expected ${expected}`);
}

declare const documentBrand: unique symbol;
/** Validated JSON source, including the original spelling of every numeric token. */
export type JSONDocument = Readonly<{ text: string; [documentBrand]: true }>;
const documentSources = new WeakMap<object, string>();
const maxDocumentBytes = 1 << 20;

function boundContainers(text: string, limit: number) {
  let depth = 0;
  const enter = () => {
    if (++depth > limit) throw new RangeError("JSON exceeds the declared depth");
  };
  const leave = () => { depth--; };
  visit(text, { onObjectBegin: enter, onArrayBegin: enter, onObjectEnd: leave, onArrayEnd: leave });
}

function documentFromNode(root: JSONNode, source: string): JSONDocument {
  const raw = source.slice(root.offset, root.offset + root.length);
  if (raw.length > maxDocumentBytes || utf8.encode(raw).length > maxDocumentBytes) throw new RangeError("JSON document exceeds 1 MiB");
  let values = 0, bytes = 0;
  function stringSize(value: string) {
    if (/[\u0000\uD800-\uDFFF]/u.test(value)) throw new TypeError("Invalid JSON document string");
    let size = utf8.encode(JSON.stringify(value)).length;
    // The model counts the canonical encoding, including Go's HTML escaping.
    for (const char of value) {
      if (char === "<" || char === ">" || char === "&") size += 5;
      else if (char === "\u2028" || char === "\u2029") size += 3;
    }
    return size;
  }
  function measure(node: JSONNode, depth: number): void {
    if (depth > 64 || ++values > 65_536) throw new RangeError("JSON document exceeds its value budget");
    if (node.type === "object" || node.type === "array") {
      const children = node.children ?? [];
      if (children.length > 16_384) throw new RangeError("JSON document container is too large");
      bytes += 2 + Math.max(0, children.length - 1);
      if (node.type === "object") {
        const keys = new Set<string>();
        for (const property of children) {
          const [key, value] = property.children!;
          const name: string = key!.value;
          if (keys.has(name)) throw new TypeError("Duplicate JSON document property");
          keys.add(name);
          bytes += stringSize(name) + 1;
          measure(value!, depth + 1);
        }
      } else {
        for (const item of children) measure(item, depth + 1);
      }
    } else if (node.type === "string") bytes += stringSize(node.value);
    else {
      if (node.type === "number" && node.length > 4096) throw new RangeError("JSON number token is too long");
      bytes += node.length;
    }
    if (bytes > maxDocumentBytes) throw new RangeError("Canonical JSON document exceeds 1 MiB");
  }
  // The public serializer counts the root value as the first level.
  measure(root, 1);
  const value = Object.freeze({ text: raw }) as JSONDocument;
  documentSources.set(value, raw);
  return value;
}

export function jsonDocument(text: string): JSONDocument {
  if (typeof text !== "string") throw new TypeError("Expected JSON source text");
  if (text.length > maxDocumentBytes || utf8.encode(text).length > maxDocumentBytes) throw new RangeError("JSON document exceeds 1 MiB");
  boundContainers(text, 64);
  const errors: ParseError[] = [];
  const node = parseTree(text, errors, { disallowComments: true, allowTrailingComma: false });
  if (!node || errors.length) throw new TypeError("Expected one JSON value");
  return documentFromNode(node, text);
}

const monthLengths = [31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];

function validDate(value: string) {
  if (value.length !== 10 || !/^[0-9]{4}-[0-9]{2}-[0-9]{2}$/.test(value)) return false;
  const year = Number(value.slice(0, 4)), month = Number(value.slice(5, 7)), day = Number(value.slice(8));
  if (year === 0 || month < 1 || month > 12 || day < 1) return false;
  const leap = year % 400 === 0 || (year % 4 === 0 && year % 100 !== 0);
  return day <= (month === 2 && leap ? 29 : monthLengths[month - 1]!);
}

function validDateTime(value: string, response: boolean) {
  const day = value.slice(0, 10);
  if (!validDate(day)) return false;
  const clock = value.slice(10);
  const match = /^([Tt])([01][0-9]|2[0-3]):([0-5][0-9]):[0-5][0-9](?:\.([0-9]+))?([Zz]|[+-](?:[01][0-9]|2[0-3]):[0-5][0-9])$/.exec(clock);
  if (!match || match[0] !== clock) return false;
  const zone = match[5]!;
  if (response) return match[1] === "T" && match[4]?.length === 6 && zone === "Z";
  if (zone.length === 1) return true;
  // The server accepts local offsets only when the equivalent UTC year is still in range.
  const offset = (Number(zone.slice(1, 3)) * 60 + Number(zone.slice(4))) * (zone[0] === "-" ? -1 : 1);
  const utcMinute = Number(match[2]) * 60 + Number(match[3]) - offset;
  return (day !== "0001-01-01" || utcMinute >= 0) && (day !== "9999-12-31" || utcMinute < 24 * 60);
}

function checkString(value: string, schema: Extract<Shape, { kind: "string" }>, path: string, response = false) {
  if (/[\uD800-\uDFFF]/u.test(value)) return wireError(path, "Unicode scalar values");
  if (schema.format === "date" && !validDate(value)) return wireError(path, "a Gregorian date");
  if (schema.format === "uuid" && (value.length !== 36 || !/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/.test(value))) {
    return wireError(path, "a lowercase hyphenated UUID");
  }
  if (schema.format === "date-time" && !validDateTime(value, response)) {
    return wireError(path, response ? "a UTC instant with six fractional digits" : "a DateTime with an explicit offset in range");
  }
  if (response && schema.format === "clock" && !/^(?:[01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](?:\.(?!000000)[0-9]{6})?$/.test(value)) {
    return wireError(path, "a normalized microsecond clock");
  }
  if (schema.enum && !schema.enum.includes(value)) return wireError(path, "a declared string value");
  if (schema.binaryBytes !== undefined) {
    const pad = value.endsWith("==") ? 2 : value.endsWith("=") ? 1 : 0;
    if (value.length % 4 !== 0 || !/^[A-Za-z0-9+/]*={0,2}$/.test(value) || value.length / 4 * 3 - pad > schema.binaryBytes) {
      return wireError(path, "standard padded base64 within the decoded byte limit");
    }
    if (response && pad) {
      const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
      const last = alphabet.indexOf(value[value.length - pad - 1]!);
      if (last < 0 || (last & (pad === 2 ? 15 : 3)) !== 0) return wireError(path, "canonical base64 pad bits");
    }
  }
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

type Bounds = { minimum?: string; maximum?: string; enum?: string[] };

function checkInt64(n: bigint, bounds: Bounds, path: string) {
  if (n < minimumInt64 || n > maximumInt64 || (bounds.minimum !== undefined && n < BigInt(bounds.minimum)) ||
      (bounds.maximum !== undefined && n > BigInt(bounds.maximum))) return wireError(path, "the declared int64 range");
  if (bounds.enum && !bounds.enum.includes(String(n))) return wireError(path, "a declared int64 choice");
  return n;
}

function checkDouble(n: number, bounds: Bounds, path: string) {
  if (!Number.isFinite(n) || (bounds.minimum !== undefined && n < Number(bounds.minimum)) ||
      (bounds.maximum !== undefined && n > Number(bounds.maximum))) return wireError(path, "a finite number in range");
  return n;
}

function decodeValue(node: JSONNode, schema: Shape, models: ClientContract["models"], text: string, path: string): unknown {
  switch (schema.kind) {
    case "ref":
      return decodeValue(node, models[schema.name]!, models, text, path);
    case "nullable":
      return node.type === "null" ? null : decodeValue(node, schema.item, models, text, path);
    case "json":
      if (node.type === "null") return schema.allowNull ? null : wireError(path, "a non-null JSON document");
      return documentFromNode(node, text);
    case "null":
      return node.type === "null" ? null : wireError(path, "null");
    case "boolean":
      return node.type === "boolean" ? node.value : wireError(path, "boolean");
    case "string": {
      if (node.type !== "string") return wireError(path, "string");
      const value: string = node.value;
      return checkString(value, schema, path, true);
    }
    case "int64": {
      if (node.type !== "number" || node.length > 20) return wireError(path, "an int64 token");
      const token = text.slice(node.offset, node.offset + node.length);
      if (!/^-?(?:0|[1-9][0-9]*)$/.test(token)) return wireError(path, "an int64 token");
      return checkInt64(BigInt(token), schema, path);
    }
    case "double":
      return node.type === "number" ? checkDouble(node.value, schema, path) : wireError(path, "a JSON number");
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
      if (size > maximum) {
        if (maximum === 0) throw new TypeError("Unexpected bytes in a no-content response");
        throw new RangeError("API response exceeds maxResponseBytes");
      }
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


function record(value: unknown, path: string): Record<string, unknown> {
  if (!value || typeof value !== "object" || Array.isArray(value)) return wireError(path, "an object");
  const prototype = Object.getPrototypeOf(value);
  if (prototype !== null && Object.getPrototypeOf(prototype) !== null) return wireError(path, "a plain object");
  return value as Record<string, unknown>;
}

function byteLimit(limit: number | undefined, option: string) {
  const bytes = limit ?? (1 << 20);
  if (!Number.isSafeInteger(bytes) || bytes < 1 || bytes > (8 << 20)) throw new RangeError("Invalid " + option);
  return bytes;
}

// JSON.stringify cannot emit a bigint as a JSON number. Write numeric tokens
// directly and let the same schema enforce both input and output value domains.
function encodeBody(value: unknown, schema: Shape, models: ClientContract["models"], limit: number) {
  const parts: string[] = [];
  let remaining = limit;
  function append(text: string) {
    const bytes = text.length > remaining ? Infinity : utf8.encode(text).byteLength;
    if (bytes > remaining) throw new RangeError("API request exceeds maxRequestBytes");
    remaining -= bytes;
    parts.push(text);
  }
  function write(item: unknown, field: Shape, path: string): void {
    switch (field.kind) {
      case "ref":
        return write(item, models[field.name]!, path);
      case "nullable":
        return item === null ? append("null") : write(item, field.item, path);
      case "json": {
        const raw = item === null ? "null" : item && typeof item === "object" ? documentSources.get(item) : undefined;
        if (raw === undefined || (raw === "null" && !field.allowNull)) return wireError(path, "a validated JSON document");
        return append(raw);
      }
      case "null":
        return item === null ? append("null") : wireError(path, "null");
      case "boolean":
        return typeof item === "boolean" ? append(String(item)) : wireError(path, "boolean");
      case "int64":
        return typeof item === "bigint" ? append(String(checkInt64(item, field, path))) : wireError(path, "int64 as bigint");
      case "double":
        if (typeof item !== "number") return wireError(path, "number");
        checkDouble(item, field, path);
        return append(Object.is(item, -0) ? "-0" : String(item));
      case "string":
        if (typeof item !== "string") return wireError(path, "string");
        if (item.length > remaining) throw new RangeError("API request exceeds maxRequestBytes");
        return append(JSON.stringify(checkString(item, field, path)));
      case "array":
        if (!Array.isArray(item) || item.length < (field.minItems ?? 0) || item.length > (field.maxItems ?? Infinity)) {
          return wireError(path, "an array of the declared length");
        }
        append("[");
        for (let i = 0; i < item.length; i++) {
          if (i) append(",");
          write(item[i], field.item, path + "[" + i + "]");
        }
        return append("]");
      case "object": {
        const object = record(item, path);
        for (const key of field.required) if (!Object.hasOwn(object, key)) return wireError(path, "required property " + key);
        append("{");
        let first = true;
        for (const key of Object.keys(object)) {
          if (!Object.hasOwn(field.fields, key)) return wireError(path, "declared properties");
          if (!first) append(",");
          first = false;
          append(JSON.stringify(key));
          append(":");
          write(object[key], field.fields[key]!, path + "." + key);
        }
        return append("}");
      }
    }
  }
  write(value, schema, "body");
  return parts.join("");
}

function requestURL(route: Route, input: OperationInput, base: string | URL | undefined) {
  const path = record(input.path === undefined ? {} : input.path, "path");
  if (Object.keys(path).some(key => !Object.hasOwn(route.pathParameters, key))) return wireError("path", "declared parameters");
  const resource = route.path.replace(/\{([A-Za-z_][A-Za-z0-9_]*)\}/g, (_, key: string) => {
    const segment = Object.hasOwn(path, key) ? path[key] : undefined;
    const field = route.pathParameters[key]!;
    if (field.kind === "int64" && typeof segment === "bigint") return String(checkInt64(segment, field, "path." + key));
    if (field.kind === "string" && typeof segment === "string" && segment !== "" && segment !== "." && segment !== ".." && !/[/\\\0]/.test(segment)) {
      return encodeURIComponent(checkString(segment, field, "path." + key));
    }
    return wireError("path." + key, "a valid " + field.kind + " segment");
  });
  const origin = base ?? globalThis.location?.origin;
  if (!origin) throw new TypeError("A baseURL is required outside a browser");
  const url = new URL(resource, origin);
  if (!["http:", "https:"].includes(url.protocol) || url.username || url.password ||
      (globalThis.location && url.origin !== globalThis.location.origin)) throw new TypeError("Expected a same-origin API URL");
  const query = record(input.query === undefined ? {} : input.query, "query");
  for (const [key, field] of Object.entries(route.query)) {
    if (field.required && (!Object.hasOwn(query, key) || query[key] === undefined)) return wireError("query", "required parameter " + key);
  }
  for (const [key, value] of Object.entries(query)) {
    if (!Object.hasOwn(route.query, key)) return wireError("query", "declared parameters");
    if (value === undefined) continue;
    const kind = route.query[key]!.kind;
    if (kind === "int64") {
      if (typeof value !== "bigint") return wireError("query." + key, "int64 as bigint");
      checkInt64(value, {}, "query." + key);
    } else if (typeof value !== kind) {
      return wireError("query." + key, kind);
    } else if (typeof value === "string") {
      checkString(value, { kind: "string" }, "query." + key);
    }
    url.searchParams.set(key, String(value));
  }
  return url;
}

function setIntegerHeaders(headers: Headers, fields: Route["headerParameters"], supplied: unknown) {
  if (!fields && supplied === undefined) return;
  const values = supplied === undefined ? {} : record(supplied, "headers");
  for (const name of Object.keys(values)) {
    if (!fields || !Object.hasOwn(fields, name)) wireError("headers." + name, "a declared header parameter");
  }
  for (const [name, field] of Object.entries(fields ?? {})) {
    const path = "headers." + name;
    if (!Object.hasOwn(values, name)) {
      if (field.required) wireError(path, "a required header");
      continue;
    }
    const value = values[name];
    if (typeof value !== "bigint") return wireError(path, "an int64 as bigint");
    const text = String(checkInt64(value, field.shape, path));
    if (field.maximumBytes !== undefined && text.length > field.maximumBytes) wireError(path, "the declared header byte limit");
    headers.set(name, text);
  }
}

const noIntegerHeaders: Readonly<Record<string, bigint>> = Object.freeze(Object.create(null));

function readIntegerHeaders(headers: Headers, fields: Route["headerParameters"]) {
  if (!fields) return noIntegerHeaders;
  const values: Record<string, bigint> = Object.create(null);
  for (const [name, field] of Object.entries(fields)) {
    const text = headers.get(name), path = "headers." + name;
    if (text === null) {
      if (field.required) wireError(path, "a required response header");
      continue;
    }
    if (field.maximumBytes !== undefined && text.length > field.maximumBytes) wireError(path, "the declared header byte limit");
    // Bound the magnitude before converting it, even for a zero-padded field.
    const match = /^([+-]?)0*([0-9]{1,19})$(?![\s\S])/.exec(text);
    if (!match) return wireError(path, "one decimal int64 field");
    const value = checkInt64(BigInt(match[1]! + match[2]!), field.shape, path);
    if ((field.grammar === "canonical-decimal" && String(value) !== text) ||
        (field.grammar === "unsigned-digits" && match[1])) wireError(path, "the declared integer grammar");
    values[name] = value;
  }
  return Object.freeze(values);
}

async function sendRequest(contract: ClientContract, operation: string, input: OperationInput, options: ClientOptions) {
  if (!Object.hasOwn(contract.operations, operation)) throw new TypeError("Unknown API operation");
  if (Object.keys(record(input, "input")).some(key => !["path", "query", "headers", "body", "csrfToken"].includes(key))) {
    return wireError("input", "declared arguments");
  }
  options.signal?.throwIfAborted();
  const route = contract.operations[operation]!;
  const url = requestURL(route, input, options.baseURL);
  const headers = new Headers({ Accept: "application/json" });
  setIntegerHeaders(headers, route.headerParameters, input.headers);
  if (route.csrfHeader) {
    if (!Object.hasOwn(input, "csrfToken") || typeof input.csrfToken !== "string" || !input.csrfToken.trim()) {
      return wireError("csrfToken", "the token from an authenticated safe response");
    }
    headers.set(route.csrfHeader, input.csrfToken);
  } else if (Object.hasOwn(input, "csrfToken")) {
    return wireError("input", "no CSRF token for this operation");
  }
  let body: string | null = null;
  const requestLimit = byteLimit(options.maxRequestBytes, "maxRequestBytes");
  if (Object.hasOwn(input, "body")) {
    if (!route.request) return wireError("input", "no body for this operation");
    body = encodeBody(input.body, route.request.shape, contract.models, requestLimit);
    headers.set("Content-Type", "application/json");
  } else if (route.request?.required) {
    return wireError("input", "required request body");
  }
  const maximum = byteLimit(options.maxResponseBytes, "maxResponseBytes");
  const send = options.fetch ?? globalThis.fetch;
  const response = await send(url, { method: route.method.toUpperCase(), headers, body,
    credentials: "same-origin", redirect: "error", signal: options.signal ?? null });
  const declared = route.responses[response.status];
  let integerHeaders;
  try {
    integerHeaders = readIntegerHeaders(response.headers, declared?.integerHeaders);
  } catch (error) {
    await response.body?.cancel().catch(() => {});
    throw error;
  }
  if (declared?.media === null) {
    // A bodyless response may expose an empty stream. HEAD may also carry
    // Content-Length and Content-Type for the corresponding GET.
    await readText(response, 0);
    return { status: response.status, headers: response.headers, integerHeaders, body: undefined };
  }
  if (!declared || !declared.media || response.headers.get("content-type")?.split(";")[0]?.trim().toLowerCase() !== declared.media) {
    await response.body?.cancel();
    throw new TypeError("Undeclared API response for " + operation + " (" + response.status + ")");
  }
  const text = await readText(response, maximum);
  if (declared.maxContainers !== undefined) boundContainers(text, declared.maxContainers);
  const errors: ParseError[] = [];
  const node = declared.media === "application/json"
    ? parseTree(text, errors, { disallowComments: true, allowTrailingComma: false })
    : { type: "string" as const, value: text, offset: 0, length: text.length };
  if (!node || errors.length) return wireError("response", "JSON");
  return { status: response.status, headers: response.headers, integerHeaders, body: decodeValue(node, declared.body, contract.models, text, "response") };
}

const routes: ClientContract = JSON.parse("{\"operations\":{\"godj_conformance:groups-list\":{\"path\":\"/api/identity/groups/\",\"method\":\"get\",\"pathParameters\":{},\"query\":{\"offset\":{\"kind\":\"int64\",\"required\":false},\"limit\":{\"kind\":\"int64\",\"required\":false}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GroupPage\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"406\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"godj_conformance:groups-detail\":{\"path\":\"/api/identity/groups/{id}/\",\"method\":\"get\",\"pathParameters\":{\"id\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":512,\"x-godj-max-bytes\":512,\"pattern\":\"^([^./\\\\\\\\\\\\x00-\\\\x1f\\\\x7f][^/\\\\\\\\\\\\x00-\\\\x1f\\\\x7f]*|\\\\.[^./\\\\\\\\\\\\x00-\\\\x1f\\\\x7f][^/\\\\\\\\\\\\x00-\\\\x1f\\\\x7f]*|\\\\.\\\\.[^/\\\\\\\\\\\\x00-\\\\x1f\\\\x7f]+)$(?![\\\\s\\\\S])\"}},\"query\":{},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"Group\"},\"integerHeaders\":{\"Revision\":{\"shape\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"},\"required\":true}}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"406\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"godj_conformance:groups-Patch\":{\"path\":\"/api/identity/groups/{id}/\",\"method\":\"patch\",\"pathParameters\":{\"id\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":512,\"x-godj-max-bytes\":512,\"pattern\":\"^([^./\\\\\\\\\\\\x00-\\\\x1f\\\\x7f][^/\\\\\\\\\\\\x00-\\\\x1f\\\\x7f]*|\\\\.[^./\\\\\\\\\\\\x00-\\\\x1f\\\\x7f][^/\\\\\\\\\\\\x00-\\\\x1f\\\\x7f]*|\\\\.\\\\.[^/\\\\\\\\\\\\x00-\\\\x1f\\\\x7f]+)$(?![\\\\s\\\\S])\"}},\"query\":{},\"headerParameters\":{\"If-Revision\":{\"shape\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775806\"},\"required\":true,\"grammar\":\"canonical-decimal\",\"maximumBytes\":19}},\"csrfHeader\":\"X-Godj-Csrftoken\",\"request\":{\"required\":true,\"shape\":{\"kind\":\"ref\",\"name\":\"GroupPatch\"}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"object\",\"fields\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"},\"revision\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"}},\"required\":[\"id\",\"revision\"]},\"integerHeaders\":{\"Revision\":{\"shape\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"},\"required\":true}}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"406\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"412\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"413\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"415\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"428\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}},\"503\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}}}}},\"models\":{\"GroupSummary\":{\"kind\":\"object\",\"fields\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"},\"revision\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"},\"fields\":{\"kind\":\"object\",\"fields\":{\"name\":{\"kind\":\"string\",\"maxLength\":150}},\"required\":[\"name\"]}},\"required\":[\"id\",\"revision\",\"fields\"]},\"GroupPage\":{\"kind\":\"object\",\"fields\":{\"items\":{\"kind\":\"array\",\"item\":{\"kind\":\"ref\",\"name\":\"GroupSummary\"},\"minItems\":0,\"maxItems\":100},\"count\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"offset\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"2147483647\"},\"limit\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"100\"}},\"required\":[\"items\",\"count\",\"offset\",\"limit\"]},\"GoDjAPIError\":{\"kind\":\"object\",\"fields\":{\"code\":{\"kind\":\"string\"},\"errors\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"field\":{\"kind\":\"string\"},\"code\":{\"kind\":\"string\"},\"params\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"key\":{\"kind\":\"string\"},\"value\":{\"kind\":\"string\"}},\"required\":[\"key\",\"value\"]}}},\"required\":[\"field\",\"code\",\"params\"]}}},\"required\":[\"code\",\"errors\"]},\"Group\":{\"kind\":\"object\",\"fields\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"},\"revision\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"},\"fields\":{\"kind\":\"object\",\"fields\":{\"name\":{\"kind\":\"string\",\"maxLength\":150},\"permissions\":{\"kind\":\"array\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"}}},\"required\":[\"name\",\"permissions\"]}},\"required\":[\"id\",\"revision\",\"fields\"]},\"GroupPatch\":{\"kind\":\"object\",\"fields\":{\"fields\":{\"kind\":\"object\",\"fields\":{\"name\":{\"kind\":\"string\"},\"permissions\":{\"kind\":\"array\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"}}},\"required\":[]}},\"required\":[\"fields\"]}}}");

export function request(operation: "godj_conformance:groups-list", input?: { query?: NonNullable<operations["godj_conformance:groups-list"]["parameters"]["query"]> }, options?: ClientOptions): Promise<ClientResponse<operations["godj_conformance:groups-list"]["responses"]>>;
export function request(operation: "godj_conformance:groups-detail", input: { path: NonNullable<operations["godj_conformance:groups-detail"]["parameters"]["path"]> }, options?: ClientOptions): Promise<ClientResponse<operations["godj_conformance:groups-detail"]["responses"], { 200: Pick<operations["godj_conformance:groups-detail"]["responses"][200]["headers"], "Revision"> }>>;
export function request(operation: "godj_conformance:groups-Patch", input: { path: NonNullable<operations["godj_conformance:groups-Patch"]["parameters"]["path"]>; headers: NonNullable<operations["godj_conformance:groups-Patch"]["parameters"]["header"]>; body: NonNullable<operations["godj_conformance:groups-Patch"]["requestBody"]>["content"]["application/json"]; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["godj_conformance:groups-Patch"]["responses"], { 200: Pick<operations["godj_conformance:groups-Patch"]["responses"][200]["headers"], "Revision"> }>>;
export async function request(operation: string, input: OperationInput = {}, options: ClientOptions = {}) {
  return sendRequest(routes, operation, input, options);
}
