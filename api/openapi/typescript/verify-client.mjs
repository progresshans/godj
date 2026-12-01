// Build and install the example tarball as a separate application. The caller
// supplies the live fixture's OpenAPI document and serves the finished bundle.
import { createHash } from "node:crypto";
import { copyFile, lstat, mkdir, mkdtemp, readFile, rename, rm, writeFile } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { build } from "esbuild";
import { generate } from "./generate.mjs";
import { command, installTarball, offline } from "./packaging.mjs";

const repository = resolve(process.argv[2]);
const fixture = resolve(process.argv[3]);
const example = process.argv[4] ?? "helpdesk";
const identityDocument = process.argv[5];
if (identityDocument && example !== "article") throw new Error("The identity browser consumer belongs to Article");
const bundles = { helpdesk: "GoDjHelpdeskConsumer", article: "GoDjArticleConsumer" };
if (!Object.hasOwn(bundles, example)) throw new Error("Unknown browser client example");
const sdkExample = join(repository, "examples", example, "browser-client");
const browserTests = join(repository, "examples", example, "testdata/browser");
const tools = dirname(fileURLToPath(import.meta.url));
const spec = join(fixture, "openapi.json");
const operations = JSON.parse(await readFile(join(sdkExample, "operations.json"), "utf8"));
const pkg = "@godj-example/" + example + "-client";
const workspace = await mkdtemp(join(fixture, ".pack-"));
const hash = async path => createHash("sha256").update(await readFile(path)).digest("hex");

try {
  const sdk = join(workspace, "sdk");
  const external = join(workspace, "external");
  await mkdir(join(sdk, "src"), { recursive: true });
  await mkdir(external);
  for (const file of ["package.json", "package-lock.json", "tsconfig.json", "README.md"]) {
    await copyFile(join(sdkExample, file), join(sdk, file));
  }
  async function generateChecked(document, file, selection) {
    const generated = join(sdk, file);
    await generate(document, generated, selection);
    if (!(await readFile(generated)).equals(await readFile(join(sdkExample, file)))) {
      throw new Error(file + " differs from the live application's OpenAPI document");
    }
    return generated;
  }
  const generated = await generateChecked(spec, "src/client.ts", operations);
  const modules = ["client"];
  let identityClient;
  if (example === "article") {
    modules.push("identity");
    if (identityDocument) {
      const selection = JSON.parse(await readFile(join(sdkExample, "identity-operations.json"), "utf8"));
      const source = await generateChecked(identityDocument, "src/identity.ts", selection);
      identityClient = { operations: selection, source_sha256: await hash(source), schema_sha256: await hash(identityDocument),
        consumer_sha256: await hash(join(browserTests, "identity_consumer.ts")) };
    } else {
      await copyFile(join(sdkExample, "src/identity.ts"), join(sdk, "src/identity.ts"));
    }
  }
  command("npm", ["ci", ...offline], sdk);
  command("npm", ["run", "build"], sdk);
  const [packed] = JSON.parse(command("npm", ["pack", "--json", "--ignore-scripts", "--pack-destination", workspace], sdk));
  const files = packed.files.map(f => f.path).sort();
  const outputs = modules.flatMap(name => ["dist/" + name + ".js", "dist/" + name + ".d.ts"]);
  const expectedFiles = ["README.md", "package.json", ...outputs].sort();
  if (packed.name !== pkg || packed.version !== "0.0.0" || files.join(",") !== expectedFiles.join(",")) {
    throw new Error("Unexpected contents of the SDK package");
  }

  const tarball = join(workspace, packed.filename);
  await installTarball(external, "external-" + example + "-browser", tarball, join(sdk, "package-lock.json"));
  const installed = join(external, "node_modules", pkg);
  if (!(await lstat(installed)).isDirectory()) throw new Error("Expected an unpacked SDK");
  for (const file of outputs) {
    if (await hash(join(installed, file)) !== await hash(join(sdk, file))) throw new Error("Installed SDK differs from its build");
  }
  for (const file of ["typescript_consumer.ts", "typescript_types.ts", "typescript_wire.mjs"]) {
    await copyFile(join(browserTests, file), join(external, file));
  }
  let entryPoint = "typescript_consumer.ts";
  if (identityClient) {
    await copyFile(join(browserTests, "identity_consumer.ts"), join(external, "identity_consumer.ts"));
    entryPoint = "browser.ts";
    await writeFile(join(external, entryPoint), 'export * from "./typescript_consumer.js";\nexport { editGroup } from "./identity_consumer.js";\n');
  }
  command(process.execPath, [join(tools, "node_modules/typescript/bin/tsc"), "--noEmit", "--strict", "--exactOptionalPropertyTypes",
    "--noUncheckedIndexedAccess", "--module", "NodeNext", "--target", "ES2022", "--lib", "ES2022,DOM,DOM.Iterable",
    entryPoint, "typescript_types.ts"], external);
  const wireChecks = JSON.parse(command(process.execPath, ["typescript_wire.mjs"], external));
  const bundle = join(workspace, "consumer.js");
  const result = await build({ absWorkingDir: external, entryPoints: [entryPoint], outfile: bundle, bundle: true,
    metafile: true, platform: "browser", format: "iife", globalName: bundles[example], target: "es2022", logLevel: "silent" });
  if (!Object.hasOwn(result.metafile.inputs, "node_modules/" + pkg + "/dist/client.js")) throw new Error("Bundle did not use the installed SDK");
  if (identityClient && !Object.hasOwn(result.metafile.inputs, "node_modules/" + pkg + "/dist/identity.js")) {
    throw new Error("Bundle did not use the installed Identity SDK");
  }
  const receipt = { name: packed.name, version: packed.version, files, operations, wire_checks: wireChecks,
    operations_sha256: await hash(join(sdkExample, "operations.json")),
    schema_sha256: await hash(spec), source_sha256: await hash(generated), package_sha256: await hash(tarball),
    module_sha256: await hash(join(installed, "dist/client.js")), declarations_sha256: await hash(join(installed, "dist/client.d.ts")),
    consumer_sha256: await hash(join(external, "typescript_consumer.ts")), types_sha256: await hash(join(external, "typescript_types.ts")),
    wire_sha256: await hash(join(external, "typescript_wire.mjs")),
    bundle_sha256: await hash(bundle), identity_client: identityClient };
  if (example === "article") {
    receipt.identity_module_sha256 = await hash(join(installed, "dist/identity.js"));
    receipt.identity_declarations_sha256 = await hash(join(installed, "dist/identity.d.ts"));
  }
  if (identityClient) await rename(join(sdk, "src/identity.ts"), join(fixture, "identity.ts"));
  await rename(bundle, join(fixture, "consumer.js"));
  await rename(tarball, join(fixture, "client.tgz"));
  console.log(JSON.stringify(receipt));
} finally {
  await rm(workspace, { recursive: true, force: true });
}
