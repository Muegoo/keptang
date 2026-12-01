const BAHT_PATTERN = /^\d+(?:\.\d{1,2})?$/;
const MAX_SAFE_SATANG = 9_007_199_254_740_991n;

export function parseBahtToSatang(amount: string): bigint | null {
  const match = /^(-?)(\d+)(?:\.(\d{1,2}))?$/.exec(amount);
  if (!match) return null;

  const whole = BigInt(match[2]);
  const fraction = BigInt((match[3] ?? "").padEnd(2, "0") || "0");
  const value = whole * 100n + fraction;
  return match[1] === "-" ? -value : value;
}

export function isSafeSatang(value: bigint): boolean {
  return value >= -MAX_SAFE_SATANG && value <= MAX_SAFE_SATANG;
}

export function isValidBahtInput(input: string): boolean {
  if (!BAHT_PATTERN.test(input)) return false;
  const value = parseBahtToSatang(input);
  return value !== null && value > 0n && isSafeSatang(value);
}

export function isValidNonNegativeBahtInput(input: string): boolean {
  if (!BAHT_PATTERN.test(input)) return false;
  const value = parseBahtToSatang(input);
  return value !== null && value >= 0n && isSafeSatang(value);
}

export function formatBahtForDisplay(amount: string, showDecimals = true): string {
  const satang = parseBahtToSatang(amount);
  if (satang === null) return amount;
  const negative = satang < 0n;
  const absolute = negative ? -satang : satang;
  const whole = absolute / 100n;
  const fraction = (absolute % 100n).toString().padStart(2, "0");
  const formatted = whole.toLocaleString("th-TH");
  return `${negative ? "−" : ""}${formatted}${showDecimals ? `.${fraction}` : ""}`;
}

export function formatSatangAsBaht(value: bigint): string {
  const negative = value < 0n;
  const absolute = negative ? -value : value;
  return `${negative ? "-" : ""}${absolute / 100n}.${(absolute % 100n).toString().padStart(2, "0")}`;
}
