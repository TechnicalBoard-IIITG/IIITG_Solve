import test from "node:test";
import assert from "node:assert/strict";
import { parseProblem } from "../app/problems/problem-import.ts";

const leetcode = "https://leetcode.com/problems/count-blue/";
const description = `123. Count Blue
Easy

Return the number of blue tiles.

Example 1:
Input: tiles = ["blue","red"]
Output: 1
Explanation: The first tile is blue.

Constraints:
1 <= tiles.length <= 100`;

test("LeetCode imports editable function metadata and only the public examples", () => {
  const p = parseProblem(leetcode, description);
  assert.equal(p.title, "Count Blue");
  assert.equal(p.interface, "function");
  assert.equal(p.difficulty, "easy");
  assert.match(p.statement, /number of blue tiles/);
  assert.match(p.constraints, /tiles\.length <= 100/);
  assert.ok(p.provenance.includes("leetcode.com/problems/count-blue"));
  assert.deepEqual(p.cases, [{ kind: "example", input: 'tiles = ["blue","red"]', expected: "1" }]);
});

test("Codeforces imports both URL formats, limits and multiline sample pairs", () => {
  const text = `A. Count Tiles
time limit per test
1.5 seconds
memory limit per test
256 megabytes
input
standard input
output
standard output

Count the tiles in a row.
Input
The first line contains n.
Output
Print the number of tiles.
Examples
Input
3
1 2 3
Output
3
Input
1
4
Output
1
Note
The first row has three tiles.`;
  for (const path of ["problemset/problem/123/A", "contest/123/problem/A"]) {
    const p = parseProblem("https://codeforces.com/" + path, text);
    assert.equal(p.title, "Count Tiles");
    assert.equal(p.interface, "stdin");
    assert.equal(p.limits.time_ms, 1500);
    assert.equal(p.limits.memory_mib, 256);
    assert.match(p.provenance, /codeforces\.com\/.*123.*\/A/);
    assert.match(p.statement, /Count the tiles/);
    assert.match(p.statement, /first line contains/);
    assert.match(p.statement, /Print the number/);
    assert.deepEqual(p.cases, [
      { kind: "example", input: "3\n1 2 3", expected: "3" },
      { kind: "example", input: "1\n4", expected: "1" },
    ]);
  }
});

test("import rejects unsupported sources, invalid problem paths and missing content", () => {
  for (const url of [
    "not a URL", "https://example.org/problems/count-blue/",
    "https://leetcode.com.example.org/problems/count-blue/",
    "https://example.org@leetcode.com/problems/count-blue/",
    "https://leetcode.com/problems/", "https://codeforces.com/contest/123",
    "https://codeforces.com/problemset/problem/no/A",
  ]) assert.throws(() => parseProblem(url, description), url);
  assert.throws(() => parseProblem(leetcode, "  \n "));
});
