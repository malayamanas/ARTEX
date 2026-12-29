# web/src/lib/finding-proof.ts

- ProofTone · type · L7-L7 — type ProofTone = "proven" | "verified" | "neutral";
- ProofBadge · interface · L9-L12 — interface ProofBadge
- BadgeFields · type · L14-L14 — type BadgeFields = Pick<Finding, "proven" | "proof_status" | "verification_status">;
- proofBadgeLabel · function · L22-L27 — function proofBadgeLabel(f: BadgeFields): ProofBadge
