// RSI-58: on Mac/Linux orcaBin finds the CLI on PATH, then in ~/.local/bin, else keeps the bare name.
// The platform is injected, so the Unix branch also runs on a Windows host.
import assert from "node:assert/strict";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import { orcaBin } from "./orca.js";

const root = await mkdtemp(join(tmpdir(), "knowslink-orcabin-"));
try {
  const home = join(root, "home");
  const local = join(home, ".local", "bin");
  const onPath = join(root, "path-bin");
  const empty = join(root, "empty");
  for (const d of [local, onPath, empty]) await mkdir(d, { recursive: true });
  for (const name of ["orca-ide", "orca"]) {
    await writeFile(join(local, name), "");
    await writeFile(join(onPath, name), "");
  }
  for (const [platform, name] of [
    ["linux", "orca-ide"],
    ["darwin", "orca"],
  ] as const) {
    // (1) PATH wins over ~/.local/bin.
    const path = [empty, onPath].join(delimiter);
    assert.equal(
      orcaBin({ PATH: path, HOME: home }, platform),
      join(onPath, name),
    );
    // (2) Not on PATH: the ~/.local/bin absolute path.
    assert.equal(
      orcaBin({ PATH: empty, HOME: home }, platform),
      join(local, name),
    );
    // (3) Neither: the bare name, so the not-found error stays the same.
    assert.equal(orcaBin({ PATH: empty, HOME: empty }, platform), name);
    assert.equal(orcaBin({}, platform), name);
    // (4) The override is returned as given.
    assert.equal(
      orcaBin(
        { PATH: path, HOME: home, KNOWSLINK_ORCA_BIN: "/x/orca" },
        platform,
      ),
      "/x/orca",
    );
  }
  console.log("orca-bin tests passed");
} finally {
  await rm(root, { recursive: true, force: true });
}
