import type { CreatorEligibilityRequirement } from "@/types/creator.type";

export function describeCreatorProgress(requirement: CreatorEligibilityRequirement): string {
  if (!requirement.available) {
    return requirement.requiredValue > 1 ? `Unavailable · target ${requirement.requiredValue.toLocaleString()}` : "Data unavailable";
  }
  if (requirement.requiredValue <= 1) return requirement.met ? "Done" : "Not yet";
  const values = `${requirement.currentValue.toLocaleString()} / ${requirement.requiredValue.toLocaleString()}`;
  return requirement.met ? values : `${values} · ${requirement.remaining.toLocaleString()} to go`;
}

export function formatCreatorDataAsOf(value: string | undefined): string | null {
  if (!value) return null;
  const date = new Date(value);
  return Number.isFinite(date.getTime()) ? date.toLocaleString() : null;
}
