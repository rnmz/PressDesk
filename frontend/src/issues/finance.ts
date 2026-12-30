import { formatAmount } from "../payments/service";
import { type Sale, type MonthlyIssue, summarize } from "./service";
export function price(n: bigint, s: number, c: string) {
  return (n < 0n ? "−" : "") + formatAmount(String(n < 0n ? -n : n), s, c);
}
export function finance(issues: MonthlyIssue[], sales: Sale[]) {
  return issues
    .filter((i) => i.status !== "cancelled")
    .flatMap((i) => {
      const sums = summarize(sales.filter((a) => a.issue === i.id)).sums;
      const codes = [
        ...new Set([
          i.currency,
          ...sums.map((s) => s.currency),
          ...i.costs.map((c) => c.currency),
        ]),
      ];
      return codes.map((currency) => {
        const cost = i.costs.find((c) => c.currency === currency);
        const sale = sums.find((s) => s.currency === currency);
        const scale =
          cost?.scale ??
          sale?.scale ??
          new Intl.NumberFormat("en", {
            style: "currency",
            currency,
          }).resolvedOptions().maximumFractionDigits ??
          2;
        const amount = sale?.amount ?? 0n;
        return {
          i,
          currency,
          scale,
          amount,
          cost,
          profit: cost ? amount - BigInt(cost.amount) : undefined,
        };
      });
    });
}
