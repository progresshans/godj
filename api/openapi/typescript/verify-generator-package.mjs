// Install the actual CLI outside the checkout and regenerate both live SDKs.
import { createHash } from "node:crypto";
import { spawnSync } from "node:child_process";
import { copyFile, link, lstat, mkdir, mkdtemp, readFile, realpath, rename, rm, symlink, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { command, installTarball, offline } from "./packaging.mjs";

const [helpdesk, article, output, identity] = process.argv.slice(2);
if (!helpdesk || !article || !output) throw new Error("Expected the live Helpdesk and Article v2 OpenAPI files and an output directory");
const tool = dirname(fileURLToPath(import.meta.url));
const repository = resolve(tool, "../../..");
const destination = resolve(output);
const hash = async file => createHash("sha256").update(await readFile(file)).digest("hex");

async function checkSelectionCollision(cli, project, spec, selection) {
  const symbolic = join(project, "selection-symlink"), hard = join(project, "selection-hard-link");
  await symlink(selection, symbolic);
  await link(selection, hard);
  const digest = await hash(selection);
  const cases = { same: [selection, selection], symbolic_input: [symbolic, selection],
    symbolic_output: [selection, symbolic], hard_output: [selection, hard] };
  const exits = {};
  for (const [name, [input, output]] of Object.entries(cases)) {
    const before = await lstat(output, { bigint: true });
    const result = spawnSync(cli, [spec, output, "--operations", input], { cwd: project, encoding: "utf8", timeout: 90_000 });
    const after = await lstat(output, { bigint: true });
    if (result.error || result.signal || result.status !== 1 || !result.stderr.includes("Operation selection and generated output paths must differ") ||
        before.dev !== after.dev || before.ino !== after.ino || await hash(input) !== digest || await hash(output) !== digest) {
      throw new Error("The installed CLI did not preserve the operation selection: " + name);
    }
    exits[name] = result.status;
  }
  return { exits, selection_sha256: digest };
}

const scratch = await mkdtemp(join(tmpdir(), "godj-external-generator-"));
let stage;
try {
  const [packed] = JSON.parse(command("npm", ["pack", "--json", "--offline", "--ignore-scripts", "--pack-destination", scratch], tool));
  const tarball = join(scratch, packed.filename), project = join(scratch, "app");
  const manifest = JSON.parse(await readFile(join(tool, "package.json"), "utf8"));
  if (packed.name !== manifest.name || packed.version !== manifest.version) throw new Error("Unexpected generator tarball");
  await mkdir(project);
  const dependencies = { "jsonc-parser": manifest.dependencies["jsonc-parser"] };
  await installTarball(project, "external-generator-consumer", tarball, join(tool, "package-lock.json"),
    { development: true, dependencies });
  const installed = join(project, "node_modules", packed.name);
  const cli = join(project, "node_modules", ".bin", "godj-openapi-typescript");
  if (await realpath(cli) !== await realpath(join(installed, "generate.mjs"))) throw new Error("The npm executable did not resolve to the installed CLI");
  const files = packed.files.map(file => file.path).sort();
  for (const file of ["generate.mjs", "read-contract.mjs", "runtime.ts", "README.md"]) {
    if (!files.includes(file) || await hash(join(installed, file)) !== await hash(join(tool, file))) {
      throw new Error("The installed generator differs from " + file);
    }
  }
  const receipt = {
    source_checkout: command("git", ["rev-parse", "HEAD"], repository).trim(),
    source_tree: command("git", ["rev-parse", "HEAD^{tree}"], repository).trim(),
    name: packed.name, version: packed.version, files, package_sha256: await hash(tarball),
    lock_sha256: await hash(join(tool, "package-lock.json")), clients: {},
  };
  for (const [example, live] of Object.entries({ helpdesk, article })) {
    const sdk = join(repository, "examples", example, "browser-client");
    const spec = join(project, example + ".json"), selection = join(project, example + "-operations.json");
    await copyFile(live, spec);
    await copyFile(join(sdk, "operations.json"), selection);
    const target = join(project, "src", example, "client.ts");
    const operations = JSON.parse(await readFile(selection, "utf8"));
    const selectionArgs = example === "helpdesk" ? operations : ["--operations", selection];
    command(cli, [spec, target, ...selectionArgs], project);
    const generated = await hash(target);
    if (generated !== await hash(join(sdk, "src", "client.ts"))) throw new Error(example + " SDK differs from the installed CLI output");
    const invalid = spawnSync(cli, [spec, target, "missing-operation"], { cwd: project, encoding: "utf8", timeout: 90_000 });
    if (invalid.error || invalid.signal || invalid.status !== 1 || !invalid.stderr.includes("missing-operation") || await hash(target) !== generated) {
      throw new Error("Failed generation did not preserve " + example);
    }
    if (example === "article") {
      const collision = await checkSelectionCollision(cli, project, spec, selection);
      if (collision.selection_sha256 !== await hash(join(sdk, "operations.json")) || await hash(target) !== generated) {
        throw new Error("The operation selection or the previously generated Article module changed");
      }
      receipt.selection_collision = { ...collision, generated_sha256: generated };
    }
    receipt.clients[example] = { schema_sha256: await hash(spec), operations_sha256: await hash(selection), operations: operations.length,
      source_sha256: generated, invalid_selection_exit: invalid.status };
  }
  const sources = ["src/helpdesk/client.ts", "src/article/client.ts"];
  if (identity) {
    const target = join(project, "src/identity/client.ts");
    const selection = join(repository, "examples/article/testdata/browser/identity_operations.json");
    command(cli, [resolve(identity), target, "--operations", selection], project);
    const source = await hash(target);
    if (source !== await hash(join(dirname(identity), "identity.ts"))) throw new Error("Installed CLI differs from the identity client used in Chromium");
    receipt.identity_client = { source_sha256: source, schema_sha256: await hash(identity), operations: JSON.parse(await readFile(selection, "utf8")) };
    sources.push("src/identity/client.ts");
  }
  command(join(project, "node_modules", ".bin", "tsc"), ["--strict", "--verbatimModuleSyntax", "--target", "ES2022", "--module", "NodeNext",
    "--lib", "ES2022,DOM,DOM.Iterable", "--outDir", "dist", ...sources], project);
  command("npm", ["prune", ...offline, "--omit=dev"], project);
  const stillInstalled = await lstat(installed).catch(error => {
    if (error.code !== "ENOENT") throw error;
    return null;
  });
  if (stillInstalled) throw new Error("The CLI is still installed in the deployed project");
  const deployed = JSON.parse(command("npm", ["ls", "--offline", "--omit=dev", "--all", "--json"], project));
  if (Object.keys(deployed.dependencies).join() !== "jsonc-parser" || deployed.dependencies["jsonc-parser"].version !== dependencies["jsonc-parser"]) {
    throw new Error("The deployed project did not retain its declared JSON runtime");
  }
  receipt.loaded_clients = JSON.parse(command(process.execPath, ["--input-type=module", "-e", `
    const loaded = [];
    for (const name of process.argv.slice(1)) {
      if (typeof (await import("./dist/" + name + "/client.js")).request !== "function") throw new Error("Missing deployed client: " + name);
      loaded.push(name);
    }
    console.log(JSON.stringify(loaded));`, "helpdesk", "article", ...(identity ? ["identity"] : [])], project));
  receipt.production_dependencies = dependencies;
  stage = await mkdtemp(join(dirname(destination), ".generator-evidence-"));
  await copyFile(tarball, join(stage, "generator.tgz"));
  await writeFile(join(stage, "receipt.json"), JSON.stringify(receipt, null, 2) + "\n");
  await rename(stage, destination);
  stage = undefined;
  console.log(JSON.stringify(receipt));
} finally {
  await rm(scratch, { recursive: true, force: true });
  if (stage) await rm(stage, { recursive: true, force: true });
}
