import { dayKey, parseBaht, type BankCode, type DemoAccount, type Direction, type RecipientRule } from "#lib/model";

export type Confidence = "high" | "low" | "missing";
export type SlipParty = {
  name: string;
  bank_code?: string;
  account_suffix?: string;
  confidence: Confidence;
  complete: boolean;
};
export type SlipDocument = {
  document: {
    type: string;
    issuer: string;
    amount_satang: string;
    occurred_at: string | null;
    counterparty: string;
    reference: string;
    confidence: { amount: Confidence; counterparty: Confidence; occurred_at: Confidence };
  };
  parties: { sender: SlipParty | null; recipient: SlipParty | null };
  reference_trusted: false;
  review_reasons: string[];
};
export type SlipDefaults = { incomeCategory: string; expenseCategory: string };
export type SlipResolution = {
  status: "auto" | "review";
  direction: Direction;
  accountId: string;
  toAccountId?: string;
  category: string;
  merchant: string;
  amountSatang: bigint | null;
  date: string;
  reasons: string[];
};

export function normalizeOwnerName(value: string): string {
  return value.normalize("NFKC").trim().replace(/\s+/gu, " ").toLocaleLowerCase();
}

export function normalizeSuffix(value: string): string {
  return value.replace(/\D/gu, "");
}

export function slipDateKey(value: string | null): string {
  if (!value) return "";
  const parsed = new Date(value);
  if (!Number.isFinite(parsed.getTime())) return "";
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Bangkok", year: "numeric", month: "2-digit", day: "2-digit",
  }).formatToParts(parsed);
  const part = (type: string) => parts.find((entry) => entry.type === type)?.value ?? "";
  const key = `${part("year")}-${part("month")}-${part("day")}`;
  const check = new Date(`${key}T12:00:00`);
  return Number.isNaN(check.getTime()) || dayKey(check) !== key ? "" : key;
}

export function slipAmountSatang(value: string): bigint | null {
  if (!/^\d+$/u.test(value)) return null;
  try {
    const amount = BigInt(value);
    return amount > 0n && amount <= 9007199254740991n ? amount : null;
  } catch {
    return null;
  }
}

type Ownership = { kind: "external" } | { kind: "own"; accountId: string } | { kind: "unresolved" };

function ownership(party: SlipParty | null, accounts: DemoAccount[]): Ownership {
  if (!party || !normalizeOwnerName(party.name)) return { kind: "unresolved" };
  const name = normalizeOwnerName(party.name);
  const matched = accounts.filter((account) => account.kind === "bank" && (account.identity?.aliases ?? []).some((alias) => normalizeOwnerName(alias) === name));
  if (!matched.length) return party.complete && party.confidence === "high" ? { kind: "external" } : { kind: "unresolved" };

  const bankCode = party.bank_code?.toLowerCase() ?? "";
  const suffix = normalizeSuffix(party.account_suffix ?? "");
  const exact = matched.filter((account) => {
    const identity = account.identity;
    if (!identity) return false;
    if (identity.bankCode && (!bankCode || identity.bankCode !== bankCode)) return false;
    if (identity.accountSuffix && (!suffix || identity.accountSuffix !== suffix)) return false;
    return true;
  });
  if (exact.length !== 1) return { kind: "unresolved" };
  if (matched.length > 1) {
    const identity = exact[0].identity;
    const positiveEvidence = !!identity && ((!!identity.bankCode && !!bankCode && identity.bankCode === bankCode)
      || (!!identity.accountSuffix && !!suffix && identity.accountSuffix === suffix));
    if (!positiveEvidence) return { kind: "unresolved" };
  }
  return { kind: "own", accountId: exact[0].id };
}

function validCategory(value: string, direction: "income" | "expense"): boolean {
  return direction === "income"
    ? ["เงินเดือน", "งานเสริม", "ของขวัญ"].includes(value)
    : ["อาหาร", "เดินทาง", "บ้าน", "สุขภาพ", "ความสุข"].includes(value);
}

