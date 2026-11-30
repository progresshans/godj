// Code generated from OpenAPI by GoDj. DO NOT EDIT.

export interface paths {
    "/api/labels/usage/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read label usage
         * @description Labels in the application's category, ordered by label ID, including labels with no tickets. Counts and numeric metrics include only linked tickets in the same category. total counts tickets, open counts tickets that are not closed, and closed is total minus open. expected_cost_total and elapsed_total are sums; effort_average is the mean of present effort values. adjusted_cost_total sums expected_cost * factor + delta for each ticket with a cost. Exact Decimal strings preserve every result digit without changing stored values. factor defaults to 1 and accepts up to 2 whole digits and 4 decimal places; delta defaults to 0 and accepts up to 12 whole digits and 2 decimal places. Missing costs stay null even when factor is zero, and delta is never applied to missing costs. adjusted_elapsed_total sums elapsed * elapsed_factor / elapsed_divisor for each ticket with elapsed time. Exact fractions are retained through each calculation and the sum, then the final total is rounded to the nearest microsecond with ties to even. Each intermediate Duration must remain within the full model range; any invalid or unrepresentable result fails the whole response. elapsed_factor and elapsed_divisor default to 1, each allowing up to 2 whole digits and 4 decimal places. The divisor must be strictly positive; the factor may be zero or negative. Missing elapsed times stay null, including with a zero factor. Stored elapsed times are unchanged. Parameters use canonical Decimal strings without exponent, plus sign, leading zeros or fractional trailing zeros; negative zero is accepted except for elapsed_divisor. Missing numeric values, including empty relationships, are null. usage accepts all, used or unused, defaulting to all; used means at least one in-category ticket. p is a canonical positive page number. Pages contain at most 20 labels; total_labels counts matching labels before pagination, including empty and past-end pages. Category, count and rows share one read snapshot. Both ViewLabel and ViewTicket are required before parsing or lookup. Unknown/duplicate parameters, malformed encoding, empty values and queries longer than 128 bytes are rejected.
         */
        get: operations["helpdesk:label-usage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/tickets/summary/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Summarize tickets by priority
         * @description Groups tickets in the application's fixed category by their stored priority, retaining null and every legacy int64 value. raise_to_priority and raise_to_label preview one priority raise: null becomes Normal (0), Low (-1) becomes Normal, and Normal becomes Urgent (1); Urgent and legacy values are unchanged. would_change reports that difference. The preview is computed in the same read snapshot and does not authorize or execute a write. A later command reads the values then current. Total counts all tickets; open counts those whose closed flag is false, and closed is total minus open. open_basis_points is the integer part of (10000 * open / total), computed in the database after grouping; 100 basis points equals one percent. expected_cost_total is an exact canonical decimal string, effort_average is a finite binary64 number, and elapsed_total is a normalized duration string. Each metric excludes missing values and is null when no value is present; zero remains a value. Decimal totals can exceed the source field precision. Unrepresentable or non-finite metrics fail the response. min_open filters group counts and min_open_basis_points filters the derived open share from 0 through 10000, then results are ordered by open count descending and priority descending with null last. Pages contain at most 20 groups; total_groups is the count after filtering and before pagination, including on empty or past-end pages. Category identity/name, rows and total share one read snapshot per request. Separate page requests observe current state independently. This is a read-only operation without audit, ticket-body loading or digest repair. ViewTicket is the only business permission, checked before parsing and lookup. Query strings are limited to 128 bytes; unknown/duplicate parameters, empty values, malformed encoding and non-canonical decimal integers are rejected.
         */
        get: operations["helpdesk:ticket-summary"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        CategorySummary: {
            /** Format: int64 */
            id: bigint;
            name: string;
        };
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
        LabelUsage: {
            category: components["schemas"]["CategorySummary"];
            delta: string;
            elapsed_divisor: string;
            elapsed_factor: string;
            factor: string;
            /** Format: int64 */
            next_page?: bigint;
            /** Format: int64 */
            page: bigint;
            /** Format: int64 */
            page_size: bigint;
            /** Format: int64 */
            previous_page?: bigint;
            results: {
                adjusted_cost_total: string | null;
                adjusted_elapsed_total: string | null;
                /** Format: int64 */
                closed: bigint;
                effort_average: number | null;
                elapsed_total: string | null;
                expected_cost_total: string | null;
                /** Format: int64 */
                id: bigint;
                name: string;
                /** Format: int64 */
                open: bigint;
                /** Format: int64 */
                total: bigint;
            }[];
            /** Format: int64 */
            total_labels: bigint;
            usage: string;
        };
        TicketSummary: {
            category: components["schemas"]["CategorySummary"];
            /** Format: int64 */
            min_open: bigint;
            /** Format: int64 */
            min_open_basis_points: bigint;
            /** Format: int64 */
            page: bigint;
            /** Format: int64 */
            page_size: bigint;
            results: {
                /** Format: int64 */
                closed: bigint;
                effort_average: number | null;
                elapsed_total: string | null;
                expected_cost_total: string | null;
                /** Format: int64 */
                open: bigint;
                /** Format: int64 */
                open_basis_points: bigint;
                priority: bigint | null;
                priority_label: string;
                raise_to_label: string;
                /** Format: int64 */
                raise_to_priority: bigint;
                /** Format: int64 */
                total: bigint;
                would_change: boolean;
            }[];
            /** Format: int64 */
            total_groups: bigint;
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
    "helpdesk:label-usage": {
        parameters: {
            query?: {
                /** @description Exact adjustment applied to each present ticket cost before summing; up to 12 whole digits and 2 decimal places. Defaults to 0. */
                delta?: string;
                /** @description Exact positive elapsed-time divisor, up to 2 whole digits and 4 decimal places; defaults to 1. Zero and negative values are rejected. */
                elapsed_divisor?: string;
                /** @description Exact elapsed-time multiplier, up to 2 whole digits and 4 decimal places; defaults to 1. Each present elapsed time is multiplied then divided before summing; only the final total is rounded to the nearest microsecond, with ties to even. */
                elapsed_factor?: string;
                /** @description Exact multiplier applied to each present ticket cost before summing; up to 2 whole digits and 4 decimal places. Defaults to 1. */
                factor?: string;
                /** @description Page number; canonical positive decimal integer. */
                p?: bigint;
                /** @description Include all labels, labels with at least one in-category ticket, or labels without in-category tickets. */
                usage?: "all" | "used" | "unused";
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The current category and filtered label usage page. */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["LabelUsage"];
                };
            };
            /** @description Invalid label usage query parameters. */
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
            /** @description The current account no longer permits this operation. */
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
            /** @description The application's category no longer exists. */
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
    "helpdesk:ticket-summary": {
        parameters: {
            query?: {
                /** @description Minimum open tickets in each returned group; canonical nonnegative int64 decimal integer. */
                min_open?: bigint;
                /** @description Minimum open share in basis points, from 0 to 10000; 100 basis points equals one percent. Canonical decimal integer. */
                min_open_basis_points?: bigint;
                /** @description Page number; canonical positive decimal integer. */
                p?: bigint;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The current category and consistent filtered group page. */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TicketSummary"];
                };
            };
            /** @description Invalid summary query parameters. */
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
            /** @description The current account no longer permits this operation. */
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
            /** @description The application's current category no longer exists. */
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
}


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

const readRoutes: ReadContract = JSON.parse("{\"operations\":{\"helpdesk:label-usage\":{\"path\":\"/api/labels/usage/\",\"query\":{\"p\":{\"kind\":\"int64\",\"required\":false},\"usage\":{\"kind\":\"string\",\"required\":false},\"factor\":{\"kind\":\"string\",\"required\":false},\"delta\":{\"kind\":\"string\",\"required\":false},\"elapsed_factor\":{\"kind\":\"string\",\"required\":false},\"elapsed_divisor\":{\"kind\":\"string\",\"required\":false}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"LabelUsage\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:ticket-summary\":{\"path\":\"/api/tickets/summary/\",\"query\":{\"p\":{\"kind\":\"int64\",\"required\":false},\"min_open\":{\"kind\":\"int64\",\"required\":false},\"min_open_basis_points\":{\"kind\":\"int64\",\"required\":false}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"TicketSummary\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}}},\"models\":{\"CategorySummary\":{\"kind\":\"object\",\"fields\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"},\"name\":{\"kind\":\"string\"}},\"required\":[\"id\",\"name\"]},\"LabelUsage\":{\"kind\":\"object\",\"fields\":{\"category\":{\"kind\":\"ref\",\"name\":\"CategorySummary\"},\"page\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"50001\"},\"page_size\":{\"kind\":\"int64\",\"minimum\":\"20\",\"maximum\":\"20\"},\"previous_page\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"50000\"},\"next_page\":{\"kind\":\"int64\",\"minimum\":\"2\",\"maximum\":\"50001\"},\"usage\":{\"kind\":\"string\"},\"factor\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}},\"delta\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}},\"elapsed_factor\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}},\"elapsed_divisor\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}},\"total_labels\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"results\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"},\"name\":{\"kind\":\"string\"},\"total\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"open\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"closed\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"expected_cost_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}}},\"adjusted_cost_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}}},\"effort_average\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"double\",\"minimum\":\"-1.7976931348623157e+308\",\"maximum\":\"1.7976931348623157e+308\"}},\"elapsed_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}},\"adjusted_elapsed_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}}},\"required\":[\"id\",\"name\",\"total\",\"open\",\"closed\",\"expected_cost_total\",\"adjusted_cost_total\",\"effort_average\",\"elapsed_total\",\"adjusted_elapsed_total\"]},\"minItems\":0,\"maxItems\":20}},\"required\":[\"category\",\"page\",\"page_size\",\"usage\",\"factor\",\"delta\",\"elapsed_factor\",\"elapsed_divisor\",\"total_labels\",\"results\"]},\"GoDjAPIError\":{\"kind\":\"object\",\"fields\":{\"code\":{\"kind\":\"string\"},\"errors\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"field\":{\"kind\":\"string\"},\"code\":{\"kind\":\"string\"},\"params\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"key\":{\"kind\":\"string\"},\"value\":{\"kind\":\"string\"}},\"required\":[\"key\",\"value\"]}}},\"required\":[\"field\",\"code\",\"params\"]}}},\"required\":[\"code\",\"errors\"]},\"TicketSummary\":{\"kind\":\"object\",\"fields\":{\"category\":{\"kind\":\"ref\",\"name\":\"CategorySummary\"},\"page\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"50001\"},\"page_size\":{\"kind\":\"int64\",\"minimum\":\"20\",\"maximum\":\"20\"},\"min_open\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"min_open_basis_points\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"10000\"},\"total_groups\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"results\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"priority\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"}},\"priority_label\":{\"kind\":\"string\"},\"raise_to_priority\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"},\"raise_to_label\":{\"kind\":\"string\"},\"would_change\":{\"kind\":\"boolean\"},\"total\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"open\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"closed\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"open_basis_points\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"10000\"},\"expected_cost_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}}},\"effort_average\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"double\",\"minimum\":\"-1.7976931348623157e+308\",\"maximum\":\"1.7976931348623157e+308\"}},\"elapsed_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}}},\"required\":[\"priority\",\"priority_label\",\"raise_to_priority\",\"raise_to_label\",\"would_change\",\"total\",\"open\",\"closed\",\"open_basis_points\",\"expected_cost_total\",\"effort_average\",\"elapsed_total\"]},\"minItems\":0,\"maxItems\":20}},\"required\":[\"category\",\"page\",\"page_size\",\"min_open\",\"min_open_basis_points\",\"total_groups\",\"results\"]}}}");

export function get(operation: "helpdesk:label-usage", query?: NonNullable<operations["helpdesk:label-usage"]["parameters"]["query"]>, options?: ReadOptions): Promise<ReadResponse<operations["helpdesk:label-usage"]["responses"]>>;
export function get(operation: "helpdesk:ticket-summary", query?: NonNullable<operations["helpdesk:ticket-summary"]["parameters"]["query"]>, options?: ReadOptions): Promise<ReadResponse<operations["helpdesk:ticket-summary"]["responses"]>>;
export async function get(operation: string, query: object = {}, options: ReadOptions = {}) {
  return requestRead(readRoutes, operation, query, options);
}
