Right now, manual/free-text answers are **not intelligently assessed**.

They are assessed by a deterministic keyword classifier in [score.go](/home/gabri/apps-2026/sales-negotiation-training/backend/internal/scoring/score.go). It checks for simple words/phrases like:

- `verify`, `validate`, `technical approval` → adds competitor-verification points
- `value`, `application`, `risk` → adds value-first points
- `commitment`, `contract`, `volume`, `payment`, `complexity` → adds structured-concession points
- `manager`, `escalat` → penalizes KAM ownership
- `freeze`, `discount`, `last year` → penalizes price integrity

So if you type a nuanced good answer without those keywords, the app may score it badly. If you type the right keywords in a weak sentence, it may score it too generously. That was the deterministic MVP fallback.

The important difference is:

**Current deterministic free-text scoring**
- Works offline.
- No Ollama or API key required.
- Fast and predictable.
- Very limited understanding.
- Uses keyword matching only.
- Scoring is fully rule-based and reproducible.

**Using `qwen3.5:9b` via Ollama**
- The local model can read the full answer and judge meaning, structure, intent, and negotiation quality.
- It can detect whether the user really verified a competitor claim, protected price integrity, avoided escalation traps, and linked concessions to counter-value.
- It can provide richer coaching feedback.
- It is less deterministic unless we force a strict JSON rubric and keep temperature low.
- It may sometimes be inconsistent or over-generous.
- It should still **not directly decide the final score** unless we intentionally change the architecture.

The best architecture for your intention is probably hybrid:

1. The rule-based scoring engine remains the final authority.
2. Ollama analyzes free text and returns structured labels, for example:
   - `value_framed: true`
   - `competitor_claim_validated: true`
   - `unilateral_concession: false`
   - `escalation_trap_failed: false`
   - `counter_value_required: true`
3. The deterministic scoring engine converts those labels into score impact.
4. If Ollama is unavailable, the current keyword classifier remains the fallback.

That gives you better assessment while preserving the key training principle: the model improves interpretation, but the scoring rubric remains controlled and auditable.

So the implementation change would be: use `qwen3.5:9b` locally only to classify free-text answers into strict JSON flags, not to invent scores freely.