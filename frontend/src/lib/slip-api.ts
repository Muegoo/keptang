import type { Confidence, SlipDocument, SlipParty } from "#lib/slip-model";
import { getApiBaseUrl } from "#lib/api";
import { getAuthToken } from "#lib/liff";
import { demo } from "#lib/demo.svelte";

export type SlipEngine = "ocr" | "ai";

function resolveSlipEndpoint(engine: SlipEngine): { url: string; token: string | null } {
  const apiBase = getApiBaseUrl();
  const token = demo.mode === "live" ? getAuthToken() : null;
  if (apiBase && token) {
    return { url: `${apiBase}/api/slips/read?engine=${encodeURIComponent(engine)}`, token };
  }
  const devUrl = ((import.meta.env.VITE_SLIP_OCR_URL as string | undefined) ?? "").trim() || "http://127.0.0.1:8867/read";
  return { url: devUrl, token: null };
}

export async function readSlip(file: File, signal: AbortSignal, engine: SlipEngine = demo.slipEngine): Promise<SlipDocument> {
  const body = new FormData();
  body.append("file", file, file.name);
  const { url, token } = resolveSlipEndpoint(engine);
  const headers: Record<string, string> = {};
  if (token) headers["Authorization"] = `Bearer ${token}`;

  let response: Response;
  try {
    response = await fetch(url, { method: "POST", body, headers, signal, mode: "cors", cache: "no-store" });
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") throw error;
    throw new Error(token ? "เชื่อมต่อเซิร์ฟเวอร์อ่านสลิปไม่ได้ กรุณาลองอีกครั้ง" : "เชื่อมต่อระบบอ่านสลิปไม่ได้ ตรวจสอบว่าเปิด local OCR helper ที่พอร์ต 8867 แล้วลองอีกครั้ง");
  }
  const payload: unknown = await response.json().catch(() => null);
  if (!response.ok) {
    const errorValue = typeof payload === "object" && payload !== null && "error" in payload ? (payload as { error?: unknown }).error : null;
    const message = typeof errorValue === "string"
      ? errorValue
      : typeof errorValue === "object" && errorValue !== null && "message" in errorValue
        ? (errorValue as { message?: unknown }).message
        : undefined;
    throw new Error(typeof message === "string" && message ? message : `อ่านสลิปไม่สำเร็จ (${response.status})`);
  }
  if (!isSlipDocument(payload)) throw new Error("ข้อมูลจากระบบอ่านสลิปไม่ครบ ลองอ่านรูปนี้อีกครั้ง");
  return payload;
}

export function isSlipDocument(value: unknown): value is SlipDocument {
  if (!value || typeof value !== "object") return false;
  const result = value as Partial<SlipDocument>;
  const document = result.document;
  if (!document || typeof document.type !== "string" || typeof document.issuer !== "string"
    || typeof document.amount_satang !== "string" || !(document.occurred_at === null || validRFC3339(document.occurred_at))
    || typeof document.counterparty !== "string" || typeof document.reference !== "string"
    || !document.confidence || !isConfidence(document.confidence.amount) || !isConfidence(document.confidence.counterparty)
    || !isConfidence(document.confidence.occurred_at) || !result.parties
    || !validParty(result.parties.sender) || !validParty(result.parties.recipient)
    || result.reference_trusted !== false || !Array.isArray(result.review_reasons)
    || !result.review_reasons.every((reason) => typeof reason === "string")) return false;
  return true;
}

function isConfidence(value: unknown): value is Confidence {
  return value === "high" || value === "low" || value === "missing";
}

function validParty(value: unknown): value is SlipParty | null {
  if (value === null) return true;
  if (!value || typeof value !== "object") return false;
  const party = value as Record<string, unknown>;
  if (typeof party.name !== "string" || !isConfidence(party.confidence) || typeof party.complete !== "boolean") return false;
  return (party.bank_code === undefined || typeof party.bank_code === "string")
    && (party.account_suffix === undefined || typeof party.account_suffix === "string");
}

function validRFC3339(value: string): boolean {
  return /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})$/u.test(value) && Number.isFinite(Date.parse(value));
}
