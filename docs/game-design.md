# Game Design

## Mechanics

The app is a deterministic negotiation simulator, not a generic quiz. A session follows this loop:

1. Select a seeded scenario.
2. Review customer, material, competitor, target, minimum, and walk-away information.
3. Prepare the negotiation position.
4. Respond to customer pressure over one or more rounds.
5. Close the session and receive a scorecard.

The main principle is strict: protect price integrity and value first, even if short-term volume is lost.

## Language Support

The user interface supports English and Simplified Chinese. The language toggle is in the header and stores the selection locally in the browser.

The bilingual layer covers the app chrome, navigation, dashboard labels, preparation/negotiation/result controls, score dimension labels, fixed score summaries, fixed improvement bullets, and fixed better-answer examples.

Seeded scenario titles, customer pressure messages, choices, and scenario-detail text currently remain in English because they are stored as backend mock scenario data.

## Levels

- Level 1: Standard announced increase.
- Level 2: Competitor claim trap.
- Level 3: Approved alternative pressure.
- Level 4: Strategic account with active project threat.
- Level 5: Internal pressure to keep volume.
- Level 6: Executive escalation trap.

The MVP seeds eight scenarios across these levels.

## Scoring

The total score is 100 points across 10 dimensions:

- Preparation discipline: 10
- Target/minimum/walk-away clarity: 10
- Value-first communication: 12
- Price integrity: 14
- Structured concession logic: 12
- Competitor-claim verification: 8
- Customer prioritization: 8
- KAM ownership and escalation discipline: 8
- Project/resource governance: 8
- Close quality and documentation: 10

Rule examples:

- Unilateral concession penalizes price integrity and concession logic.
- Competitor verification adds competitor-claim discipline.
- Customer-facing manager escalation penalizes KAM ownership.
- Separating running-business price correction from project governance rewards value and project discipline.

## Example Scenarios

- `level_2_competitor_claim_gv`: customer claims a competitor did not increase; correct behavior is to verify and reframe before any concession.
- `level_4_project_hostage_xe`: customer threatens to stop a project; correct behavior is to separate current price correction from project milestone governance.
- `level_6_executive_escalation_ht`: customer asks for manager escalation; correct behavior is to keep KAM authority visible and align internally out of sight.
