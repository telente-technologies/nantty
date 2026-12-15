import assert from "node:assert/strict";
import { it } from "node:test";
import type { ConfirmationRequest } from "@nantty/web-kit";
import { confirmLiveExit, confirmStageExit } from "./liveExitConfirmation.util";

it("leaves only the stage after confirmation and stays when cancelled", async () => {
  let calls = 0;
  let prompt: ConfirmationRequest | undefined;
  const confirm = async (request: ConfirmationRequest) => { prompt = request; return false; };
  await confirmStageExit(confirm, () => { calls += 1; });
  assert.equal(calls, 0);
  assert.equal(prompt?.title, "Leave the stage?");
  assert.match(prompt?.description ?? "", /stay in the live as a viewer/);
  await confirmStageExit(async () => true, () => { calls += 1; });
  assert.equal(calls, 1);
});

it("warns a guest that leaving the live also leaves the stage", async () => {
  let calls = 0;
  let prompt: ConfirmationRequest | undefined;
  await confirmLiveExit(async (request) => { prompt = request; return true; }, false, true, () => { calls += 1; });
  assert.equal(calls, 1);
  assert.match(prompt?.description ?? "", /leave the stage and stop watching/);
  assert.match(prompt?.description ?? "", /live will continue/);
});

it("keeps viewer and host exits distinct from ending the broadcast", async () => {
  const prompts: ConfirmationRequest[] = [];
  let calls = 0;
  const cancel = async (request: ConfirmationRequest) => { prompts.push(request); return false; };
  await confirmLiveExit(cancel, false, false, () => { calls += 1; });
  await confirmLiveExit(cancel, true, true, () => { calls += 1; });
  assert.equal(calls, 0);
  assert.match(prompts[0]?.description ?? "", /stop watching/);
  assert.match(prompts[1]?.description ?? "", /broadcast will continue.*Studio/);
});
