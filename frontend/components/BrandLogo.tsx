type BrandLogoProps = {
  size?: "sm" | "md" | "lg";
  suffix?: string;
  showWordmark?: boolean;
  className?: string;
};

const sizeMap = {
  sm: { icon: "w-7 h-7", text: "text-xl" },
  md: { icon: "w-8 h-8", text: "text-2xl" },
  lg: { icon: "w-10 h-10", text: "text-3xl" },
};

export default function BrandLogo({
  size = "md",
  suffix,
  showWordmark = true,
  className = "",
}: BrandLogoProps) {
  const s = sizeMap[size];

  return (
    <span className={`inline-flex items-center gap-2.5 select-none ${className}`}>
      <svg
        xmlns="http://www.w3.org/2000/svg"
        viewBox="0 0 64 64"
        fill="none"
        aria-hidden="true"
        className={`${s.icon} shrink-0`}
      >
        <defs>
          <linearGradient
            id="brand-krakit-grad"
            x1="6"
            y1="6"
            x2="58"
            y2="58"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#6366F1" />
            <stop offset="100%" stopColor="#22D3EE" />
          </linearGradient>
          <linearGradient
            id="brand-krakit-accent"
            x1="28"
            y1="30"
            x2="52"
            y2="54"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#818CF8" />
            <stop offset="100%" stopColor="#22D3EE" />
          </linearGradient>
        </defs>
        <rect width="64" height="64" rx="16" fill="#0F172A" />
        <rect
          x="1.5"
          y="1.5"
          width="61"
          height="61"
          rx="14.5"
          stroke="url(#brand-krakit-grad)"
          strokeOpacity="0.4"
          strokeWidth="1.5"
        />
        <rect
          x="16"
          y="14"
          width="10"
          height="36"
          rx="3.5"
          fill="url(#brand-krakit-grad)"
        />
        <path
          d="M31.2 29.8L43.4 15.6C44.5 14.3 46.5 14.1 47.8 15.2C49.1 16.3 49.3 18.3 48.2 19.6L36.0 33.8C34.9 35.1 32.9 35.3 31.6 34.2C30.3 33.1 30.1 31.1 31.2 29.8Z"
          fill="#F8FAFC"
        />
        <path
          d="M31.5 34.5C32.8 33.3 34.8 33.4 36.0 34.7L48.0 47.6C49.2 48.9 49.1 50.9 47.8 52.1C46.5 53.3 44.5 53.2 43.3 51.9L31.3 39.0C30.1 37.7 30.2 35.7 31.5 34.5Z"
          fill="url(#brand-krakit-accent)"
        />
      </svg>
      {showWordmark && (
        <span className={`${s.text} font-bold tracking-tight text-base-content`}>
          Krakit
        </span>
      )}
      {suffix && (
        <span className="badge badge-primary badge-outline badge-sm font-semibold">
          {suffix}
        </span>
      )}
    </span>
  );
}
