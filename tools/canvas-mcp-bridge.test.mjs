import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import http from "node:http";
import readline from "node:readline";
import test from "node:test";

test("stdio MCP bridge forwards authenticated Canvas actions", async (context) => {
  let authorization = "";
  const server = http.createServer((request, response) => {
    authorization = request.headers.authorization || "";
    let body = "";
    request.setEncoding("utf8");
    request.on("data", (chunk) => {
      body += chunk;
    });
    request.on("end", () => {
      const payload = JSON.parse(body);
      assert.equal(payload.action, "canvas_list");
      response.writeHead(200, { "Content-Type": "application/json" });
      response.end(JSON.stringify({ code: 0, data: [{ id: "canvas-1", title: "Test Canvas" }] }));
    });
  });
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  context.after(() => new Promise((resolve) => server.close(resolve)));

  const address = server.address();
  assert.ok(address && typeof address === "object");
  const child = spawn(process.execPath, [
    "tools/canvas-mcp-bridge.mjs",
    "--url",
    `http://127.0.0.1:${address.port}`,
    "--token",
    "token-id.secret",
  ], { cwd: process.cwd(), stdio: ["pipe", "pipe", "pipe"] });
  context.after(() => {
    if (!child.killed) child.kill();
  });

  const responses = new Map();
  const readers = new Map();
  const lines = readline.createInterface({ input: child.stdout, crlfDelay: Infinity });
  lines.on("line", (line) => {
    const message = JSON.parse(line);
    const resolver = readers.get(message.id);
    if (!resolver) return;
    readers.delete(message.id);
    responses.set(message.id, message);
    resolver(message);
  });

  const request = (id, method, params) =>
    new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        readers.delete(id);
        reject(new Error(`MCP request timed out: ${method}`));
      }, 5_000);
      readers.set(id, (message) => {
        clearTimeout(timer);
        resolve(message);
      });
      child.stdin.write(`${JSON.stringify({ jsonrpc: "2.0", id, method, params })}\n`);
    });

  const initialized = await request(1, "initialize", {
    protocolVersion: "2024-11-05",
    capabilities: {},
    clientInfo: { name: "test", version: "1.0.0" },
  });
  assert.equal(initialized.result.serverInfo.name, "canvas-external-agent");

  const listed = await request(2, "tools/list", {});
  assert.ok(listed.result.tools.some((tool) => tool.name === "canvas_generate_image"));

  const called = await request(3, "tools/call", { name: "canvas_list", arguments: {} });
  assert.equal(called.result.isError, false);
  assert.equal(JSON.parse(called.result.content[0].text)[0].id, "canvas-1");
  assert.equal(authorization, "Bearer token-id.secret");

  const shutdown = await request(4, "shutdown", {});
  assert.deepEqual(shutdown.result, {});
  child.stdin.end();
});
