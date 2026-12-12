# Maintaining go-cron decisions

Read the [ADR index and template](README.md) and the related decisions before
changing an architectural contract. Follow the [root guidance](../../AGENTS.md)
for tests that enforce decisions.

- For a new decision, use the next unused number and the existing
  `ADR-NNN-short-title.md` naming convention. Record the date, context,
  decision, consequences and alternatives. Add the entry to both the ADR
  index and the decision table in the root `AGENTS.md`.
- When replacing a decision, link the two records and update both tables.
  For a partial replacement, say which rules still apply. Preserve the
  original rationale so readers can trace the change.
- Check links and status labels against the records. Reference the decision
  in the implementing PR and identify the tests that enforce it.
