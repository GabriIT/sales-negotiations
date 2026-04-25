import { useEffect, useMemo, useState, type ReactNode } from 'react';
import translations from './translations.json';
import { I18nContext } from './context';
import type { DynamicTranslationSection, I18nContextValue, Language, TranslationVars } from './types';

type TranslationValue = string | TranslationTree;
type TranslationTree = { [key: string]: TranslationValue };

const LANGUAGE_STORAGE_KEY = 'price-negotiation-language';
const dictionary = translations as Record<Language, TranslationTree>;

export function I18nProvider({ children }: { children: ReactNode }) {
  const [language, setLanguageState] = useState<Language>(() => initialLanguage());

  useEffect(() => {
    document.documentElement.lang = language;
    window.localStorage.setItem(LANGUAGE_STORAGE_KEY, language);
  }, [language]);

  const value = useMemo<I18nContextValue>(() => {
    const t = (key: string, vars?: TranslationVars) => translateKey(language, key, vars);
    return {
      language,
      setLanguage: setLanguageState,
      t,
      translateDynamic: (section, dynamicValue) => {
        return lookupDynamic(language, section, dynamicValue) ?? lookupDynamic('en', section, dynamicValue) ?? dynamicValue;
      },
    };
  }, [language]);

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

function initialLanguage(): Language {
  const stored = window.localStorage.getItem(LANGUAGE_STORAGE_KEY);
  if (stored === 'en' || stored === 'zh-CN') return stored;
  return window.navigator.language.toLowerCase().startsWith('zh') ? 'zh-CN' : 'en';
}

function translateKey(language: Language, key: string, vars?: TranslationVars): string {
  const value = lookup(dictionary[language], key) ?? lookup(dictionary.en, key) ?? key;
  return interpolate(value, vars);
}

function lookup(tree: TranslationTree, key: string): string | undefined {
  let current: TranslationValue | undefined = tree;
  for (const part of key.split('.')) {
    if (!current || typeof current === 'string') return undefined;
    current = current[part];
  }
  return typeof current === 'string' ? current : undefined;
}

function lookupDynamic(
  language: Language,
  section: DynamicTranslationSection,
  value: string,
): string | undefined {
  const dynamicRoot = lookupTree(dictionary[language], 'dynamic');
  const sectionRoot = dynamicRoot ? lookupTree(dynamicRoot, section) : undefined;
  const translated = sectionRoot?.[value];
  return typeof translated === 'string' ? translated : undefined;
}

function lookupTree(tree: TranslationTree, key: string): TranslationTree | undefined {
  const value = tree[key];
  return value && typeof value !== 'string' ? value : undefined;
}

function interpolate(value: string, vars?: TranslationVars): string {
  if (!vars) return value;
  return value.replace(/\{(\w+)\}/g, (match, name: string) => String(vars[name] ?? match));
}
