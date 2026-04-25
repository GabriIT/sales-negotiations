export function ImprovementList({ bullets }: { bullets: string[] }) {
  return (
    <ol className="space-y-2">
      {bullets.map((bullet, index) => (
        <li key={bullet} className="rounded border border-slate-200 bg-slate-50 p-3 text-sm text-slate-700">
          <span className="mr-2 font-semibold text-ink">{index + 1}.</span>
          {bullet}
        </li>
      ))}
    </ol>
  );
}
