import { request } from "@godj-example/article-client/identity";

export async function editGroup() {
  const list = await request("godj_conformance:groups-list");
  if (list.status !== 200) throw new Error("Cannot read groups");
  const group = list.body.items.find(row => row.fields.name === "Browser revision draft");
  if (!group) throw new Error("Missing revision fixture");
  const path = { id: String(group.id) };
  const current = await request("godj_conformance:groups-detail", { path });
  const snapshot = await request("godj_conformance:groups-detail", { path });
  if (current.status !== 200 || snapshot.status !== 200) throw new Error("Cannot read the group revision");
  const revision = current.integerHeaders.Revision, stale = snapshot.integerHeaders.Revision;
  if (revision !== 9007199254740993n || current.body.revision !== revision || stale !== revision) throw new Error("Rounded revision");
  const csrfToken = current.headers.get("X-Godj-Csrftoken");
  if (!csrfToken) throw new Error("Missing authenticated CSRF response");
  const rename = (value: bigint, name: string) => request("godj_conformance:groups-Patch", {
    path, headers: { "If-Revision": value }, csrfToken, body: { fields: { name } },
  });
  const saved = await rename(revision, "Browser revision saved");
  if (saved.status !== 200 || saved.body.id !== group.id || saved.integerHeaders.Revision !== revision + 1n ||
      saved.body.revision !== saved.integerHeaders.Revision) throw new Error("Missing confirmed revision");
  const rejected = await rename(stale, "Stale browser draft");
  if (rejected.status !== 412 || rejected.body.code !== "revision_conflict" || rejected.headers.has("Revision")) {
    throw new Error("The stale editor was not refused");
  }
  const again = await request("godj_conformance:groups-detail", { path });
  if (again.status !== 200 || again.body.fields.name !== "Browser revision saved" || again.integerHeaders.Revision !== saved.body.revision) {
    throw new Error("The stale edit changed the stored group");
  }
  return { id: String(group.id), original: String(revision), saved: String(saved.integerHeaders.Revision),
    name: again.body.fields.name, conflict: rejected.body.code };
}
