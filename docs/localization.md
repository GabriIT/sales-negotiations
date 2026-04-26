# Localization And Local Run Notes

The frontend supports English and Simplified Chinese for local and VPS runs.

## User Behavior

- The header includes an `EN / 中文` language toggle.
- The selected language is saved in browser `localStorage` under `price-negotiation-language`.
- If no language was selected before, the app uses the browser language and defaults to `zh-CN` when the browser language starts with `zh`; otherwise it uses English.
- The app updates the document `lang` attribute to `en` or `zh-CN`.

## Translation Files

Static UI text is stored in:

```text
frontend/src/i18n/translations.json
```

The translation runtime is in:

```text
frontend/src/i18n/I18nContext.tsx
frontend/src/i18n/context.ts
frontend/src/i18n/types.ts
frontend/src/i18n/useI18n.ts
frontend/src/components/LanguageToggle.tsx
```

When adding or changing visible frontend text, add keys to both `en` and `zh-CN` in `translations.json`, then read them with `useI18n().t(...)`.

## Dynamic Backend Text

The database seed data still stores scenario titles, customer messages, choice text, and scenario details in English. The current bilingual implementation translates:

- navigation and layout labels,
- dashboard labels,
- level/scenario/preparation/negotiation/result page chrome,
- score dimension labels,
- fixed score summaries,
- fixed improvement bullets,
- fixed better-answer examples.

Backend-seeded scenario content remains English unless the seed data and API model are extended for localized scenario text.

## Local Run

Use the normal local commands:

```bash
make db-up
make backend-dev
make frontend-dev
```

Open:

```text
http://localhost:5173
```

If Vite chooses another port, such as `5174`, use the URL printed by Vite. The language toggle works without backend changes.

## Verification

Run:

```bash
cd frontend
npm run lint
npm run build
```

Manual checks:

1. Open the dashboard.
2. Switch from `EN` to `中文`.
3. Hard refresh the page and confirm the Chinese selection persists.
4. Navigate through Levels, Scenario Briefing, Preparation, Negotiation, and Result.
5. Confirm result labels, score dimensions, improvement bullets, and better-answer examples switch language.

## VPS Deployment

The production build must keep:

```env
VITE_BASE_PATH=/price-negotiation/
VITE_API_BASE_URL=/price-negotiation/api
```

These values are already passed by `deploy/docker-compose.prod.yml` from `.env.prod`.

After deployment, verify both language modes at:

```text
http://154.12.245.254/price-negotiation
```

No database migration or seed reset is required for this UI-only localization feature.
