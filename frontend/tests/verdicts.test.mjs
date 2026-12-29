import test from "node:test";
import assert from "node:assert/strict";
import { verdictClass, verdictLabel } from "../app/verdicts.ts";

test("stored verdict codes keep their meaning in the interface", () => {
  assert.deepEqual(["AC", "queued", "WA"].map(verdictClass), ["verdict-good", "verdict-accent", "verdict-bad"]);
  assert.deepEqual(["AC", "TLE", "new-state"].map(verdictLabel), ["Accepted", "Time limit exceeded", "new-state"]);
});
