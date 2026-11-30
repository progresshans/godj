import assert from "node:assert/strict";
import { mkdtemp, readFile, rm, symlink, writeFile } from "node:fs/promises";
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

test("failed generation preserves the previous module and an aliased input", async () => {
  const dir = await mkdtemp(join(tmpdir(), "godj-ts-source-"));
  try {
    const input = join(dir, "spec.json"), output = join(dir, "client.ts");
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
