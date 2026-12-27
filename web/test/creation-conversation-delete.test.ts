import { expect, test } from "bun:test";
import { resolve } from "node:path";

test("会话删除与完全清理服务回归", () => {
    const result = Bun.spawnSync([process.execPath, "test", "./test/fixtures/creation-conversation-delete.harness.tsx"], {
        cwd: resolve(import.meta.dir, ".."),
        timeout: 20000,
    });
    const output = new TextDecoder().decode(result.stdout) + new TextDecoder().decode(result.stderr);
    expect(result.exitCode, output).toBe(0);
    expect(output).toContain("0 fail");
}, 25000);
