import { describe, expect, it } from "vitest";
import { isSlipDocument } from "#lib/slip-api";

const response = () => ({
  document: {
    type: "transfer", issuer: "bbl", amount_satang: "19900", occurred_at: "2026-10-26T12:30:00+07:00",
    counterparty: "คุณมีนา", reference: "ref-1",
    confidence: { amount: "high", counterparty: "high", occurred_at: "high" },
  },
  parties: {
    sender: { name: "คุณมีนา", bank_code: "bbl", account_suffix: "1234", confidence: "high", complete: true },
    recipient: null,
  },
  reference_trusted: false, review_reasons: [],
});

describe("slip helper response boundary", () => {
  it("accepts the frozen DTO with a nullable party", () => {
    expect(isSlipDocument(response())).toBe(true);
  });

  it("rejects invalid confidence, malformed party and trusted references", () => {
    const invalidConfidence = response();
    invalidConfidence.document.confidence.amount = "certain" as never;
    expect(isSlipDocument(invalidConfidence)).toBe(false);
    const malformedParty = response();
    malformedParty.parties.sender.complete = "yes" as never;
    expect(isSlipDocument(malformedParty)).toBe(false);
    const trustedReference = { ...response(), reference_trusted: true };
    expect(isSlipDocument(trustedReference)).toBe(false);
  });

  it("rejects nonstring reasons and invalid timestamps", () => {
    expect(isSlipDocument({ ...response(), review_reasons: [1] })).toBe(false);
    const invalidDate = response();
    invalidDate.document.occurred_at = "yesterday";
    expect(isSlipDocument(invalidDate)).toBe(false);
  });
});
