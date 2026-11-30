import { homedir } from "node:os";
import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";

export default function (pi: ExtensionAPI) {
  pi.on("project_trust", async (event) => {
    if (event.cwd === homedir()) return { trusted: "no" };
    return { trusted: "undecided" };
  });
}
