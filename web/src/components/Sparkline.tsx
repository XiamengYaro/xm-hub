interface SparklineProps {
  values: number[];
  secondaryValues?: number[];
  height?: number;
  primaryColor?: string;
  secondaryColor?: string;
}

export function Sparkline({
  values,
  secondaryValues,
  height = 42,
  primaryColor = '#38bdf8',
  secondaryColor = '#a855f7',
}: SparklineProps) {
  const width = 220;
  const pts = values.length > 1 ? values : values.length === 1 ? [values[0], values[0]] : [0, 0];

  const toPath = (arr: number[]) => {
    const step = width / Math.max(1, arr.length - 1);
    return arr
      .map((v, i) => {
        const clamped = Math.max(0, Math.min(100, v));
        const x = (i * step).toFixed(1);
        const y = (height - (clamped / 100) * (height - 6) - 3).toFixed(1);
        return `${i === 0 ? 'M' : 'L'}${x},${y}`;
      })
      .join(' ');
  };

  const mainPath = toPath(pts);
  const areaPath = `${mainPath} L${width},${height} L0,${height} Z`;

  return (
    <svg viewBox={`0 0 ${width} ${height}`} className="w-full overflow-visible" style={{ height }}>
      <defs>
        <linearGradient id="xm-spark-fill" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor={primaryColor} stopOpacity="0.28" />
          <stop offset="100%" stopColor={primaryColor} stopOpacity="0" />
        </linearGradient>
      </defs>
      <path d={areaPath} fill="url(#xm-spark-fill)" />
      {secondaryValues && secondaryValues.length > 1 && (
        <path
          d={toPath(secondaryValues)}
          fill="none"
          stroke={secondaryColor}
          strokeWidth="1.5"
          strokeOpacity="0.65"
          strokeLinecap="round"
        />
      )}
      <path
        d={mainPath}
        fill="none"
        stroke={primaryColor}
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}
