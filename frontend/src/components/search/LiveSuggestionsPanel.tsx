import { ArrowUpRight, Search as SearchIcon } from "lucide-react";

interface LiveSuggestionsPanelProps {
  suggestions: string[];
  activeIndex: number;
  onSelect: (term: string) => void;
}

export function LiveSuggestionsPanel({
  suggestions,
  activeIndex,
  onSelect,
}: LiveSuggestionsPanelProps) {
  if (suggestions.length === 0) return null;

  return (
    <div
      role="listbox"
      aria-label="Search suggestions"
      className="flex flex-wrap items-center gap-2"
    >
      {suggestions.map((term, idx) => {
        const isSelected = idx === activeIndex;
        return (
          <button
            key={term}
            type="button"
            role="option"
            aria-selected={isSelected}
            onClick={() => onSelect(term)}
            className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs transition ${
              isSelected
                ? "border-[#F0B994]/60 bg-[#2A1C15] text-[#F5EDE7]"
                : "border-white/[0.08] bg-[#120F0E] text-[#A39891] hover:border-[#F0B994]/35 hover:text-[#F5EDE7]"
            }`}
          >
            <SearchIcon className="h-3 w-3 text-[#6F6661]" />
            <span>{term}</span>
            <ArrowUpRight className="h-3 w-3 text-[#6F6661]" />
          </button>
        );
      })}
    </div>
  );
}
