// Setup: npm install --no-save --no-package-lock @actions/expressions@0.3.62 yaml@2
// Offline: node --test tests/comment-approve.test.mjs (requires jq)
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import test from "node:test";
import { data, Evaluator, Lexer, Parser } from "@actions/expressions";
import { parse } from "yaml";

const workflow = parse(
	readFileSync(".github/workflows/00-comment-approve.yaml", "utf8"),
);
const { approve, "approve-docs-and-config": docs } = workflow.jobs;
const tokens = new Lexer(approve.if).lex().tokens;
const gate = new Parser(tokens, ["github"], []).parse();

test("preserves triggers, jobs and permissions", () => {
	assert.deepEqual(workflow.on, {
		issue_comment: { types: ["created"] },
		pull_request: {
			types: ["opened", "synchronize", "reopened", "ready_for_review"],
		},
	});
	assert.deepEqual(Object.keys(workflow.jobs), [
		"approve",
		"approve-docs-and-config",
	]);
	assert.deepEqual(workflow.permissions, { contents: "read" });
	assert.equal(approve.permissions, undefined);
	assert.deepEqual(docs.permissions, {
		contents: "read",
		"pull-requests": "read",
	});
	assert.equal(approve.steps[0]["continue-on-error"], undefined);
	assert.equal(approve.steps[0].if, undefined);
	assert.equal(approve.steps[1].id, "approver-token");
});

const owner = 96107941;
const event = {
	action: "created",
	repository: { owner: { id: owner } },
	issue: { state: "open", pull_request: {} },
	comment: {
		user: { login: "renamed", type: "User", id: owner },
		body: "approve",
	},
};

function allowed(payload, event_name = "issue_comment") {
	const context = JSON.parse(
		JSON.stringify({ github: { event_name, event: payload } }),
		data.reviver,
	);
	return new Evaluator(gate, context).evaluate().coerceString() === "true";
}

test("only the pinned user on an open PR can start approval", () => {
	assert.ok(allowed(event));
	assert.ok(!allowed(event, "pull_request"));
	assert.ok(!allowed({ ...event, action: "edited" }));
	assert.ok(!allowed({ ...event, issue: { state: "open" } }));
	assert.ok(!allowed({ ...event, issue: { ...event.issue, state: "closed" } }));
	assert.ok(!allowed({ ...event, repository: { owner: { id: 123 } } }));
	for (const id of [123, undefined, null, 0, String(owner)]) {
		const user = { login: "y-writings", type: "User", id };
		assert.ok(
			!allowed({ ...event, comment: { ...event.comment, user } }),
			String(id),
		);
	}
	const bot = { ...event.comment.user, type: "Bot" };
	assert.ok(!allowed({ ...event, comment: { ...event.comment, user: bot } }));
	for (const body of ["/approve", "/codex-review", "approve now"]) {
		assert.ok(!allowed({ ...event, comment: { ...event.comment, body } }));
	}
});

test("the first step rejects case variants and malformed PRs before token creation", () => {
	function check(payload) {
		execFileSync("bash", ["-e", "-c", approve.steps[0].run], {
			input: JSON.stringify(payload),
			env: { PATH: process.env.PATH, GITHUB_EVENT_PATH: "-" },
		});
	}
	check(event);
	assert.throws(
		() => check({ ...event, comment: { ...event.comment, body: "APPROVE" } }),
		{ status: 1 },
	);
	assert.throws(
		() => check({ ...event, issue: { ...event.issue, pull_request: true } }),
		{ status: 1 },
	);
});
