import type { Scenario } from '../types/api';
import { ScenarioCard } from './ScenarioCard';

export function LevelMap({ scenarios }: { scenarios: Scenario[] }) {
  return (
    <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      {scenarios.map((scenario) => (
        <ScenarioCard key={scenario.id} scenario={scenario} />
      ))}
    </div>
  );
}
