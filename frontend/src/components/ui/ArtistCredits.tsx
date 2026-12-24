import { Fragment } from "react";
import type { ArtistCredit } from "../../services/overtuneClient";
import { openArtistPage } from "../../utils/artistNav";

interface ArtistCreditsProps {
  artists?: ArtistCredit[] | null;
  fallbackName: string;
  fallbackId?: string;
  separator?: string;
  showFeatured?: boolean;
  interactive?: boolean;
  className?: string;
  artistClassName?: string;
  stopPropagation?: boolean;
}

export function ArtistCredits({
  artists,
  fallbackName,
  fallbackId,
  separator = " & ",
  showFeatured = true,
  interactive = true,
  className = "",
  artistClassName = "",
  stopPropagation = true,
}: ArtistCreditsProps) {
  const normalized: ArtistCredit[] =
    artists && artists.length > 0
      ? artists
      : fallbackName.trim()
        ? [
            {
              id: fallbackId ?? "",
              name: fallbackName,
              role: "primary",
              providerId: fallbackId ?? "",
            },
          ]
        : [];

  const primaries = normalized.filter((a) => a.role !== "featured");
  const featured = showFeatured
    ? normalized.filter((a) => a.role === "featured")
    : [];

  const renderCredit = (credit: ArtistCredit, idx: number) => {
    const key = `${credit.id || credit.name}-${idx}`;
    if (!interactive) {
      return (
        <span key={key} className={artistClassName}>
          {credit.name}
        </span>
      );
    }
    return (
      <button
        key={key}
        type="button"
        onClick={(e) => {
          if (stopPropagation) e.stopPropagation();
          void openArtistPage(credit.id || credit.providerId, credit.name);
        }}
        className={`inline text-left transition hover:text-[var(--accent-primary)] hover:underline focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-[var(--accent-primary)] ${artistClassName}`}
      >
        {credit.name}
      </button>
    );
  };

  if (normalized.length === 0) {
    return null;
  }

  return (
    <span className={`inline-flex max-w-full flex-wrap items-baseline ${className}`}>
      {primaries.map((credit, idx) => {
        const sepText =
          idx === 0
            ? ""
            : separator === " & " && primaries.length >= 3 && idx < primaries.length - 1
              ? ", "
              : separator;
        return (
          <Fragment key={`${credit.id || credit.name}-p-${idx}`}>
            {idx > 0 && (
              <span aria-hidden="true" className="whitespace-pre opacity-75">
                {sepText}
              </span>
            )}
            {renderCredit(credit, idx)}
          </Fragment>
        );
      })}
      {featured.length > 0 && (
        <>
          <span aria-hidden="true" className="whitespace-pre opacity-75">
            {primaries.length > 0 ? " feat. " : ""}
          </span>
          {featured.map((credit, idx) => (
            <Fragment key={`${credit.id || credit.name}-f-${idx}`}>
              {idx > 0 && (
                <span aria-hidden="true" className="whitespace-pre opacity-75">
                  {", "}
                </span>
              )}
              {renderCredit(credit, idx + primaries.length)}
            </Fragment>
          ))}
        </>
      )}
    </span>
  );
}
