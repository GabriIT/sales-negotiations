export type Language = 'en' | 'zh-CN';

export type DynamicTranslationSection = 'dimensionLabels' | 'scoreSummaries' | 'improvements' | 'betterAnswers';

export type TranslationVars = Record<string, string | number>;

export type I18nContextValue = {
  language: Language;
  setLanguage: (language: Language) => void;
  t: (key: string, vars?: TranslationVars) => string;
  translateDynamic: (section: DynamicTranslationSection, value: string) => string;
};
