interface SparkleIconProps {
  className?: string;
  strokeWidth?: number;
  filled?: boolean;
}

/** The four-point sparkle used in the Overtune brand mark and top bar. */
export function SparkleIcon({
  className = "h-4 w-4",
  strokeWidth = 1.5,
  filled = true,
}: SparkleIconProps) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill={filled ? "currentColor" : "none"}
      stroke={filled ? "none" : "currentColor"}
      strokeWidth={strokeWidth}
      strokeLinejoin="round"
      aria-hidden="true"
      className={className}
    >
      <path d="M12 1.6c.72 5.6 4.8 9.68 10.4 10.4-5.6.72-9.68 4.8-10.4 10.4C11.28 16.8 7.2 12.72 1.6 12 7.2 11.28 11.28 7.2 12 1.6Z" />
    </svg>
  );
}
