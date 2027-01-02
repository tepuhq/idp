import assert from "node:assert/strict";
import { createServer, type IncomingMessage, type ServerResponse } from "node:http";
import type { AddressInfo } from "node:net";
import { afterEach, beforeEach, describe, it, mock } from "node:test";

import { createSite, deleteSite, getSite, resumeSite } from "./tepu.ts";
import type { Result, TepuError } from "./tepu-types.ts";

const ready = {
  name: "demo",
  status: "ready",
  url: "http://tepu-site-demo.s3-website-us-east-1.localhost:4566/",
  steps: [
    { name: "bucket", done: true },
    { name: "index", done: true },
    { name: "website", done: true },
  ],
};
const incomplete = {
  name: "demo",
  status: "incomplete",
  steps: [
    { name: "bucket", done: true },
    { name: "index", done: true },
    { name: "website", done: false },
  ],
};

// Each answer of the fake server handles one request, in order.
type Answer = (res: ServerResponse, req: IncomingMessage) => void;
type Received = { method?: string; url?: string; type?: string; body: string };

let answers: Answer[];
let received: Received[];
let server: ReturnType<typeof createServer>;

const json =
  (status: number, body: unknown): Answer =>
  (res) => {
    res.writeHead(status, { "Content-Type": "application/json" });
    res.end(JSON.stringify(body));
  };
const failure = (status: number, code: string, step?: string) =>
  json(status, { error: { code, message: `Message of ${code}`, step } });
const text =
  (status: number, body: string): Answer =>
  (res) => {
    res.writeHead(status, { "Content-Type": "text/plain" });
    res.end(body);
  };
const loseConnection: Answer = (_res, req) => req.socket.destroy();
const loseConnectionInBody: Answer = (res, req) => {
  res.writeHead(200, { "Content-Type": "application/json", "Content-Length": "500" });
  res.write('{"name":', () => req.socket.destroy());
};
const neverAnswer: Answer = () => {};
const after =
  (ms: number, answer: Answer): Answer =>
  (res, req) =>
    void setTimeout(() => answer(res, req), ms);

const notFound = failure(404, "not_found");

