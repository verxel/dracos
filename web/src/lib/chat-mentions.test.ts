import { describe, expect, it } from "vitest";

import { activeMention, mentionSearch, mentionToken, selectedMentions } from "./chat-mentions";

describe("chat mentions", () => {
  it("supports English triggers and ignores emails or line breaks", () => {
    expect(activeMention("user@example.com", 16)).toBeNull();
    expect(activeMention("Selected @[Finding#1 X]", 12)).toBeNull();
    expect(activeMention("View @Finding later", 9)).toEqual({ start: 5, end: 9, query: "Fin" });
    expect(activeMention("@Finding\nnext line", 14)).toBeNull();
  });

  it("searches English categories, aliases, IPs, and keywords", () => {
    expect(mentionSearch("").categories).toHaveLength(9);
    expect(mentionSearch("Fin").categories[0].kind).toBe("finding");
    expect(mentionSearch("Finding").kind).toBe("finding");
    expect(mentionSearch("Finding SQL injection").query).toBe("SQL injection");
    expect(mentionSearch("ip 192.0.2.1").kind).toBe("ip");
    expect(mentionSearch("Endpoint GET /api").query).toBe("GET /api");
    expect(mentionSearch("acme.com").kind).toBe("");
  });

  it("round-trips English tokens and preserves neighboring references", () => {
    const first = mentionToken({ kind: "finding", id: 12, label: "Title[1]\nDescription", description: "" });
    const second = mentionToken({ kind: "ip", id: 13, label: "192.0.2.1", description: "" });
    const value = `Analyze ${first} and ${second}`;
    const selected = selectedMentions(value);
    expect(selected).toHaveLength(2);
    expect(selected[0].label).toBe("Finding #12 · Title(1) Description");
    const next = value.slice(0, selected[0].start) + value.slice(selected[0].start + selected[0].token.length);
    expect(selectedMentions(next)[0].token).toBe(second);
  });

  it("reads legacy localized mention tokens as English", () => {
    const legacyToken = `@[\u6f0f\u6d1e#12 legacy finding]`;
    expect(selectedMentions(legacyToken)[0].label).toBe("Finding #12 · legacy finding");
  });
});
