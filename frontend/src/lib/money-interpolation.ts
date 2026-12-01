const progressScale = 1_000_000n;

export function interpolateMoney(from: bigint, to: bigint, progress: number): bigint {
  if (progress <= 0) return from;
  if (progress >= 1) return to;
  const bounded = BigInt(Math.round(progress * Number(progressScale)));
  return from + ((to - from) * bounded) / progressScale;
}
