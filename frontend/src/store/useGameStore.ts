import { create } from 'zustand';

type GameStore = {
  sessionId?: string;
  scenarioId?: string;
  setSession: (sessionId: string, scenarioId: string) => void;
  clear: () => void;
};

export const useGameStore = create<GameStore>((set) => ({
  setSession: (sessionId, scenarioId) => set({ sessionId, scenarioId }),
  clear: () => set({ sessionId: undefined, scenarioId: undefined }),
}));
