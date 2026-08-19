// ตรวจรูปแบบเดียวกับ backend/internal/money/money.go (ParseBaht) ทุกกฎ
// รวมกฎ "ต้องมากกว่าศูนย์" เข้ามาด้วยเพราะฝั่งนี้ใช้เป็น validation ของฟอร์มเดียว
const BAHT_PATTERN = /^\d+(\.\d{1,2})?$/;

export function isValidBahtInput(input: string): boolean {
  if (!BAHT_PATTERN.test(input)) return false;
  return Number(input) > 0;
}

export function formatBahtForDisplay(amount: string): string {
  const n = Number(amount);
  return n.toLocaleString("th-TH", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}