beforeEach(async () => {
  answers = [];
  received = [];
  mock.method(console, "error", () => {});
  server = createServer(async (req, res) => {
    let body = "";
    for await (const chunk of req) body += chunk;
    received.push({
      method: req.method,
      url: req.url,
      type: req.headers["content-type"],
      body,
    });
    const answer = answers.shift() ?? text(599, "the test did not expect this request");
    answer(res, req);
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  const { port } = server.address() as AddressInfo;
  process.env.TEPU_API_URL = `http://127.0.0.1:${port}`;
});

afterEach(async () => {
  mock.restoreAll();
  await stopServer();
});

async function stopServer() {
  if (!server.listening) return;
  const closed = new Promise((resolve) => server.close(resolve));
  server.closeAllConnections();
  await closed;
}

function methods() {
  return received.map((request) => request.method);
}

function assertError(result: Result<unknown>, error: TepuError) {
  assert.deepEqual(result, { ok: false, error });
}

const limit = { timeoutMs: 150 };

describe("getSite", () => {
  it("returns a ready site", async () => {
    answers = [json(200, ready)];
    assert.deepEqual(await getSite("demo"), { ok: true, value: ready });
    assert.deepEqual(methods(), ["GET"]);
    assert.equal(received[0].url, "/sites/demo");
  });

  it("returns an incomplete site", async () => {
    answers = [json(200, incomplete)];
    assert.deepEqual(await getSite("demo"), { ok: true, value: incomplete });
  });

  it("encodes the name", async () => {
    answers = [failure(400, "invalid_request")];
    await getSite("a/b ?#%á");
    assert.equal(received[0].url, "/sites/a%2Fb%20%3F%23%25%C3%A1");
  });

  const cases: [string, Answer, TepuError][] = [
    ["invalid_request", failure(400, "invalid_request"), { kind: "invalid", message: "Message of invalid_request" }],
    ["not_found", notFound, { kind: "not-found" }],
    ["not_managed", failure(409, "not_managed"), { kind: "not-managed" }],
    ["a failed inspect", failure(502, "step_failed", "inspect"), { kind: "state-unknown" }],
    ["a lost connection", loseConnection, { kind: "state-unknown" }],
    ["a connection lost in the body", loseConnectionInBody, { kind: "state-unknown" }],
    ["the time limit", neverAnswer, { kind: "state-unknown" }],
    ["internal_error", failure(500, "internal_error"), { kind: "unexpected" }],
    ["an unknown code", failure(418, "new_code"), { kind: "unexpected" }],
    ["a 404 in plain text", text(404, "404 page not found"), { kind: "unexpected" }],
    ["a 200 that is not a site", json(200, { hello: "world" }), { kind: "unexpected" }],
    ["a step_failed without the step", failure(502, "step_failed"), { kind: "unexpected" }],
  ];
  for (const [name, answer, error] of cases) {
    it(`converts ${name} to ${error.kind}`, async () => {
      answers = [answer];
      assertError(await getSite("demo", limit), error);
    });
  }

  it("is unavailable when the connection is refused", async () => {
    await stopServer();
    assertError(await getSite("demo"), { kind: "unavailable" });
  });

  it("is unavailable without TEPU_API_URL", async () => {
    delete process.env.TEPU_API_URL;
    assertError(await getSite("demo"), { kind: "unavailable" });
  });

  it("logs the original error with the operation and the name", async () => {
    answers = [loseConnection];
    const log = mock.method(console, "error", () => {});
    await getSite("demo");
    assert.equal(log.mock.callCount(), 1);
    const [message, cause] = log.mock.calls[0].arguments as unknown[];
    assert.match(String(message), /getSite.*demo/);
    assert.ok(cause instanceof Error);
  });
});

// Failures that resumeSite, deleteSite and the POST of createSite share.
const changeCases: [string, Answer, TepuError][] = [
  ["not_managed", failure(409, "not_managed"), { kind: "not-managed" }],
  ["a failed step", failure(502, "step_failed", "bucket"), { kind: "step-failed", step: "bucket" }],
  ["a failed inspect", failure(502, "step_failed", "inspect"), { kind: "result-unknown" }],
  ["a lost connection", loseConnection, { kind: "result-unknown" }],
  ["the time limit", neverAnswer, { kind: "result-unknown" }],
  ["internal_error", failure(500, "internal_error"), { kind: "unexpected" }],
  ["a 404 in plain text", text(404, "404 page not found"), { kind: "unexpected" }],
];
const createCases: [string, Answer, TepuError][] = [
  ["invalid_request", failure(400, "invalid_request"), { kind: "invalid", message: "Message of invalid_request" }],
  ["already_exists", failure(409, "already_exists"), { kind: "already-ready" }],
];

describe("resumeSite", () => {
  it("sends one POST with the name and the title", async () => {
    answers = [json(201, ready)];
    assert.deepEqual(await resumeSite("demo", "Hello"), { ok: true, value: ready });
    assert.deepEqual(methods(), ["POST"]);
    assert.equal(received[0].url, "/sites");
    assert.equal(received[0].type, "application/json");
    assert.deepEqual(JSON.parse(received[0].body), { name: "demo", title: "Hello" });
  });

  for (const [name, answer, error] of [...createCases, ...changeCases]) {
    it(`converts ${name} to ${error.kind}`, async () => {
      answers = [answer];
      assertError(await resumeSite("demo", "Hello", limit), error);
    });
  }

  it("is unavailable when the connection is refused", async () => {
    await stopServer();
    assertError(await resumeSite("demo", "Hello"), { kind: "unavailable" });
  });
});

describe("deleteSite", () => {
  it("sends one DELETE and returns nothing", async () => {
    answers = [(res) => res.writeHead(204).end()];
    assert.deepEqual(await deleteSite("a b"), { ok: true, value: undefined });
    assert.deepEqual(methods(), ["DELETE"]);
    assert.equal(received[0].url, "/sites/a%20b");
  });

  const deleteCases: [string, Answer, TepuError][] = [
    ["invalid_request", failure(400, "invalid_request"), { kind: "invalid", message: "Message of invalid_request" }],
    ["not_found", notFound, { kind: "not-found" }],
    ["a 200 in plain text", text(200, "ok"), { kind: "unexpected" }],
  ];
  for (const [name, answer, error] of [...deleteCases, ...changeCases]) {
    it(`converts ${name} to ${error.kind}`, async () => {
      answers = [answer];
      assertError(await deleteSite("demo", limit), error);
    });
  }

  it("is unavailable when the connection is refused", async () => {
    await stopServer();
    assertError(await deleteSite("demo"), { kind: "unavailable" });
  });
});

describe("createSite", () => {
  it("sends the POST only after not_found", async () => {
    answers = [notFound, json(201, ready)];
    assert.deepEqual(await createSite("demo", "Hello"), { ok: true, value: ready });
    assert.deepEqual(methods(), ["GET", "POST"]);
    assert.deepEqual(JSON.parse(received[1].body), { name: "demo", title: "Hello" });
  });

  const withoutPost: [string, Answer, TepuError][] = [
    ["a ready site", json(200, ready), { kind: "already-ready" }],
    ["an incomplete site", json(200, incomplete), { kind: "already-incomplete" }],
    ["a site that is not managed", failure(409, "not_managed"), { kind: "not-managed" }],
    ["a failed inspect", failure(502, "step_failed", "inspect"), { kind: "state-unknown" }],
    ["a connection lost in the read", loseConnection, { kind: "state-unknown" }],
    ["the time limit in the read", neverAnswer, { kind: "state-unknown" }],
    ["a 404 in plain text", text(404, "404 page not found"), { kind: "unexpected" }],
    ["an invalid name", failure(400, "invalid_request"), { kind: "invalid", message: "Message of invalid_request" }],
  ];
  for (const [name, answer, error] of withoutPost) {
    it(`sends no POST for ${name}`, async () => {
      answers = [answer];
      assertError(await createSite("demo", "Hello", limit), error);
      assert.deepEqual(methods(), ["GET"]);
    });
  }

  for (const name of ["", ".", ".."]) {
    it(`sends only the POST for the name "${name}"`, async () => {
      answers = [failure(400, "invalid_request")];
      assertError(await createSite(name, "Hello"), {
        kind: "invalid",
        message: "Message of invalid_request",
      });
      assert.deepEqual(methods(), ["POST"]);
      assert.deepEqual(JSON.parse(received[0].body), { name, title: "Hello" });
    });
  }

  for (const [name, answer, error] of [...createCases, ...changeCases]) {
    it(`converts ${name} of the POST to ${error.kind}`, async () => {
      answers = [notFound, answer];
      assertError(await createSite("demo", "Hello", limit), error);
      assert.deepEqual(methods(), ["GET", "POST"]);
    });
  }

  it("is unavailable when the connection is refused", async () => {
    await stopServer();
    assertError(await createSite("demo", "Hello"), { kind: "unavailable" });
  });

  it("uses one time limit for both requests", async () => {
    // Each answer fits in the limit alone, but not the two together.
    answers = [after(600, notFound), after(600, json(201, ready))];
    assertError(await createSite("demo", "Hello", { timeoutMs: 1000 }), {
      kind: "result-unknown",
    });
    assert.deepEqual(methods(), ["GET", "POST"]);
  });
});