export function classifySlip(
  doc: SlipDocument,
  accounts: DemoAccount[],
  defaults: SlipDefaults,
  availableBalance: (accountId: string) => bigint = (accountId) => accounts.find((account) => account.id === accountId)?.openingSatang ?? 0n,
  recipientRules: RecipientRule[] = [],
): SlipResolution {
  const { document } = doc;
  const sender = doc.parties.sender;
  const recipient = doc.parties.recipient;
  const reasons = [...doc.review_reasons];
  const amountSatang = slipAmountSatang(document.amount_satang);
  const date = slipDateKey(document.occurred_at);
  const senderOwnership = ownership(sender, accounts);
  const recipientOwnership = ownership(recipient, accounts);
  let direction: Direction = document.type === "transfer" ? "transfer" : "expense";
  let accountId = "";
  let toAccountId: string | undefined;
  let merchant = document.counterparty.trim();

  if (document.type === "transfer" && sender && recipient) {
    if (senderOwnership.kind === "own" && recipientOwnership.kind === "own" && senderOwnership.accountId !== recipientOwnership.accountId) {
      direction = "transfer";
      accountId = senderOwnership.accountId;
      toAccountId = recipientOwnership.accountId;
      merchant = "ย้ายเงินระหว่างบัญชี";
    } else if (senderOwnership.kind === "own" && recipientOwnership.kind === "external") {
      direction = "expense";
      accountId = senderOwnership.accountId;
      merchant = recipient.name.trim();
    } else if (recipientOwnership.kind === "own" && senderOwnership.kind === "external") {
      direction = "income";
      accountId = recipientOwnership.accountId;
      merchant = sender.name.trim();
    }
  }

  if (document.type !== "transfer") reasons.push("party_roles_unavailable");
  if (!sender || !recipient || sender.confidence !== "high" || recipient.confidence !== "high" || !sender.complete || !recipient.complete) reasons.push("party_needs_review");
  if (senderOwnership.kind === "unresolved" || recipientOwnership.kind === "unresolved") reasons.push("account_identity_needs_review");
  if (senderOwnership.kind === "own" && recipientOwnership.kind === "own" && senderOwnership.accountId === recipientOwnership.accountId) reasons.push("same_account");
  if (senderOwnership.kind === "external" && recipientOwnership.kind === "external") reasons.push("no_owned_account");
  if (amountSatang === null || document.confidence.amount !== "high") reasons.push("amount_needs_review");
  if (!date || document.confidence.occurred_at !== "high") reasons.push("date_needs_review");
  if (!merchant.trim()) reasons.push("counterparty_needs_review");

  let category = direction === "income" ? defaults.incomeCategory : direction === "expense" ? defaults.expenseCategory : "ย้ายเงิน";
  if (direction === "expense" && senderOwnership.kind === "own" && recipientOwnership.kind === "external" && recipient) {
    const candidates = recipientRules.filter((rule) => Array.isArray(rule.aliases) && rule.aliases.some((alias) => typeof alias === "string" && normalizeOwnerName(alias) === normalizeOwnerName(recipient.name)));
    if (candidates.length) {
      const valid = candidates.filter((rule) => typeof rule.id === "string" && !!rule.id.trim() && typeof rule.label === "string" && !!rule.label.trim() && Array.from(rule.label).length <= 80 && rule.aliases.length <= 10 && rule.aliases.every((alias) => typeof alias === "string" && !!normalizeOwnerName(alias) && Array.from(alias).length <= 100) && typeof rule.bankCode === "string" && (!rule.bankCode || isBankCode(rule.bankCode)) && typeof rule.accountSuffix === "string" && (!rule.accountSuffix || /^\d{4}$/u.test(rule.accountSuffix)) && validCategory(rule.category, "expense"));
      const matching = valid.filter((rule) => (!rule.bankCode || rule.bankCode === recipient.bank_code?.toLowerCase()) && (!rule.accountSuffix || rule.accountSuffix === recipient.account_suffix));
      const uncertain = valid.some((rule) => (rule.bankCode && !recipient.bank_code) || (rule.accountSuffix && !recipient.account_suffix));
      if (candidates.length !== valid.length || matching.length !== 1 || uncertain) reasons.push("recipient_rule_needs_review");
      else { category = matching[0].category; merchant = matching[0].label.trim(); }
    }
  }
  if (direction !== "transfer" && !validCategory(category, direction)) reasons.push("default_category_needs_review");
  const uniqueReasons = [...new Set(reasons)];
  if (direction !== "income" && amountSatang !== null && accountId && amountSatang > availableBalance(accountId)) {
    uniqueReasons.push("balance_needs_review");
  }

  return {
    status: uniqueReasons.length === 0 && !!accountId ? "auto" : "review",
    direction,
    accountId,
    ...(toAccountId ? { toAccountId } : {}),
    category: direction === "transfer" ? "" : category,
    merchant,
    amountSatang,
    date,
    reasons: [...new Set(uniqueReasons)],
  };
}

export function parseManualSlipAmount(value: string): bigint | null {
  return parseBaht(value);
}

export function isBankCode(value: string): value is BankCode {
  return ["bbl", "kbank", "scb", "ktb", "ttb", "bay", "gsb", "uob", "kkp"].includes(value);
}
