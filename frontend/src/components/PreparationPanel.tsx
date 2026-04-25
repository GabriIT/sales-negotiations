import { useState } from 'react';
import { Check, Send } from 'lucide-react';
import type { PreparationSubmission, Scenario } from '../types/api';

type Props = {
  scenario: Scenario;
  onSubmit: (value: PreparationSubmission) => void;
  isPending: boolean;
};

export function PreparationPanel({ scenario, onSubmit, isPending }: Props) {
  const [selectedValueDrivers, setSelectedValueDrivers] = useState<string[]>(
    scenario.details.valueProofPoints.slice(0, 2),
  );
  const [competitorIntelChecked, setCompetitorIntelChecked] = useState(true);
  const [plannedConcession, setPlannedConcession] = useState(
    'Only against measurable volume commitment, contract term, or reduced complexity',
  );
  const [meetingObjective, setMeetingObjective] = useState(
    'Close target increase with documented next step, owner, and implementation date',
  );

  const toggleDriver = (driver: string) => {
    setSelectedValueDrivers((current) =>
      current.includes(driver) ? current.filter((item) => item !== driver) : [...current, driver],
    );
  };

  return (
    <form
      className="panel space-y-5 p-5"
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit({
          targetIncreasePct: scenario.targetIncreasePct,
          minimumIncreasePct: scenario.minimumIncreasePct,
          walkAwayCondition: scenario.walkAwayCondition,
          selectedValueDrivers,
          competitorIntelChecked,
          plannedConcession,
          meetingObjective,
        });
      }}
    >
      <div>
        <div className="label">Position</div>
        <div className="mt-3 grid gap-3 md:grid-cols-3">
          <ReadOnlyField label="Target increase" value={`${scenario.targetIncreasePct}%`} />
          <ReadOnlyField label="Minimum increase" value={`${scenario.minimumIncreasePct}%`} />
          <ReadOnlyField label="Walk-away" value={scenario.walkAwayCondition} />
        </div>
      </div>
      <div>
        <div className="label">Value drivers</div>
        <div className="mt-3 grid gap-2 md:grid-cols-2">
          {scenario.details.valueProofPoints.map((driver) => (
            <label
              key={driver}
              className="flex cursor-pointer items-center gap-3 rounded border border-slate-200 bg-slate-50 p-3 text-sm"
            >
              <input
                type="checkbox"
                className="h-4 w-4"
                checked={selectedValueDrivers.includes(driver)}
                onChange={() => toggleDriver(driver)}
              />
              {driver}
            </label>
          ))}
        </div>
      </div>
      <label className="flex items-center gap-3 rounded border border-emerald-200 bg-emerald-50 p-3 text-sm font-medium text-pine">
        <input
          type="checkbox"
          className="h-4 w-4"
          checked={competitorIntelChecked}
          onChange={(event) => setCompetitorIntelChecked(event.target.checked)}
        />
        <Check size={16} />
        Competitor signal checked before negotiation
      </label>
      <label className="block">
        <span className="label">Concession logic</span>
        <textarea
          className="mt-2 min-h-24 w-full rounded border border-slate-300 p-3 text-sm"
          value={plannedConcession}
          onChange={(event) => setPlannedConcession(event.target.value)}
        />
      </label>
      <label className="block">
        <span className="label">Meeting objective</span>
        <textarea
          className="mt-2 min-h-20 w-full rounded border border-slate-300 p-3 text-sm"
          value={meetingObjective}
          onChange={(event) => setMeetingObjective(event.target.value)}
        />
      </label>
      <button
        type="submit"
        disabled={isPending}
        className="inline-flex items-center gap-2 rounded bg-pine px-4 py-2 text-sm font-semibold text-white disabled:opacity-60"
      >
        <Send size={16} />
        Enter Negotiation
      </button>
    </form>
  );
}

function ReadOnlyField({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded border border-slate-200 bg-slate-50 p-3">
      <div className="label">{label}</div>
      <div className="mt-1 text-sm font-semibold text-slate-800">{value}</div>
    </div>
  );
}
