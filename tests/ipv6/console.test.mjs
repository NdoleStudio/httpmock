import test from "node:test";
import assert from "node:assert/strict";
import {
  createSender,
  readProbeResponse,
  connectionRows,
} from "../../ipv6/send.mjs";

test("only shows the peer when DNS, attempt and connection match", () => {
  const peer = "2a01:4f8:c17:9e9c::1";
  assert.deepEqual(
    connectionRows({ resolvedIps: [peer], attemptedIps: [peer], peerIp: peer }),
    [["Connected to", peer]],
  );
});

test("labels the last attempt on failure and lists additional addresses once", () => {
  const ips = ["2001:db8::1", "2001:db8::2", "2001:db8::3"];
  assert.deepEqual(
    connectionRows({ resolvedIps: ips, attemptedIps: ips.slice(0, 2) }),
    [
      ["Last attempted", ips[1]],
      ["Tried", ips[0]],
      ["Resolved only", ips[2]],
    ],
  );
  assert.deepEqual(connectionRows({ resolvedIps: [ips[0]] }), [
    ["Resolved only", ips[0]],
  ]);
  assert.deepEqual(connectionRows({}), []);
});

test("explains an API 405 even without an HTTP reason phrase", async () => {
  const res = new Response("Method Not Allowed", { status: 405 });
  await assert.rejects(
    readProbeResponse(res),
    /Our API responded with "Method Not Allowed" \(405\).*on our end/,
  );
});

test("preserves field validation and distinguishes a target's 405", async () => {
  const errors = [{ field: "url", message: "Enter a URL." }];
  await assert.rejects(
    readProbeResponse(Response.json({ errors }, { status: 422 })),
    (error) => {
      assert.deepEqual(error.issues, errors);
      return true;
    },
  );
  const result = {
    outcome: "response",
    status: 405,
    body: "Method Not Allowed",
  };
  assert.deepEqual(await readProbeResponse(Response.json(result)), result);
});

test("clears stale results, prevents duplicate sends and unlocks on failure", async () => {
  const events = [];
  let release;
  const send = createSender({
    begin: () => events.push("clear and lock"),
    token: () =>
      new Promise((resolve) => {
        release = resolve;
      }),
    post: async () => {
      throw Error("offline");
    },
    failure: (error) => events.push(error.message),
    end: () => events.push("unlock"),
  });
  const attempt = send({});
  await send({});
  assert.deepEqual(events, ["clear and lock"]);
  release("fresh");
  await attempt;
  assert.deepEqual(events, ["clear and lock", "offline", "unlock"]);
});
