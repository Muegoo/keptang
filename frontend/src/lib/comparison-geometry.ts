export function comparisonGeometry(values: bigint[]) {
  const min = values.reduce((a, b) => b < a ? b : a, 0n);
  const max = values.reduce((a, b) => b > a ? b : a, 0n);
  const range = max - min;
  const ratio = (value: bigint) => range === 0n ? 0 : Number(value * 1000000n / range) / 1000000;
  const zero = ratio(-min);
  return {
    min, max, zero,
    bar(value: bigint) {
      return { start: value < 0n ? ratio(value - min) : zero, size: ratio(value < 0n ? -value : value) };
    },
  };
}
