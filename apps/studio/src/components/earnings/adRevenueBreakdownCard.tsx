import { Card, DataRows } from "@/components/ui/studioPage";
import type { RevenueRules } from "@/types/creator.type";
import { adRevenueBreakdown, formatShareBps } from "@/utils/adRevenueBreakdown.util";

export function AdRevenueBreakdownCard({ policy }: { readonly policy: RevenueRules["adRevenuePolicy"] }) {
  return (
    <Card title="Ad revenue calculation">
      <p className="text-sm text-muted-foreground">
        Base creator share {formatShareBps(policy.baseShareBasisPoints)}. The content multiplier adjusts this share, up to 100%.
      </p>
      <DataRows rows={adRevenueBreakdown(policy).map((row) => ({
        key: row.key,
        label: row.label,
        detail: row.calculation,
        value: `${row.effectiveShare} effective share`,
      }))} />
      <p className="text-sm text-muted-foreground">
        Eligible settled ad revenue × effective share determines the creator allocation. {policy.calculationNote}
      </p>
      <p className="text-sm text-muted-foreground">
        These are current policy rates. Posted ad earnings appear in earnings history. Historical rates and the underlying eligible ad revenue are not provided here.
      </p>
    </Card>
  );
}
