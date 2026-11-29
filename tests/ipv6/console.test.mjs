import test from "node:test";
import assert from "node:assert/strict";
import { createSender } from "../../ipv6/send.mjs";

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
