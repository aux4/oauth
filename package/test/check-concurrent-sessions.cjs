const { test } = require("node:test");
const assert = require("node:assert/strict");
const { execFile, spawn } = require("node:child_process");
const { once } = require("node:events");
const path = require("node:path");
const { promisify } = require("node:util");

const run = promisify(execFile);
const pkg = path.resolve(__dirname, "..");

test("independent quota sessions survive a lost commit response and consume once", async t => {
  const server = spawn(process.execPath, [path.join(pkg, "test/mock-sync-server.js")], {
    env: { ...process.env, MOCK_SYNC_PORT: "0", MOCK_LOSE_COMMIT_ACK: "true" },
    stdio: ["ignore", "pipe", "inherit"],
  });
  t.after(() => server.kill());
  const [line] = await once(server.stdout, "data");
  const [, port] = /listening on (\d+)/.exec(line);
  const origin = "http://localhost:" + port;
  const env = {
    ...process.env,
    CLOUD_SYNC_URL: origin + "/mint",
    AUX4_CLOUD_API_URL: origin,
    CLOUD_SYNC_TOKEN: "TESTTOKEN",
    CLOUD_VM_STORAGE_QUOTA_ENABLED: "true",
  };
  async function session(action, id, code) {
    const args = [path.join(pkg, "lib/oauth-web.js"), "session-" + action, "--id", id];
    if (code) args.push("--code", code);
    const result = await run(process.execPath, args, { env, timeout: 10000 });
    return JSON.parse(result.stdout);
  }
  const ids = ["parallelfirst12345", "parallelsecond12345"];
  const parked = await Promise.all(ids.map(id => session("park", id, id)));
  assert.deepEqual(parked, [{ status: "parked" }, { status: "parked" }]);
  await assert.rejects(session("park", ids[0], "replacement"), /HTTP 409/);
  for (const id of ids) {
    assert.deepEqual(await session("poll", id), { status: "ready", code: id });
    assert.deepEqual(await session("poll", id), { status: "pending" });
  }
});
