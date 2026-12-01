import { execFileSync } from "node:child_process";
import { readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";

export const offline = ["--offline", "--ignore-scripts", "--no-audit", "--no-fund"];

export function command(name, args, cwd) {
  return execFileSync(name, args, { cwd, encoding: "utf8", timeout: 90_000, maxBuffer: 1 << 20 });
}

export async function installTarball(directory, projectName, tarball, lockFile, { development = false, dependencies } = {}) {
  const manifest = { name: projectName, private: true, type: "module", dependencies };
  await writeFile(join(directory, "package.json"), JSON.stringify(manifest));
  // npm ci caches the locked tarballs without fetching registry metadata.
  // Let npm read the packed manifest and resolve its dependencies using the
  // locked URLs and hashes without consulting registry metadata.
  const lock = JSON.parse(await readFile(lockFile, "utf8"));
  const runtime = Object.fromEntries(Object.entries(lock.packages).filter(([path, entry]) => path && !entry.dev));
  await writeFile(join(directory, "package-lock.json"), JSON.stringify({
    name: projectName, lockfileVersion: lock.lockfileVersion, requires: true,
    packages: { "": { name: projectName, dependencies }, ...runtime },
  }));
  command("npm", ["install", ...offline, ...(development ? ["--save-dev"] : []), tarball], directory);
  command("npm", ["ls", "--offline", "--all", "--json"], directory);
}
