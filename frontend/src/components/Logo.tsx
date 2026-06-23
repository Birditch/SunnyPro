// SunnyPro mark: a lightning bolt on a rounded cyan→blue square (matches the
// app icon and the 🌩️ branding). Crisp at any size, theme-independent.
export function Logo({ size = 22 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 48 48"
      role="img"
      aria-label="SunnyPro"
    >
      <defs>
        <linearGradient id="sunnyproGrad" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="#4FC3F7" />
          <stop offset="100%" stopColor="#0277BD" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="42" height="42" rx="11" fill="url(#sunnyproGrad)" />
      <path
        d="M27 7 L14 27.5 H22 L21 41 L34 20.5 H26 Z"
        fill="#FFFFFF"
        stroke="#FFFFFF"
        strokeWidth="1.2"
        strokeLinejoin="round"
      />
    </svg>
  );
}
